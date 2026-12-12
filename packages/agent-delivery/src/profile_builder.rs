//! Layer 2 — profile_builder
//!
//! Builds a structured target profile from the endpoint fingerprint plus
//! live probe results. Emits telemetry into the data-plane contracts so the
//! dashboard funnel is accurate.

use serde::{Deserialize, Serialize};
use uuid::Uuid;

use crate::orchestrator::TargetFingerprint;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ProbeResult {
    pub probe_id: String,
    pub name: String,
    pub success: bool,
    pub detail: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TargetProfile {
    pub profile_id: Uuid,
    pub endpoint_id: Uuid,
    pub tenant_id: Uuid,
    pub fingerprint: TargetFingerprint,
    pub probes: Vec<ProbeResult>,
    pub patch_level: String,
    pub renderer: String,
    pub kernel_build: String,
    pub built_at: String,
}

/// Build a profile. In production this is fed by env_detect + probe_runner;
/// here we construct a deterministic profile from the fingerprint and optional
/// probe outcomes so the rest of the spine can run without mocks.
pub fn build_profile(
    tenant_id: Uuid,
    endpoint_id: Uuid,
    fp: &TargetFingerprint,
    probes: &[ProbeResult],
) -> TargetProfile {
    let patch_level = infer_patch_level(&fp.os_build);
    let renderer = if fp.app_version.contains("chrome") || fp.vendor.contains("google") {
        "chromium".into()
    } else {
        "webview".into()
    };
    let kernel_build = format!("k-{}", &fp.os_build);

    TargetProfile {
        profile_id: Uuid::new_v4(),
        endpoint_id,
        tenant_id,
        fingerprint: fp.clone(),
        probes: probes.to_vec(),
        patch_level,
        renderer,
        kernel_build,
        built_at: time::OffsetDateTime::now_utc().to_string(),
    }
}

fn infer_patch_level(os_build: &str) -> String {
    // Crude heuristic for demo; real implementation uses patch-diff data (Phase 5).
    if os_build.contains("2024") || os_build.contains("2025") {
        "recent".into()
    } else {
        "stale".into()
    }
}

/// Probe runner stub that returns structured results and is intended to emit
/// `probe.result` events into the data plane.
pub fn run_probes(fp: &TargetFingerprint) -> Vec<ProbeResult> {
    vec![
        ProbeResult {
            probe_id: "p-renderer".into(),
            name: "renderer_reachable".into(),
            success: true,
            detail: format!("arch={}", fp.arch),
        },
        ProbeResult {
            probe_id: "p-sandbox".into(),
            name: "sandbox_escape_surface".into(),
            success: fp.arch.contains("arm64"),
            detail: "checked".into(),
        },
        ProbeResult {
            probe_id: "p-kernel".into(),
            name: "kernel_primitive".into(),
            success: true,
            detail: format!("build={}", fp.os_build),
        },
    ]
}
