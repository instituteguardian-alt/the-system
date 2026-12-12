use std::time::Duration;

use crate::local_queue::Priority;

#[derive(Debug, Clone)]
pub struct ShapeConfig {
    pub max_bytes_per_sec: u64,
    pub min_batch_bytes: usize,
    pub max_batch_bytes: usize,
    pub jitter_max: Duration,
}

impl Default for ShapeConfig {
    fn default() -> Self {
        Self {
            max_bytes_per_sec: 512 * 1024,
            min_batch_bytes: 1024,
            max_batch_bytes: 256 * 1024,
            jitter_max: Duration::from_millis(250),
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct ShapeDecision {
    pub batch_bytes: usize,
    pub delay: Duration,
}

#[derive(Debug)]
pub struct TrafficShaper {
    cfg: ShapeConfig,
    tokens: u64,
    last_refill: std::time::Instant,
}

impl TrafficShaper {
    pub fn new(cfg: ShapeConfig) -> Self {
        let tokens = cfg.max_bytes_per_sec;
        Self {
            cfg,
            tokens,
            last_refill: std::time::Instant::now(),
        }
    }

    fn refill(&mut self, now: std::time::Instant) {
        let elapsed = now.duration_since(self.last_refill);
        let add = self
            .cfg
            .max_bytes_per_sec
            .saturating_mul(elapsed.as_millis() as u64)
            / 1000;
        self.tokens = (self.tokens + add).min(self.cfg.max_bytes_per_sec);
        self.last_refill = now;
    }

    pub fn decide(&mut self, pending_bytes: usize, priority: Priority) -> ShapeDecision {
        let now = std::time::Instant::now();
        self.refill(now);

        let want = pending_bytes
            .min(self.cfg.max_batch_bytes)
            .min(self.tokens as usize);

        if want < self.cfg.min_batch_bytes {
            let deficit = (self.cfg.min_batch_bytes - want) as u64;
            let delay_ms = (deficit * 1000 / self.cfg.max_bytes_per_sec.max(1)).max(1);
            return ShapeDecision {
                batch_bytes: 0,
                delay: Duration::from_millis(delay_ms),
            };
        }

        let delay = match priority {
            Priority::Critical => Duration::ZERO,
            Priority::High => self.cfg.jitter_max / 4,
            Priority::Normal => self.cfg.jitter_max / 2,
            Priority::Low => self.cfg.jitter_max,
        };

        self.tokens -= want as u64;
        ShapeDecision { batch_bytes: want, delay }
    }

    pub fn available_tokens(&self) -> u64 {
        self.tokens
    }

    pub fn config(&self) -> &ShapeConfig {
        &self.cfg
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn fast_cfg() -> ShapeConfig {
        ShapeConfig {
            max_bytes_per_sec: 1_000_000,
            min_batch_bytes: 100,
            max_batch_bytes: 10_000,
            jitter_max: Duration::from_millis(40),
        }
    }

    #[test]
    fn critical_has_no_delay() {
        let mut s = TrafficShaper::new(fast_cfg());
        let d = s.decide(1000, Priority::Critical);
        assert_eq!(d.delay, Duration::ZERO);
        assert!(d.batch_bytes > 0);
    }

    #[test]
    fn low_has_max_jitter() {
        let mut s = TrafficShaper::new(fast_cfg());
        let d = s.decide(1000, Priority::Low);
        assert_eq!(d.delay, Duration::from_millis(40));
    }

    #[test]
    fn below_min_batch_returns_zero_batch_with_delay() {
        let mut s = TrafficShaper::new(fast_cfg());
        let d = s.decide(50, Priority::Normal);
        assert_eq!(d.batch_bytes, 0);
        assert!(d.delay > Duration::ZERO);
    }

    #[test]
    fn caps_batch_at_max() {
        let mut s = TrafficShaper::new(fast_cfg());
        let d = s.decide(1_000_000, Priority::High);
        assert!(d.batch_bytes <= 10_000);
    }

    #[test]
    fn tokens_deplete_then_refill() {
        let mut s = TrafficShaper::new(ShapeConfig {
            max_bytes_per_sec: 1000,
            min_batch_bytes: 1,
            max_batch_bytes: 1000,
            jitter_max: Duration::ZERO,
        });
        let d = s.decide(1000, Priority::High);
        assert_eq!(d.batch_bytes, 1000);
        assert_eq!(s.available_tokens(), 0);
        std::thread::sleep(Duration::from_millis(20));
        let d = s.decide(1000, Priority::High);
        assert!(d.batch_bytes > 0, "should refill after sleep");
    }
}
