use agent_core::budget_guard::{BudgetGuard, BudgetLimits};
use agent_core::BudgetError;
use std::time::Duration;

fn strict() -> BudgetLimits {
    BudgetLimits {
        bytes_per_day: 200,
        events_per_hour: 3,
        day: Duration::from_secs(3600),
        hour: Duration::from_secs(3600),
    }
}

#[test]
fn i20_budget_backstop_rejects_after_limit() {
    let mut g = BudgetGuard::new(strict());
    g.try_consume(1, 100).unwrap();
    g.try_consume(1, 100).unwrap();
    let err = g.try_consume(1, 1).unwrap_err();
    assert!(matches!(err, BudgetError::BytesExhausted { used: 200, limit: 200 }));
}

#[test]
fn i20_event_budget_independent_of_bytes() {
    let mut g = BudgetGuard::new(strict());
    g.try_consume(1, 1).unwrap();
    g.try_consume(1, 1).unwrap();
    g.try_consume(1, 1).unwrap();
    let err = g.try_consume(1, 1).unwrap_err();
    assert!(matches!(err, BudgetError::EventsExhausted { used: 3, limit: 3 }));
}

#[test]
fn i20_no_partial_consumption_on_rejection() {
    let mut g = BudgetGuard::new(strict());
    g.try_consume(1, 150).unwrap();
    let err = g.try_consume(1, 100).unwrap_err();
    assert!(matches!(err, BudgetError::BytesExhausted { .. }));
    assert_eq!(g.bytes_used(), 150);
    assert_eq!(g.events_used(), 1);
}
