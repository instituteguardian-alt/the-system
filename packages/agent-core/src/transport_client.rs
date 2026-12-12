use std::sync::Mutex;
use std::time::Duration;

use crate::error::TransportError;
use crate::local_queue::QueuedRecord;
use crate::transport_client::idempotency::{IdempotencyKey, IdempotencyStore, DEFAULT_BATCH_TTL};

pub mod idempotency;

#[derive(Debug, Clone)]
pub struct BatchRequest {
    pub idempotency_key: IdempotencyKey,
    pub records: Vec<QueuedRecord>,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct BatchResponse {
    pub accepted_seqs: Vec<u64>,
    pub rejected_seqs: Vec<(u64, u16, String)>,
    pub server_epoch: u64,
    pub retry_after: Option<Duration>,
}

pub trait Transport {
    fn send(&self, req: &BatchRequest) -> Result<BatchResponse, TransportError>;
}

pub type SleepFn = Box<dyn Fn(Duration) + Send + Sync>;

pub struct TransportClient<T: Transport> {
    transport: T,
    idem: Mutex<IdempotencyStore>,
    max_attempts: u32,
    backoff_base: Duration,
    backoff_cap: Duration,
    sleeper: Option<SleepFn>,
}

impl<T: Transport> TransportClient<T> {
    pub fn new(transport: T) -> Self {
        Self {
            transport,
            idem: Mutex::new(IdempotencyStore::new(DEFAULT_BATCH_TTL)),
            max_attempts: 3,
            backoff_base: Duration::from_millis(250),
            backoff_cap: Duration::from_secs(30),
            sleeper: None,
        }
    }

    pub fn with_backoff(mut self, base: Duration, cap: Duration, max_attempts: u32) -> Self {
        self.backoff_base = base;
        self.backoff_cap = cap;
        self.max_attempts = max_attempts;
        self
    }

    pub fn with_sleeper(mut self, sleeper: SleepFn) -> Self {
        self.sleeper = Some(sleeper);
        self
    }

    fn sleep(&self, d: Duration) {
        if d.is_zero() {
            return;
        }
        if let Some(ref s) = self.sleeper {
            s(d);
        } else {
            std::thread::sleep(d);
        }
    }

    fn lock_idem(&self) -> Result<std::sync::MutexGuard<'_, IdempotencyStore>, TransportError> {
        self.idem
            .lock()
            .map_err(|_| TransportError::IdempotencyUnavailable)
    }

    pub fn send(
        &self,
        batch_id: IdempotencyKey,
        records: Vec<QueuedRecord>,
    ) -> Result<BatchResponse, TransportError> {
        if records.is_empty() {
            return Ok(BatchResponse {
                accepted_seqs: vec![],
                rejected_seqs: vec![],
                server_epoch: 0,
                retry_after: None,
            });
        }

        if let Some(cached) = self.lock_idem()?.get(&batch_id) {
            return Ok(cached);
        }

        let req = BatchRequest {
            idempotency_key: batch_id.clone(),
            records,
        };
        let mut attempt = 0u32;
        let mut last_err: Option<TransportError> = None;

        while attempt < self.max_attempts {
            match self.transport.send(&req) {
                Ok(resp) => {
                    self.lock_idem()?.put(batch_id, resp.clone());
                    return Ok(resp);
                }
                Err(TransportError::RateLimited { retry_after_ms }) => {
                    last_err = Some(TransportError::RateLimited { retry_after_ms });
                    attempt += 1;
                    let delay = Duration::from_millis(retry_after_ms).max(self.backoff(attempt));
                    self.sleep(delay);
                }
                Err(TransportError::Network(msg)) => {
                    last_err = Some(TransportError::Network(msg));
                    attempt += 1;
                    self.sleep(self.backoff(attempt));
                }
                Err(e) => return Err(e),
            }
        }

        Err(last_err.unwrap_or_else(|| TransportError::Network("exhausted retries".into())))
    }

    fn backoff(&self, attempt: u32) -> Duration {
        let shift = attempt.saturating_sub(1).min(16);
        let ms = self
            .backoff_base
            .as_millis()
            .saturating_mul(1u128 << shift);
        let cap = self.backoff_cap.as_millis();
        let jitter = (attempt as u128 * 37) % (self.backoff_base.as_millis().max(1) / 4).max(1);
        let total = ms.min(cap).saturating_add(jitter);
        Duration::from_millis(u64::try_from(total).unwrap_or(u64::MAX))
    }

    pub fn cache_len(&self) -> usize {
        self.lock_idem().map(|g| g.len()).unwrap_or(0)
    }
}

#[derive(Debug, Default)]
pub struct InMemoryTransport {
    pub responses: Mutex<Vec<Result<BatchResponse, TransportError>>>,
    pub calls: Mutex<usize>,
}

impl InMemoryTransport {
    pub fn new() -> Self {
        Self::default()
    }

    pub fn push(&self, r: Result<BatchResponse, TransportError>) {
        self.responses.lock().expect("responses mutex").push(r);
    }

    pub fn call_count(&self) -> usize {
        *self.calls.lock().expect("calls mutex")
    }
}

impl Transport for InMemoryTransport {
    fn send(&self, _req: &BatchRequest) -> Result<BatchResponse, TransportError> {
        *self.calls.lock().expect("calls mutex") += 1;
        let mut q = self.responses.lock().expect("responses mutex");
        if q.is_empty() {
            return Err(TransportError::Network("no queued response".into()));
        }
        q.remove(0)
    }
}
