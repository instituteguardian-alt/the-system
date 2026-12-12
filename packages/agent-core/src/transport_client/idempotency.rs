use std::collections::HashMap;
use std::time::{Duration, Instant};

use crate::transport_client::BatchResponse;

pub const DEFAULT_BATCH_TTL: Duration = Duration::from_secs(7 * 24 * 60 * 60);
pub const DEFAULT_MAX_ENTRIES: usize = 10_000;

#[derive(Debug, Clone, PartialEq, Eq, Hash)]
pub struct IdempotencyKey(pub String);

impl IdempotencyKey {
    pub fn new(s: impl Into<String>) -> Self {
        Self(s.into())
    }
}

#[derive(Debug)]
struct Entry {
    response: BatchResponse,
    inserted: Instant,
    expires: Instant,
}

#[derive(Debug)]
pub struct IdempotencyStore {
    ttl: Duration,
    max_entries: usize,
    map: HashMap<IdempotencyKey, Entry>,
}

impl IdempotencyStore {
    pub fn new(ttl: Duration) -> Self {
        Self {
            ttl,
            max_entries: DEFAULT_MAX_ENTRIES,
            map: HashMap::new(),
        }
    }

    pub fn with_max_entries(mut self, max: usize) -> Self {
        self.max_entries = max.max(1);
        self
    }

    pub fn len(&self) -> usize {
        self.map.len()
    }

    pub fn is_empty(&self) -> bool {
        self.map.is_empty()
    }

    pub fn get(&mut self, key: &IdempotencyKey) -> Option<BatchResponse> {
        let now = Instant::now();
        self.evict_expired(now);
        self.map.get(key).map(|e| e.response.clone())
    }

    pub fn put(&mut self, key: IdempotencyKey, response: BatchResponse) {
        let now = Instant::now();
        self.evict_expired(now);
        if self.map.len() >= self.max_entries && !self.map.contains_key(&key) {
            if let Some(oldest) = self
                .map
                .iter()
                .min_by_key(|(_, e)| e.inserted)
                .map(|(k, _)| k.clone())
            {
                self.map.remove(&oldest);
            }
        }
        let expires = now + self.ttl;
        self.map.insert(
            key,
            Entry {
                response,
                inserted: now,
                expires,
            },
        );
    }

    pub fn evict_expired(&mut self, now: Instant) {
        self.map.retain(|_, e| e.expires > now);
    }

    pub fn ttl(&self) -> Duration {
        self.ttl
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn resp() -> BatchResponse {
        BatchResponse {
            accepted_seqs: vec![1, 2, 3],
            rejected_seqs: vec![],
            server_epoch: 7,
            retry_after: None,
        }
    }

    #[test]
    fn put_then_get_returns_same_response() {
        let mut s = IdempotencyStore::new(Duration::from_secs(60));
        let k = IdempotencyKey::new("k1");
        s.put(k.clone(), resp());
        assert_eq!(s.get(&k).unwrap(), resp());
    }

    #[test]
    fn max_entries_evicts_oldest() {
        let mut s = IdempotencyStore::new(Duration::from_secs(60)).with_max_entries(2);
        s.put(IdempotencyKey::new("a"), resp());
        std::thread::sleep(Duration::from_millis(2));
        s.put(IdempotencyKey::new("b"), resp());
        s.put(IdempotencyKey::new("c"), resp());
        assert!(s.len() <= 2);
        assert!(s.get(&IdempotencyKey::new("a")).is_none());
    }
}
