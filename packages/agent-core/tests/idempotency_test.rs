use agent_core::local_queue::{Priority, QueuedRecord};
use agent_core::transport_client::idempotency::IdempotencyKey;
use agent_core::transport_client::{BatchResponse, InMemoryTransport, TransportClient};
use agent_core::TransportError;
use std::time::Duration;

fn rec(seq: u64) -> QueuedRecord {
    QueuedRecord::new(seq, Priority::Normal, format!("rec-{seq}").into_bytes())
}

#[test]
fn i2_same_key_returns_cached_response_without_calling_transport() {
    let t = InMemoryTransport::new();
    t.push(Ok(BatchResponse {
        accepted_seqs: vec![1, 2],
        rejected_seqs: vec![],
        server_epoch: 10,
        retry_after: None,
    }));
    let client = TransportClient::new(t).with_backoff(Duration::from_millis(1), Duration::from_millis(2), 1);
    let key = IdempotencyKey::new("batch-A");
    let r1 = client.send(key.clone(), vec![rec(1), rec(2)]).unwrap();
    let r2 = client.send(key.clone(), vec![rec(1), rec(2)]).unwrap();
    assert_eq!(r1, r2);
    // second call must not hit the transport
    // (InMemoryTransport has no more queued responses; if it were called it would error)
    assert_eq!(client.cache_len(), 1);
}

#[test]
fn i2_different_keys_call_transport_independently() {
    let t = InMemoryTransport::new();
    for epoch in 1..=2 {
        t.push(Ok(BatchResponse {
            accepted_seqs: vec![1],
            rejected_seqs: vec![],
            server_epoch: epoch,
            retry_after: None,
        }));
    }
    let client = TransportClient::new(t).with_backoff(Duration::from_millis(1), Duration::from_millis(2), 1);
    let r1 = client
        .send(IdempotencyKey::new("A"), vec![rec(1)])
        .unwrap();
    let r2 = client
        .send(IdempotencyKey::new("B"), vec![rec(1)])
        .unwrap();
    assert_eq!(r1.server_epoch, 1);
    assert_eq!(r2.server_epoch, 2);
    assert_eq!(client.cache_len(), 2);
}

#[test]
fn i2_non_retryable_error_propagates_without_caching() {
    let t = InMemoryTransport::new();
    t.push(Err(TransportError::Rejected {
        status: 400,
        reason: "bad".into(),
    }));
    let client = TransportClient::new(t).with_backoff(Duration::from_millis(1), Duration::from_millis(2), 3);
    let err = client
        .send(IdempotencyKey::new("A"), vec![rec(1)])
        .unwrap_err();
    assert!(matches!(err, TransportError::Rejected { status: 400, .. }));
    assert_eq!(client.cache_len(), 0);
}

#[test]
fn i2_retryable_network_error_retries_then_succeeds() {
    let t = InMemoryTransport::new();
    t.push(Err(TransportError::Network("flap".into())));
    t.push(Err(TransportError::Network("flap".into())));
    t.push(Ok(BatchResponse {
        accepted_seqs: vec![1],
        rejected_seqs: vec![],
        server_epoch: 3,
        retry_after: None,
    }));
    let client = TransportClient::new(t).with_backoff(Duration::from_millis(1), Duration::from_millis(2), 5);
    let r = client
        .send(IdempotencyKey::new("A"), vec![rec(1)])
        .unwrap();
    assert_eq!(r.server_epoch, 3);
    assert_eq!(client.cache_len(), 1);
}

#[test]
fn i2_empty_batch_is_noop_and_not_cached() {
    let t = InMemoryTransport::new();
    let client = TransportClient::new(t).with_backoff(Duration::from_millis(1), Duration::from_millis(2), 1);
    let r = client.send(IdempotencyKey::new("A"), vec![]).unwrap();
    assert!(r.accepted_seqs.is_empty());
    assert_eq!(client.cache_len(), 0);
}
