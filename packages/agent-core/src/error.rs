use thiserror::Error;

#[derive(Debug, Error)]
pub enum AgentError {
    #[error("state machine: {0}")]
    State(#[from] StateError),

    #[error("policy: {0}")]
    Policy(#[from] PolicyError),

    #[error("queue: {0}")]
    Queue(#[from] QueueError),

    #[error("transport: {0}")]
    Transport(#[from] TransportError),

    #[error("budget: {0}")]
    Budget(#[from] BudgetError),

    #[error("serialization: {0}")]
    Serialization(#[from] serde_json::Error),
}

#[derive(Debug, Error, PartialEq, Eq)]
pub enum StateError {
    #[error("epoch regression: have {have}, got {got}")]
    EpochStale { have: u64, got: u64 },

    #[error("policy version regression: have {have}, got {got}")]
    PolicyVersionStale { have: u64, got: u64 },

    #[error("invalid transition: {from} -> {to} (reason: {reason})")]
    InvalidTransition {
        from: &'static str,
        to: &'static str,
        reason: &'static str,
    },

    #[error("client sequence regression: have {have}, got {got}")]
    ClientSeqStale { have: u64, got: u64 },

    #[error("endpoint id mismatch: expected {expected}, got {got}")]
    EndpointMismatch { expected: String, got: String },
}

#[derive(Debug, Error, PartialEq, Eq)]
pub enum PolicyError {
    #[error("policy version regression: have {have}, got {got}")]
    VersionStale { have: u64, got: u64 },

    #[error("policy signature invalid")]
    SignatureInvalid,

    #[error("policy signature missing")]
    SignatureMissing,

    #[error("policy not yet valid: issued_at {issued_at} is in the future")]
    NotYetValid { issued_at: String },

    #[error("policy expired at {expires_at}")]
    Expired { expires_at: String },

    #[error("policy missing required field: {field}")]
    MissingField { field: &'static str },

    #[error("policy tenant mismatch: expected {expected}, got {got}")]
    TenantMismatch { expected: String, got: String },

    #[error("policy malformed: {reason}")]
    Malformed { reason: String },
}

#[derive(Debug, Error, PartialEq, Eq)]
pub enum QueueError {
    #[error("queue full: {len}/{cap} records")]
    Full { len: usize, cap: usize },

    #[error("queue byte capacity exceeded: {bytes}/{max_bytes} bytes ({len} records)")]
    BytesFull {
        len: usize,
        bytes: usize,
        max_bytes: usize,
    },

    #[error("record too large: {size} bytes exceeds {max}")]
    TooLarge { size: usize, max: usize },

    #[error("queue poisoned")]
    Poisoned,

    #[error("invalid queue config: {reason}")]
    InvalidConfig { reason: &'static str },
}

#[derive(Debug, Error)]
pub enum TransportError {
    #[error("network: {0}")]
    Network(String),

    #[error("server rejected batch: status {status}, reason {reason}")]
    Rejected { status: u16, reason: String },

    #[error("rate limited: retry after {retry_after_ms}ms")]
    RateLimited { retry_after_ms: u64 },

    #[error("idempotency conflict for key {key}")]
    IdempotencyConflict { key: String },

    #[error("idempotency store unavailable")]
    IdempotencyUnavailable,
}

#[derive(Debug, Error, PartialEq, Eq)]
pub enum BudgetError {
    #[error("daily byte budget exhausted: {used}/{limit}")]
    BytesExhausted { used: u64, limit: u64 },

    #[error("hourly event budget exhausted: {used}/{limit}")]
    EventsExhausted { used: u64, limit: u64 },
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn state_error_display_carries_numbers() {
        let e = StateError::EpochStale { have: 5, got: 3 };
        let s = e.to_string();
        assert!(s.contains('5') && s.contains('3'), "got {s}");
    }

    #[test]
    fn errors_convert_into_agent_error() {
        fn takes_agent(_: AgentError) {}
        takes_agent(AgentError::State(StateError::EpochStale { have: 1, got: 0 }));
        takes_agent(AgentError::Queue(QueueError::Full { len: 10, cap: 10 }));
        takes_agent(AgentError::Policy(PolicyError::SignatureInvalid));
    }
}
