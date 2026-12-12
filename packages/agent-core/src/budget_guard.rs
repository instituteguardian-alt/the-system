use std::time::{Duration, Instant};

use crate::error::BudgetError;

#[derive(Debug, Clone)]
pub struct BudgetLimits {
    pub bytes_per_day: u64,
    pub events_per_hour: u64,
    pub day: Duration,
    pub hour: Duration,
}

impl Default for BudgetLimits {
    fn default() -> Self {
        Self {
            bytes_per_day: 256 * 1024 * 1024,
            events_per_hour: 50_000,
            day: Duration::from_secs(24 * 60 * 60),
            hour: Duration::from_secs(60 * 60),
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
struct Window {
    start: Instant,
    used: u64,
}

#[derive(Debug)]
pub struct BudgetGuard {
    limits: BudgetLimits,
    bytes: Window,
    events: Window,
}

impl BudgetGuard {
    pub fn new(limits: BudgetLimits) -> Self {
        let now = Instant::now();
        Self {
            limits,
            bytes: Window { start: now, used: 0 },
            events: Window { start: now, used: 0 },
        }
    }

    pub fn limits(&self) -> &BudgetLimits {
        &self.limits
    }

    pub fn bytes_used(&self) -> u64 {
        self.bytes.used
    }

    pub fn events_used(&self) -> u64 {
        self.events.used
    }

    fn roll(&mut self, now: Instant) {
        if now.duration_since(self.bytes.start) >= self.limits.day {
            self.bytes = Window { start: now, used: 0 };
        }
        if now.duration_since(self.events.start) >= self.limits.hour {
            self.events = Window { start: now, used: 0 };
        }
    }

    pub fn try_consume(&mut self, events: u64, bytes: u64) -> Result<(), BudgetError> {
        self.roll(Instant::now());

        if self.bytes.used.saturating_add(bytes) > self.limits.bytes_per_day {
            return Err(BudgetError::BytesExhausted {
                used: self.bytes.used,
                limit: self.limits.bytes_per_day,
            });
        }
        if self.events.used.saturating_add(events) > self.limits.events_per_hour {
            return Err(BudgetError::EventsExhausted {
                used: self.events.used,
                limit: self.limits.events_per_hour,
            });
        }
        self.bytes.used += bytes;
        self.events.used += events;
        Ok(())
    }

    pub fn remaining_bytes(&self) -> u64 {
        self.limits.bytes_per_day.saturating_sub(self.bytes.used)
    }

    pub fn remaining_events(&self) -> u64 {
        self.limits.events_per_hour.saturating_sub(self.events.used)
    }

    pub fn reset(&mut self) {
        let now = Instant::now();
        self.bytes = Window { start: now, used: 0 };
        self.events = Window { start: now, used: 0 };
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn limits(bytes: u64, events: u64) -> BudgetLimits {
        BudgetLimits {
            bytes_per_day: bytes,
            events_per_hour: events,
            day: Duration::from_secs(60),
            hour: Duration::from_secs(60),
        }
    }

    #[test]
    fn consume_within_limits_succeeds() {
        let mut g = BudgetGuard::new(limits(1000, 10));
        g.try_consume(1, 100).unwrap();
        assert_eq!(g.bytes_used(), 100);
        assert_eq!(g.events_used(), 1);
    }

    #[test]
    fn byte_limit_exceeded_rejected() {
        let mut g = BudgetGuard::new(limits(100, 100));
        let err = g.try_consume(1, 101).unwrap_err();
        assert!(matches!(err, BudgetError::BytesExhausted { used: 0, limit: 100 }));
        assert_eq!(g.bytes_used(), 0);
    }

    #[test]
    fn event_limit_exceeded_rejected() {
        let mut g = BudgetGuard::new(limits(1000, 1));
        g.try_consume(1, 10).unwrap();
        let err = g.try_consume(1, 10).unwrap_err();
        assert!(matches!(err, BudgetError::EventsExhausted { used: 1, limit: 1 }));
    }

    #[test]
    fn both_limits_checked_no_partial_consumption() {
        let mut g = BudgetGuard::new(limits(100, 10));
        // events ok, bytes would exceed -> no state change at all
        let err = g.try_consume(1, 101).unwrap_err();
        assert!(matches!(err, BudgetError::BytesExhausted { .. }));
        assert_eq!(g.bytes_used(), 0);
        assert_eq!(g.events_used(), 0);
    }

    #[test]
    fn remaining_tracks_usage() {
        let mut g = BudgetGuard::new(limits(100, 5));
        g.try_consume(2, 40).unwrap();
        assert_eq!(g.remaining_bytes(), 60);
        assert_eq!(g.remaining_events(), 3);
    }

    #[test]
    fn reset_clears_counters() {
        let mut g = BudgetGuard::new(limits(100, 5));
        g.try_consume(2, 40).unwrap();
        g.reset();
        assert_eq!(g.bytes_used(), 0);
        assert_eq!(g.events_used(), 0);
    }
}
