pub mod reconcile;
pub mod transitions;

pub use reconcile::{EndpointState, ServerAssertion};
pub use transitions::{check, Phase};

#[cfg(test)]
mod integration {
    use super::*;

    #[test]
    fn full_lifecycle() {
        let mut s = EndpointState::new("e1");
        s.apply_server(&ServerAssertion {
            endpoint_id: "e1".into(),
            epoch: 1,
            phase: Phase::Enrolled,
            policy_version: 1,
        })
        .unwrap();
        s.apply_server(&ServerAssertion {
            endpoint_id: "e1".into(),
            epoch: 2,
            phase: Phase::Active,
            policy_version: 1,
        })
        .unwrap();
        s.apply_server(&ServerAssertion {
            endpoint_id: "e1".into(),
            epoch: 3,
            phase: Phase::LowPowerStandby,
            policy_version: 2,
        })
        .unwrap();
        s.apply_server(&ServerAssertion {
            endpoint_id: "e1".into(),
            epoch: 4,
            phase: Phase::Active,
            policy_version: 2,
        })
        .unwrap();
        s.apply_server(&ServerAssertion {
            endpoint_id: "e1".into(),
            epoch: 5,
            phase: Phase::Offboarded,
            policy_version: 2,
        })
        .unwrap();
        assert!(s.phase.is_terminal());
    }
}
