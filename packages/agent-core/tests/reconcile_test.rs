use agent_core::error::StateError;
use agent_core::state_machine::{EndpointState, Phase, ServerAssertion};

fn a(epoch: u64, phase: Phase, pv: u64) -> ServerAssertion {
    ServerAssertion {
        endpoint_id: "e1".into(),
        epoch,
        phase,
        policy_version: pv,
    }
}

#[test]
fn i1_epoch_never_regresses_across_random_interleaving() {
    let mut s = EndpointState::new("e1");
    let mut order: Vec<u64> = (1..=100).collect();
    let mut seed = 0xDEAD_BEEF_u64;
    for i in (1..order.len()).rev() {
        seed = seed.wrapping_mul(6364136223846793005).wrapping_add(1442695040888963407);
        let j = (seed as usize) % (i + 1);
        order.swap(i, j);
    }

    let mut accepted = 0u32;
    let mut rejected_stale = 0u32;
    for e in order {
        // Start in Provisioned; use Enrolled as target (valid transition: Provisioned -> Enrolled).
        // Self-transition Enrolled -> Enrolled is idempotent, so epoch monotonicity is the only
        // assertion that matters.
        match s.apply_server(&a(e, Phase::Enrolled, 1)) {
            Ok(_) => accepted += 1,
            Err(StateError::EpochStale { .. }) => rejected_stale += 1,
            Err(other) => panic!("unexpected error: {other:?}"),
        }
        assert!(s.epoch <= 100);
    }
    assert_eq!(s.epoch, 100);
    assert!(accepted >= 1);
    assert_eq!(accepted + rejected_stale, 100);
}

#[test]
fn i1_terminal_phase_blocks_further_mutation() {
    let mut s = EndpointState::new("e1");
    s.apply_server(&a(1, Phase::Enrolled, 1)).unwrap();
    s.apply_server(&a(2, Phase::Offboarded, 1)).unwrap();
    let err = s.apply_server(&a(3, Phase::Active, 1)).unwrap_err();
    assert!(matches!(err, StateError::InvalidTransition { .. }));
    assert_eq!(s.epoch, 2);
}
