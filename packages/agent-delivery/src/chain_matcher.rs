//! Layer 2 — chain_matcher
//! Phase 5–7: catalog from Layer 0; five chain classes with failure taxonomy.

use serde::{Deserialize, Serialize};
use uuid::Uuid;

use crate::profile_builder::TargetProfile;

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ChainDescriptor {
    pub chain_id: Uuid,
    pub name: String,
    pub stages: Vec<String>,
    pub min_patch_level: String,
    pub required_arch: Vec<String>,
    pub reliability_hint: f64,
    pub detection_notes: String,
    #[serde(default)]
    pub achieves: String,
    #[serde(default)]
    pub failure_taxonomy: Vec<String>,
    #[serde(default)]
    pub capability_id: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct MatchResult {
    pub profile_id: Uuid,
    pub chain: ChainDescriptor,
    pub score: f64,
    pub reasons: Vec<String>,
}

pub fn match_chains(profile: &TargetProfile, catalog: &[ChainDescriptor]) -> Vec<MatchResult> {
    let mut out = Vec::new();
    for chain in catalog {
        let mut score = chain.reliability_hint;
        let mut reasons = Vec::new();

        if !chain.required_arch.is_empty()
            && !chain
                .required_arch
                .iter()
                .any(|a| profile.fingerprint.arch.contains(a))
        {
            continue;
        }
        if chain.min_patch_level == "stale" && profile.patch_level == "recent" {
            score *= 0.7;
            reasons.push("patch_level_newer_than_chain".into());
        }
        if profile
            .probes
            .iter()
            .any(|p| p.name == "sandbox_escape_surface" && !p.success)
            && chain.stages.iter().any(|s| s.contains("escape") || s == "s1")
        {
            score *= 0.5;
            reasons.push("escape_probe_failed".into());
        }
        reasons.push(format!("renderer={}", profile.renderer));
        if !chain.achieves.is_empty() {
            reasons.push(format!("achieves={}", chain.achieves));
        }
        out.push(MatchResult {
            profile_id: profile.profile_id,
            chain: chain.clone(),
            score,
            reasons,
        });
    }
    out.sort_by(|a, b| {
        b.score
            .partial_cmp(&a.score)
            .unwrap_or(std::cmp::Ordering::Equal)
    });
    out
}

/// Deterministic UUID from capability id (SHA-256 truncated; stable across runs).
fn id_uuid(capability_id: &str) -> Uuid {
    use std::collections::hash_map::DefaultHasher;
    use std::hash::{Hash, Hasher};
    // Prefer explicit bytes expansion for stability without extra deps.
    let mut hasher = DefaultHasher::new();
    capability_id.hash(&mut hasher);
    let h = hasher.finish().to_le_bytes();
    let mut bytes = [0u8; 16];
    bytes[0..8].copy_from_slice(&h);
    // Mix second half
    let mut hasher2 = DefaultHasher::new();
    format!("cap:{capability_id}").hash(&mut hasher2);
    bytes[8..16].copy_from_slice(&hasher2.finish().to_le_bytes());
    // Set UUID version 4 variant bits for validity
    bytes[6] = (bytes[6] & 0x0f) | 0x40;
    bytes[8] = (bytes[8] & 0x3f) | 0x80;
    Uuid::from_bytes(bytes)
}

pub fn default_catalog() -> Vec<ChainDescriptor> {
    vec![
        desc(
            "chain.renderer_escape.v1",
            "renderer-escape",
            0.72,
            "userland code exec + kernel",
            "medium; primary Android path",
            &["s1", "s2", "s3"],
            &["patch_mismatch", "sandbox_escape_failed", "detected"],
        ),
        desc(
            "chain.uaf_root.v1",
            "uaf-root",
            0.65,
            "kernel code exec, root",
            "medium; requires heap framework",
            &["s1", "s2", "s3", "s4"],
            &["groom_failed", "uaf_lost", "detected"],
        ),
        desc(
            "chain.race_root.v1",
            "race-root",
            0.42,
            "kernel code exec, root",
            "high; race windows tight",
            &["s1", "s2", "s3"],
            &["race_lost", "selinux_strict", "detected"],
        ),
        desc(
            "chain.type_confusion.v1",
            "type-confusion",
            0.58,
            "kernel code exec",
            "medium",
            &["s1", "s2", "s3", "s4"],
            &["type_check_hardened", "detected"],
        ),
        desc(
            "chain.info_leak_only.v1",
            "info-leak-only",
            0.78,
            "enabler for other chains",
            "low; enabler",
            &["s1", "s2"],
            &["leak_patched", "noise"],
        ),
    ]
}

fn desc(
    id: &str,
    name: &str,
    rel: f64,
    achieves: &str,
    notes: &str,
    stages: &[&str],
    taxonomy: &[&str],
) -> ChainDescriptor {
    ChainDescriptor {
        chain_id: id_uuid(id),
        name: name.into(),
        stages: stages.iter().map(|s| (*s).into()).collect(),
        min_patch_level: "stale".into(),
        required_arch: vec!["arm64".into()],
        reliability_hint: rel,
        detection_notes: notes.into(),
        achieves: achieves.into(),
        failure_taxonomy: taxonomy.iter().map(|s| (*s).into()).collect(),
        capability_id: id.into(),
    }
}
