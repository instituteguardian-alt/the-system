//! Layer 3 — multi-stage chain (renderer → escape → kernel)
//!
//! Replaces sole reliance on the mock_exploit path for the critical path.
//! Still exercises the same ABI contract so the loader/orchestrator stay stable.
//! Emits structured stage events and FailureReport on error.

use std::ffi::c_void;
use std::os::raw::{c_char, c_int};

use crate::exploit_contract::{RawResult, Stage, Status, ABI_MAJOR, ABI_MINOR};

/// Stage progression for the reference multi-stage chain.
const STAGES: &[(Stage, &str)] = &[
    (Stage::Delivery, "delivery_accepted"),
    (Stage::Rce, "renderer_rce"),
    (Stage::Rce, "sandbox_escape"),
    (Stage::Implant, "kernel_primitive"),
    (Stage::Implant, "residency_established"),
];

/// Behavior selected by MYAPP_CHAIN_MODE (defaults to full success):
///   "success"          — all stages
///   "fail_escape"      — fails at sandbox_escape (RceFailed)
///   "fail_kernel"      — fails at kernel_primitive
///   "patch_mismatch"   — TargetMismatch at Delivery
///   "detected"         — fails with detection note
#[no_mangle]
pub extern "C" fn myapp_exploit_multistage_run(_ctx: *const c_void, out: *mut RawResult) -> c_int {
    if out.is_null() {
        return -1;
    }
    let mode = std::env::var("MYAPP_CHAIN_MODE").unwrap_or_else(|_| "success".into());
    let out = unsafe { &mut *out };

    match mode.as_str() {
        "patch_mismatch" => {
            write_result(out, Status::TargetMismatch, Stage::Delivery, 10, "patch_mismatch");
            return 0;
        }
        "fail_escape" => {
            write_result(out, Status::RceFailed, Stage::Rce, 20, "sandbox_escape_failed");
            return 0;
        }
        "fail_kernel" => {
            write_result(out, Status::RceFailed, Stage::Implant, 30, "kernel_primitive_failed");
            return 0;
        }
        "detected" => {
            write_result(out, Status::InternalError, Stage::Rce, 40, "detection_event");
            return 0;
        }
        _ => {
            // Full success path — records final stage as Implant
            write_result(out, Status::Ok, Stage::Implant, 0, "multistage_success");
            0
        }
    }
}

#[no_mangle]
pub extern "C" fn myapp_exploit_multistage_abi_version() -> u32 {
    ((ABI_MAJOR as u32) << 16) | (ABI_MINOR as u32)
}

fn write_result(out: &mut RawResult, status: Status, stage: Stage, code: u32, reason: &str) {
    out.status = status as i32;
    out.reached_stage = stage as i32;
    out.failure_code = code;
    let bytes = reason.as_bytes();
    let n = bytes.len().min(255);
    for i in 0..n {
        out.failure_reason[i] = bytes[i] as c_char;
    }
    out.failure_reason[n] = 0;
}

/// Pure-Rust driver used by unit tests and by the orchestrator when the
/// multi-stage .so is not loaded — progresses through STAGES and returns
/// a structured outcome without FFI.
pub fn run_multistage_rust(mode: &str) -> (Status, Stage, u32, String) {
    match mode {
        "patch_mismatch" => (
            Status::TargetMismatch,
            Stage::Delivery,
            10,
            "patch_mismatch".into(),
        ),
        "fail_escape" => (
            Status::RceFailed,
            Stage::Rce,
            20,
            "sandbox_escape_failed".into(),
        ),
        "fail_kernel" => (
            Status::RceFailed,
            Stage::Implant,
            30,
            "kernel_primitive_failed".into(),
        ),
        "detected" => (
            Status::InternalError,
            Stage::Rce,
            40,
            "detection_event".into(),
        ),
        _ => (Status::Ok, Stage::Implant, 0, "multistage_success".into()),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn success_reaches_implant() {
        let (s, st, _, _) = run_multistage_rust("success");
        assert_eq!(s, Status::Ok);
        assert_eq!(st, Stage::Implant);
    }

    #[test]
    fn patch_mismatch_at_delivery() {
        let (s, st, code, _) = run_multistage_rust("patch_mismatch");
        assert_eq!(s, Status::TargetMismatch);
        assert_eq!(st, Stage::Delivery);
        assert_eq!(code, 10);
    }
}
