use agent_core::local_queue::Priority;
use agent_core::traffic_shaper::{ShapeConfig, TrafficShaper};
use std::time::Duration;

#[test]
fn i3_shaper_never_exceeds_batch_cap() {
    let mut s = TrafficShaper::new(ShapeConfig {
        max_bytes_per_sec: 1_000_000,
        min_batch_bytes: 1,
        max_batch_bytes: 500,
        jitter_max: Duration::ZERO,
    });
    for _ in 0..100 {
        let d = s.decide(1_000_000, Priority::High);
        assert!(d.batch_bytes <= 500);
    }
}

#[test]
fn i3_shaper_prioritizes_critical_for_immediate_send() {
    let mut s = TrafficShaper::new(ShapeConfig {
        max_bytes_per_sec: 1_000_000,
        min_batch_bytes: 1,
        max_batch_bytes: 10_000,
        jitter_max: Duration::from_millis(100),
    });
    let crit = s.decide(1000, Priority::Critical);
    let low = s.decide(1000, Priority::Low);
    assert_eq!(crit.delay, Duration::ZERO);
    assert!(low.delay > crit.delay);
}
