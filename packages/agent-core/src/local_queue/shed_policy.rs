use crate::local_queue::{LocalQueue, Priority};

#[derive(Debug, Clone)]
pub struct ShedConfig {
    pub critical: u8,
    pub high: u8,
    pub normal: u8,
    pub low: u8,
}

impl ShedConfig {
    pub fn from_policy(critical: u8, high: u8, normal: u8, low: u8) -> Self {
        Self { critical, high, normal, low }
    }

    pub fn percent_for(&self, p: Priority) -> u8 {
        match p {
            Priority::Critical => self.critical,
            Priority::High => self.high,
            Priority::Normal => self.normal,
            Priority::Low => self.low,
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ShedResult {
    pub shed: usize,
    pub remaining: usize,
    pub pressure_pct: u8,
}

pub fn pressure_pct(q: &LocalQueue) -> u8 {
    let cap = q.config().max_records;
    if cap == 0 {
        return 100;
    }
    let used = q.len();
    let p = (used * 100) / cap;
    u8::try_from(p.min(100)).unwrap_or(100)
}

pub fn shed_for_priority(q: &mut LocalQueue, cfg: &ShedConfig, priority: Priority) -> ShedResult {
    let pressure = pressure_pct(q);
    let threshold = cfg.percent_for(priority);
    if threshold == 0 || pressure <= threshold {
        return ShedResult {
            shed: 0,
            remaining: q.len(),
            pressure_pct: pressure,
        };
    }

    let mut shed = 0usize;
    let mut kept: Vec<_> = Vec::with_capacity(q.len());
    while let Some(rec) = q.dequeue() {
        if rec.priority >= priority {
            shed += 1;
        } else {
            kept.push(rec);
        }
    }
    let _ = q.requeue_front(kept);
    ShedResult {
        shed,
        remaining: q.len(),
        pressure_pct: pressure,
    }
}

pub fn shed_all(q: &mut LocalQueue, cfg: &ShedConfig) -> (usize, usize, usize, usize) {
    let a = shed_for_priority(q, cfg, Priority::Low).shed;
    let b = shed_for_priority(q, cfg, Priority::Normal).shed;
    let c = shed_for_priority(q, cfg, Priority::High).shed;
    let d = shed_for_priority(q, cfg, Priority::Critical).shed;
    (a, b, c, d)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::local_queue::QueueConfig;

    fn q(cap: usize) -> LocalQueue {
        LocalQueue::new(QueueConfig {
            max_records: cap,
            max_bytes: 1 << 30,
            max_record_bytes: 4096,
        })
    }

    #[test]
    fn pressure_zero_when_empty() {
        let q = q(10);
        assert_eq!(pressure_pct(&q), 0);
    }

    #[test]
    fn pressure_full_at_cap() {
        let mut q = q(10);
        for _ in 0..10 {
            q.enqueue(Priority::Normal, b"x".to_vec()).unwrap();
        }
        assert_eq!(pressure_pct(&q), 100);
    }

    #[test]
    fn under_threshold_sheds_nothing() {
        let mut q = q(10);
        for _ in 0..5 {
            q.enqueue(Priority::Low, b"x".to_vec()).unwrap();
        }
        let cfg = ShedConfig::from_policy(0, 80, 60, 60);
        let r = shed_for_priority(&mut q, &cfg, Priority::Low);
        assert_eq!(r.shed, 0);
        assert_eq!(q.len(), 5);
    }

    #[test]
    fn over_threshold_sheds_that_priority_and_below() {
        let mut q = q(10);
        for _ in 0..5 {
            q.enqueue(Priority::Low, b"l".to_vec()).unwrap();
        }
        for _ in 0..5 {
            q.enqueue(Priority::Normal, b"n".to_vec()).unwrap();
        }
        let cfg = ShedConfig::from_policy(0, 80, 40, 40);
        let r = shed_for_priority(&mut q, &cfg, Priority::Normal);
        assert!(r.shed >= 5, "shed {}", r.shed);
        assert!(q.len() < 10);
        assert!(q.records_priority_above(Priority::Normal) == 0);
    }

    #[test]
    fn critical_never_shed_under_policy() {
        let mut q = q(10);
        for _ in 0..10 {
            q.enqueue(Priority::Critical, b"c".to_vec()).unwrap();
        }
        let cfg = ShedConfig::from_policy(0, 80, 60, 40);
        let r = shed_for_priority(&mut q, &cfg, Priority::Critical);
        assert_eq!(r.shed, 0);
        assert_eq!(q.len(), 10);
    }

    #[test]
    fn shed_all_runs_in_order() {
        let mut q = q(10);
        for _ in 0..4 {
            q.enqueue(Priority::Low, b"l".to_vec()).unwrap();
        }
        for _ in 0..3 {
            q.enqueue(Priority::Normal, b"n".to_vec()).unwrap();
        }
        for _ in 0..3 {
            q.enqueue(Priority::High, b"h".to_vec()).unwrap();
        }
        let cfg = ShedConfig::from_policy(0, 80, 60, 40);
        let (low, normal, high, critical) = shed_all(&mut q, &cfg);
        assert!(low + normal + high + critical >= 1);
        assert_eq!(critical, 0);
    }
}
