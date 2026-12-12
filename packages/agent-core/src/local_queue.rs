use std::collections::VecDeque;

use crate::error::QueueError;

pub mod shed_policy;

#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord)]
pub enum Priority {
    Critical = 0,
    High = 1,
    Normal = 2,
    Low = 3,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct QueuedRecord {
    pub client_seq: u64,
    pub priority: Priority,
    pub size_bytes: usize,
    pub payload: Vec<u8>,
}

impl QueuedRecord {
    pub fn new(client_seq: u64, priority: Priority, payload: Vec<u8>) -> Self {
        let size_bytes = payload.len();
        Self { client_seq, priority, size_bytes, payload }
    }
}

#[derive(Debug, Clone)]
pub struct QueueConfig {
    pub max_records: usize,
    pub max_bytes: usize,
    pub max_record_bytes: usize,
}

impl Default for QueueConfig {
    fn default() -> Self {
        Self {
            max_records: 10_000,
            max_bytes: 64 * 1024 * 1024,
            max_record_bytes: 1024 * 1024,
        }
    }
}

#[derive(Debug)]
pub struct LocalQueue {
    cfg: QueueConfig,
    records: VecDeque<QueuedRecord>,
    bytes: usize,
    next_seq: u64,
    poisoned: bool,
}

impl LocalQueue {
    pub fn new(cfg: QueueConfig) -> Self {
        Self {
            cfg,
            records: VecDeque::new(),
            bytes: 0,
            next_seq: 1,
            poisoned: false,
        }
    }

    pub fn len(&self) -> usize {
        self.records.len()
    }

    pub fn is_empty(&self) -> bool {
        self.records.is_empty()
    }

    pub fn bytes(&self) -> usize {
        self.bytes
    }

    pub fn config(&self) -> &QueueConfig {
        &self.cfg
    }

    pub fn next_client_seq(&self) -> u64 {
        self.next_seq
    }

    pub fn records_priority_above(&self, p: Priority) -> usize {
        self.records.iter().filter(|r| r.priority < p).count()
    }

    pub fn records_at_priority(&self, p: Priority) -> usize {
        self.records.iter().filter(|r| r.priority == p).count()
    }

    pub fn enqueue(&mut self, priority: Priority, payload: Vec<u8>) -> Result<u64, QueueError> {
        if self.poisoned {
            return Err(QueueError::Poisoned);
        }
        if payload.len() > self.cfg.max_record_bytes {
            return Err(QueueError::TooLarge {
                size: payload.len(),
                max: self.cfg.max_record_bytes,
            });
        }
        if self.records.len() + 1 > self.cfg.max_records {
            return Err(QueueError::Full {
                len: self.records.len(),
                cap: self.cfg.max_records,
            });
        }
        if self.bytes + payload.len() > self.cfg.max_bytes {
            return Err(QueueError::BytesFull {
                len: self.records.len(),
                bytes: self.bytes,
                max_bytes: self.cfg.max_bytes,
            });
        }
        let seq = self.next_seq;
        self.next_seq = self.next_seq.wrapping_add(1);
        let rec = QueuedRecord::new(seq, priority, payload);
        self.bytes += rec.size_bytes;
        self.insert_ordered(rec);
        Ok(seq)
    }

    fn insert_ordered(&mut self, rec: QueuedRecord) {
        let idx = self
            .records
            .iter()
            .position(|r| {
                (r.priority, r.client_seq) > (rec.priority, rec.client_seq)
            })
            .unwrap_or(self.records.len());
        self.records.insert(idx, rec);
    }

    pub fn peek(&self) -> Option<&QueuedRecord> {
        self.records.front()
    }

    pub fn dequeue(&mut self) -> Option<QueuedRecord> {
        let rec = self.records.pop_front()?;
        self.bytes -= rec.size_bytes;
        Some(rec)
    }

    pub fn drain_batch(&mut self, max_records: usize, max_bytes: usize) -> Vec<QueuedRecord> {
        let mut out = Vec::new();
        let mut bytes = 0usize;
        while out.len() < max_records {
            match self.records.front() {
                Some(r) if bytes + r.size_bytes <= max_bytes => {
                    bytes += r.size_bytes;
                    let r = self.records.pop_front().expect("front exists");
                    self.bytes -= r.size_bytes;
                    out.push(r);
                }
                _ => break,
            }
        }
        out
    }

    pub fn requeue_front(&mut self, batch: Vec<QueuedRecord>) -> Result<(), QueueError> {
        if batch.is_empty() {
            return Ok(());
        }
        let add_records = batch.len();
        let add_bytes: usize = batch.iter().map(|r| r.size_bytes).sum();
        if self.records.len() + add_records > self.cfg.max_records {
            return Err(QueueError::Full {
                len: self.records.len(),
                cap: self.cfg.max_records,
            });
        }
        if self.bytes + add_bytes > self.cfg.max_bytes {
            return Err(QueueError::BytesFull {
                len: self.records.len(),
                bytes: self.bytes,
                max_bytes: self.cfg.max_bytes,
            });
        }
        for rec in batch.into_iter().rev() {
            self.bytes += rec.size_bytes;
            self.records.push_front(rec);
        }
        Ok(())
    }

    /// Requeue even if over capacity by dropping lowest-urgency tail records.
    pub fn requeue_front_force(&mut self, batch: Vec<QueuedRecord>) {
        if batch.is_empty() {
            return;
        }
        let add_records = batch.len();
        let add_bytes: usize = batch.iter().map(|r| r.size_bytes).sum();
        while self.records.len() + add_records > self.cfg.max_records
            || self.bytes + add_bytes > self.cfg.max_bytes
        {
            if let Some(dropped) = self.records.pop_back() {
                self.bytes = self.bytes.saturating_sub(dropped.size_bytes);
            } else {
                break;
            }
        }
        for rec in batch.into_iter().rev() {
            if rec.size_bytes > self.cfg.max_bytes {
                continue;
            }
            if self.records.len() >= self.cfg.max_records
                || self.bytes + rec.size_bytes > self.cfg.max_bytes
            {
                break;
            }
            self.bytes += rec.size_bytes;
            self.records.push_front(rec);
        }
    }

    pub fn clear(&mut self) {
        self.records.clear();
        self.bytes = 0;
    }

    pub fn poison(&mut self) {
        self.poisoned = true;
    }

    pub fn is_poisoned(&self) -> bool {
        self.poisoned
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn q(cap: usize) -> LocalQueue {
        LocalQueue::new(QueueConfig {
            max_records: cap,
            max_bytes: 1024 * 1024,
            max_record_bytes: 4096,
        })
    }

    #[test]
    fn enqueue_assigns_monotonic_seq() {
        let mut q = q(10);
        assert_eq!(q.enqueue(Priority::Normal, b"a".to_vec()).unwrap(), 1);
        assert_eq!(q.enqueue(Priority::Normal, b"b".to_vec()).unwrap(), 2);
        assert_eq!(q.enqueue(Priority::Normal, b"c".to_vec()).unwrap(), 3);
    }

    #[test]
    fn dequeue_returns_lowest_priority_enum_first() {
        let mut q = q(10);
        q.enqueue(Priority::Low, b"low".to_vec()).unwrap();
        q.enqueue(Priority::Critical, b"crit".to_vec()).unwrap();
        q.enqueue(Priority::Normal, b"norm".to_vec()).unwrap();
        assert_eq!(q.dequeue().unwrap().priority, Priority::Critical);
        assert_eq!(q.dequeue().unwrap().priority, Priority::Normal);
        assert_eq!(q.dequeue().unwrap().priority, Priority::Low);
    }

    #[test]
    fn fifo_within_same_priority() {
        let mut q = q(10);
        q.enqueue(Priority::Normal, b"1".to_vec()).unwrap();
        q.enqueue(Priority::Normal, b"2".to_vec()).unwrap();
        q.enqueue(Priority::Normal, b"3".to_vec()).unwrap();
        assert_eq!(q.dequeue().unwrap().client_seq, 1);
        assert_eq!(q.dequeue().unwrap().client_seq, 2);
        assert_eq!(q.dequeue().unwrap().client_seq, 3);
    }

    #[test]
    fn full_queue_rejects() {
        let mut q = q(2);
        q.enqueue(Priority::Normal, b"a".to_vec()).unwrap();
        q.enqueue(Priority::Normal, b"b".to_vec()).unwrap();
        let err = q.enqueue(Priority::Normal, b"c".to_vec()).unwrap_err();
        assert!(matches!(err, QueueError::Full { .. }));
    }

    #[test]
    fn oversized_record_rejected() {
        let mut q = LocalQueue::new(QueueConfig {
            max_records: 10,
            max_bytes: 1024 * 1024,
            max_record_bytes: 4,
        });
        let err = q.enqueue(Priority::Normal, b"12345".to_vec()).unwrap_err();
        assert!(matches!(err, QueueError::TooLarge { size: 5, max: 4 }));
    }

    #[test]
    fn byte_cap_enforced() {
        let mut q = LocalQueue::new(QueueConfig {
            max_records: 100,
            max_bytes: 10,
            max_record_bytes: 8,
        });
        q.enqueue(Priority::Normal, b"12345".to_vec()).unwrap();
        q.enqueue(Priority::Normal, b"12345".to_vec()).unwrap();
        let err = q.enqueue(Priority::Normal, b"12345".to_vec()).unwrap_err();
        assert!(matches!(err, QueueError::BytesFull { .. }));
    }

    #[test]
    fn drain_batch_respects_both_caps() {
        let mut q = q(10);
        for i in 0..5 {
            q.enqueue(Priority::Normal, vec![i as u8; 4]).unwrap();
        }
        let batch = q.drain_batch(3, 1024);
        assert_eq!(batch.len(), 3);
        assert_eq!(q.len(), 2);
        let batch = q.drain_batch(10, 8);
        assert_eq!(batch.len(), 2);
        assert_eq!(q.len(), 0);
    }

    #[test]
    fn requeue_front_restores_order_and_bytes() {
        let mut q = q(10);
        q.enqueue(Priority::Normal, b"a".to_vec()).unwrap();
        q.enqueue(Priority::Normal, b"b".to_vec()).unwrap();
        let batch = q.drain_batch(2, 1024);
        assert_eq!(q.bytes(), 0);
        q.requeue_front(batch).unwrap();
        assert_eq!(q.len(), 2);
        assert_eq!(q.bytes(), 2);
        assert_eq!(q.dequeue().unwrap().client_seq, 1);
        assert_eq!(q.dequeue().unwrap().client_seq, 2);
    }

    #[test]
    fn poison_blocks_future_enqueue() {
        let mut q = q(10);
        q.poison();
        let err = q.enqueue(Priority::Normal, b"a".to_vec()).unwrap_err();
        assert!(matches!(err, QueueError::Poisoned));
    }

    #[test]
    fn clear_resets_bytes_and_records() {
        let mut q = q(10);
        q.enqueue(Priority::Normal, b"aaa".to_vec()).unwrap();
        assert_eq!(q.bytes(), 3);
        q.clear();
        assert_eq!(q.len(), 0);
        assert_eq!(q.bytes(), 0);
    }
}
