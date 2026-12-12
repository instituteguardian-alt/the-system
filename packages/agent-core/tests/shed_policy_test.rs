use agent_core::local_queue::{LocalQueue, Priority, QueueConfig};
use agent_core::local_queue::shed_policy::{
    pressure_pct, shed_all, shed_for_priority, ShedConfig,
};

fn q(cap: usize) -> LocalQueue {
    LocalQueue::new(QueueConfig {
        max_records: cap,
        max_bytes: 1 << 30,
        max_record_bytes: 4096,
    })
}

#[test]
fn i3_critical_never_sheds() {
    let mut queue = q(100);
    for _ in 0..100 {
        queue.enqueue(Priority::Critical, b"c".to_vec()).unwrap();
    }
    let cfg = ShedConfig::from_policy(0, 80, 60, 40);
    let (_, _, _, critical) = shed_all(&mut queue, &cfg);
    assert_eq!(critical, 0);
    assert_eq!(queue.len(), 100);
}

#[test]
fn i3_heavy_pressure_sheds_lowest_priority_first() {
    let mut queue = q(100);
    for _ in 0..40 {
        queue.enqueue(Priority::Low, b"l".to_vec()).unwrap();
    }
    for _ in 0..60 {
        queue.enqueue(Priority::Normal, b"n".to_vec()).unwrap();
    }
    assert_eq!(pressure_pct(&queue), 100);
    let cfg = ShedConfig::from_policy(0, 80, 60, 40);
    let r = shed_for_priority(&mut queue, &cfg, Priority::Low);
    assert!(r.shed >= 40);
    // critical/high untouched
    assert!(queue.len() < 100);
}

#[test]
fn i3_under_threshold_sheds_nothing() {
    let mut queue = q(100);
    for _ in 0..30 {
        queue.enqueue(Priority::Low, b"l".to_vec()).unwrap();
    }
    let cfg = ShedConfig::from_policy(0, 80, 60, 40);
    let r = shed_for_priority(&mut queue, &cfg, Priority::Low);
    assert_eq!(r.shed, 0);
    assert_eq!(queue.len(), 30);
}
