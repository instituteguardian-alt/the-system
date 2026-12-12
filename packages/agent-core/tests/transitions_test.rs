use agent_core::error::StateError;
use agent_core::state_machine::{check, Phase};

#[test]
fn i1_transition_table_is_closed() {
    let phases = [
        Phase::Provisioned,
        Phase::Enrolled,
        Phase::Active,
        Phase::LowPowerStandby,
        Phase::Suspended,
        Phase::Offboarded,
    ];
    for &from in &phases {
        for &to in &phases {
            if let Err(e) = check(from, to) {
                assert!(
                    matches!(e, StateError::InvalidTransition { .. }),
                    "unexpected error kind for {from:?}->{to:?}: {e:?}"
                );
            }
        }
    }
}

#[test]
fn i1_offboarded_is_the_only_terminal() {
    for p in [
        Phase::Provisioned,
        Phase::Enrolled,
        Phase::Active,
        Phase::LowPowerStandby,
        Phase::Suspended,
    ] {
        assert!(!p.is_terminal(), "{p:?} should not be terminal");
    }
    assert!(Phase::Offboarded.is_terminal());
}
