use thiserror::Error;

#[derive(Debug, Error)]
pub enum DeliveryError {
    #[error("load {path}: {detail}")]
    Load { path: String, detail: String },

    #[error("missing symbol {symbol}: {detail}")]
    Symbol { symbol: String, detail: String },

    #[error("ABI mismatch: expected major {expected_major}, got {got_major}")]
    AbiMismatch {
        expected_major: u16,
        got_major: u16,
    },

    #[error("exploit invoke returned non-zero rc: {rc}")]
    Invoke { rc: i32 },

    #[error("orchestrator: {0}")]
    Orchestrator(String),

    #[error("no exploit registered for fingerprint {fingerprint}")]
    NoExploit { fingerprint: String },
}
