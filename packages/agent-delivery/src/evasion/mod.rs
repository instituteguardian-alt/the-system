pub mod env_detect;
pub mod kill_switch;
pub mod log_erase;
pub mod c2_feedback;

pub use env_detect::{Environment, EnvironmentReport};
pub use kill_switch::{KillReason, KillSwitch};
pub use log_erase::LogEraser;
pub use c2_feedback::{C2Feedback, FailureTaxonomy};
