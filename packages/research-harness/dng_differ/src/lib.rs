//! dng_differ — the differential harness.
//!
//! Given a DNG buffer and a path to a target parser shared object, this runs
//! the buffer through the oracle and through the target, and reports every
//! divergence. A divergence is a bug candidate: the target accepted what the
//! oracle rejected, or the target computed a different size/offset/count.
//!
//! The target .so must expose:
//!
//!   int target_parse(const uint8_t *buf, size_t len, char *out_json, size_t out_cap);
//!
//! The target is expected to be a thin wrapper around the real parser that
//! emits the same JSON shape as the oracle. For libimagecodec / libheif the
//! team writes that wrapper once per target; the differ is target-agnostic.

use std::ffi::{c_char, c_int, CString};
use std::path::Path;

use libloading::{Library, Symbol};
use serde::{Deserialize, Serialize};

use dng_oracle::{Dimensions, Ifd, OracleReport};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Divergence {
    pub kind: DivergenceKind,
    pub detail: String,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum DivergenceKind {
    /// Oracle rejected the input but the target accepted it. This is the
    /// highest-value signal: it means the target is missing a bounds check
    /// the oracle has.
    OracleRejectedTargetAccepted,
    /// Oracle accepted but target rejected. Usually a compatibility issue
    /// (target is stricter), but can be interesting if the target rejects
    /// on an unchecked arithmetic path.
    OracleAcceptedTargetRejected,
    /// Both accepted but the interpretation of a dimension/offset differs.
    /// This is where count*width overflows and offset arithmetic bugs show up.
    InterpretationMismatch,
    /// The target crashed. This is a very strong signal: the oracle didn't
    /// crash on the same input.
    TargetCrashed,
    /// The target returned a result that doesn't parse as JSON.
    TargetMalformedOutput,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct DiffReport {
    pub buffer_len: u32,
    pub oracle: OracleReport,
    pub target_raw: Option<String>,
    pub target_parsed: Option<serde_json::Value>,
    pub divergences: Vec<Divergence>,
}

type TargetParseFn = unsafe extern "C" fn(*const u8, usize, *mut c_char, usize) -> c_int;

pub struct Target {
    _lib: Library,
    parse: TargetParseFn,
    path: String,
}

impl std::fmt::Debug for Target {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        f.debug_struct("Target").field("path", &self.path).finish_non_exhaustive()
    }
}

impl Target {
    pub fn load(path: &Path) -> Result<Self, String> {
        // SAFETY: dlopen of an untrusted binary is the entire point of this
        // module. The caller has authorized the target.
        let lib = unsafe { Library::new(path) }.map_err(|e| format!("load: {e}"))?;
        let parse: TargetParseFn = unsafe {
            let s: Symbol<TargetParseFn> =
                lib.get(b"target_parse\0").map_err(|e| format!("symbol target_parse: {e}"))?;
            *s
        };
        Ok(Self { _lib: lib, parse, path: path.display().to_string() })
    }

    pub fn parse_buffer(&self, buf: &[u8]) -> Result<String, String> {
        let mut out = vec![0u8; 1024 * 1024]; // 1 MiB, generous
        // SAFETY: out is a valid mutable buffer; buf is valid for len; the
        // target is required to null-terminate or return a size that fits.
        let rc = unsafe {
            (self.parse)(buf.as_ptr(), buf.len(), out.as_mut_ptr() as *mut c_char, out.len())
        };
        if rc < 0 {
            return Err(format!("target returned {rc}"));
        }
        let n = out.iter().position(|&b| b == 0).unwrap_or(out.len());
        String::from_utf8(out[..n].to_vec()).map_err(|e| format!("utf8: {e}"))
    }
}

/// Compare an oracle report to a target's JSON interpretation. Returns the
/// divergences. Never panics; a target that crashes is reported as a
/// divergence, not a crash of the differ.
pub fn diff(oracle: &OracleReport, target_raw: Option<&str>) -> Vec<Divergence> {
    let mut out = Vec::new();
    let target = match target_raw {
        Some(s) => match serde_json::from_str::<serde_json::Value>(s) {
            Ok(v) => v,
            Err(e) => {
                out.push(Divergence {
                    kind: DivergenceKind::TargetMalformedOutput,
                    detail: format!("target JSON parse: {e}"),
                });
                return out;
            }
        },
        None => {
            out.push(Divergence {
                kind: DivergenceKind::TargetCrashed,
                detail: "target returned no output (crash or signal)".into(),
            });
            return out;
        }
    };

    let target_accepted = target.get("accepted").and_then(|v| v.as_bool()).unwrap_or(false);

    if !oracle.accepted && target_accepted {
        out.push(Divergence {
            kind: DivergenceKind::OracleRejectedTargetAccepted,
            detail: format!(
                "oracle rejected: {}; target accepted",
                oracle.rejection_reason.clone().unwrap_or_default()
            ),
        });
    } else if oracle.accepted && !target_accepted {
        out.push(Divergence {
            kind: DivergenceKind::OracleAcceptedTargetRejected,
            detail: "oracle accepted; target rejected".into(),
        });
    }

    // Compare dimensions if the target exposes them.
    if let Some(tdims) = target.get("dimensions") {
        compare_dims(&oracle.dimensions, tdims, &mut out);
    }

    // Compare IFD entry counts and resolved byte sizes.
    if let (Some(oi), Some(ti)) = (&oracle.ifd, target.get("ifd")) {
        compare_ifd(oi, ti, &mut out);
    }

    out
}

fn compare_dims(o: &Dimensions, t: &serde_json::Value, out: &mut Vec<Divergence>) {
    for (field, ov) in [
        ("width", o.width),
        ("height", o.height),
        ("rows_per_strip", o.rows_per_strip),
        ("tile_width", o.tile_width),
        ("tile_length", o.tile_length),
    ] {
        let tv = t.get(field).and_then(|v| v.as_u64()).map(|v| v as u32);
        if ov != tv {
            out.push(Divergence {
                kind: DivergenceKind::InterpretationMismatch,
                detail: format!("dimension {field}: oracle={:?} target={:?}", ov, tv),
            });
        }
    }
    for (field, ov) in [
        ("strip_count", o.strip_count),
        ("tile_count_x", o.tile_count_x),
        ("tile_count_y", o.tile_count_y),
        ("tile_total", o.tile_total),
    ] {
        let tv = t.get(field).and_then(|v| v.as_u64());
        if ov != tv {
            out.push(Divergence {
                kind: DivergenceKind::InterpretationMismatch,
                detail: format!("count {field}: oracle={:?} target={:?}", ov, tv),
            });
        }
    }
}

fn compare_ifd(o: &Ifd, t: &serde_json::Value, out: &mut Vec<Divergence>) {
    let tcount = t.get("entry_count").and_then(|v| v.as_u64()).map(|v| v as u16);
    if Some(o.entry_count) != tcount {
        out.push(Divergence {
            kind: DivergenceKind::InterpretationMismatch,
            detail: format!("IFD entry_count: oracle={} target={:?}", o.entry_count, tcount),
        });
    }
    // Compare per-entry resolved byte sizes where both expose them.
    if let Some(tentries) = t.get("entries").and_then(|v| v.as_array()) {
        for (i, oe) in o.entries.iter().enumerate() {
            let Some(te) = tentries.get(i) else { continue };
            let tbytes = te
                .get("resolved")
                .and_then(|r| match r.get("kind").and_then(|k| k.as_str()) {
                    Some("Inline") => r.get("bytes").and_then(|b| b.as_array()).map(|a| a.len() as u32),
                    Some("OutOfLine") => r.get("bytes").and_then(|b| b.as_u64()).map(|v| v as u32),
                    _ => None,
                });
            let obytes = match &oe.resolved {
                dng_oracle::Resolved::Inline { bytes } => Some(bytes.len() as u32),
                dng_oracle::Resolved::OutOfLine { bytes, .. } => Some(*bytes),
                dng_oracle::Resolved::Unresolved { .. } => None,
            };
            if obytes != tbytes {
                out.push(Divergence {
                    kind: DivergenceKind::InterpretationMismatch,
                    detail: format!(
                        "IFD entry {i} (tag 0x{:04x}): oracle bytes={:?} target bytes={:?}",
                        oe.tag, obytes, tbytes
                    ),
                });
            }
        }
    }
}

/// Convenience: load target, run both, diff. Does not catch panics in the
/// target; the target is responsible for its own safety.
pub fn run(target_path: &Path, buf: &[u8]) -> Result<DiffReport, String> {
    let oracle = dng_oracle::parse(buf);
    let target = Target::load(target_path)?;
    let target_raw = target.parse_buffer(buf).ok();
    let target_parsed = target_raw
        .as_deref()
        .and_then(|s| serde_json::from_str::<serde_json::Value>(s).ok());
    let divergences = diff(&oracle, target_raw.as_deref());
    Ok(DiffReport {
        buffer_len: buf.len() as u32,
        oracle,
        target_raw,
        target_parsed,
        divergences,
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn divergence_when_oracle_rejects_and_target_accepts() {
        let oracle = dng_oracle::parse(&[0u8; 3]);
        let target = r#"{"accepted": true, "dimensions": {}}"#;
        let d = diff(&oracle, Some(target));
        assert!(d.iter().any(|x| x.kind == DivergenceKind::OracleRejectedTargetAccepted));
    }

    #[test]
    fn no_divergence_when_both_reject() {
        let oracle = dng_oracle::parse(&[0u8; 3]);
        let target = r#"{"accepted": false}"#;
        let d = diff(&oracle, Some(target));
        assert!(d.is_empty());
    }

    #[test]
    fn malformed_target_json_reported() {
        let oracle = dng_oracle::parse(&[0u8; 3]);
        let d = diff(&oracle, Some("not json"));
        assert!(d.iter().any(|x| x.kind == DivergenceKind::TargetMalformedOutput));
    }

    #[test]
    fn null_target_reported_as_crash() {
        let oracle = dng_oracle::parse(&[0u8; 3]);
        let d = diff(&oracle, None);
        assert!(d.iter().any(|x| x.kind == DivergenceKind::TargetCrashed));
    }
}
