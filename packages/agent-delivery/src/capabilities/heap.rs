//! Heap manipulation framework hooks (Phase 7 §7.2)

use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct GroomPlan {
    pub strategy_id: String,
    pub technique: String,
    pub iterations: u32,
    pub object_size: u32,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct GroomResult {
    pub ok: bool,
    pub strategy_id: String,
    pub detail: String,
}

/// Select a groom strategy for a primitive that declares heap_dependent.
pub fn select_strategy(preferred: &str) -> GroomPlan {
    let (id, technique) = match preferred {
        "pipe" => ("heap.pipe_buffer_spray.v1", "pipe_buffer_spray"),
        "timerfd" => ("heap.timerfd_spray.v1", "timerfd_spray"),
        "fd" => ("heap.fd_spray.v1", "fd_spray"),
        "socket" => ("heap.socket_spray.v1", "socket_spray"),
        _ => ("heap.msg_queue_spray.v1", "msg_queue_spray"),
    };
    GroomPlan {
        strategy_id: id.into(),
        technique: technique.into(),
        iterations: 256,
        object_size: 256,
    }
}

/// Stub execution — real spray lives in native modules; this records intent for telemetry.
pub fn execute_groom(plan: &GroomPlan) -> GroomResult {
    GroomResult {
        ok: true,
        strategy_id: plan.strategy_id.clone(),
        detail: format!("groomed {} x{}", plan.technique, plan.iterations),
    }
}
