use crate::error::StateError;
use crate::state_machine::transitions::{check, Phase};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct EndpointState {
    pub endpoint_id: String,
    pub epoch: u64,
    pub phase: Phase,
    pub policy_version: u64,
    pub last_client_seq: u64,
}

impl EndpointState {
    pub fn new(endpoint_id: impl Into<String>) -> Self {
        Self {
            endpoint_id: endpoint_id.into(),
            epoch: 0,
            phase: Phase::Provisioned,
            policy_version: 0,
            last_client_seq: 0,
        }
    }

    pub fn apply_server(&mut self, next: &ServerAssertion) -> Result<EndpointState, StateError> {
        if next.endpoint_id != self.endpoint_id {
            return Err(StateError::EndpointMismatch {
                expected: self.endpoint_id.clone(),
                got: next.endpoint_id.clone(),
            });
        }

        if next.epoch < self.epoch {
            return Err(StateError::EpochStale {
                have: self.epoch,
                got: next.epoch,
            });
        }

        if next.policy_version < self.policy_version {
            return Err(StateError::PolicyVersionStale {
                have: self.policy_version,
                got: next.policy_version,
            });
        }

        if next.phase != self.phase {
            check(self.phase, next.phase)?;
        }

        let prev = self.clone();
        self.epoch = next.epoch;
        self.policy_version = next.policy_version;
        self.phase = next.phase;
        Ok(prev)
    }

    pub fn observe_client_seq(&mut self, seq: u64) -> Result<u64, StateError> {
        if seq <= self.last_client_seq && seq != 0 {
            return Err(StateError::ClientSeqStale {
                have: self.last_client_seq,
                got: seq,
            });
        }
        let prev = self.last_client_seq;
        if seq != 0 {
            self.last_client_seq = seq;
        }
        Ok(prev)
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ServerAssertion {
    pub endpoint_id: String,
    pub epoch: u64,
    pub phase: Phase,
    pub policy_version: u64,
}

#[cfg(test)]
mod tests {
    use super::*;

    fn assertion(epoch: u64, phase: Phase, pv: u64) -> ServerAssertion {
        ServerAssertion {
            endpoint_id: "e1".into(),
            epoch,
            phase,
            policy_version: pv,
        }
    }

    #[test]
    fn epoch_advances_monotonically() {
        let mut s = EndpointState::new("e1");
        s.apply_server(&assertion(1, Phase::Enrolled, 1)).unwrap();
        s.apply_server(&assertion(2, Phase::Active, 1)).unwrap();
        assert_eq!(s.epoch, 2);
        assert_eq!(s.phase, Phase::Active);
    }

    #[test]
    fn stale_epoch_rejected() {
        let mut s = EndpointState::new("e1");
        s.apply_server(&assertion(5, Phase::Enrolled, 1)).unwrap();
        let err = s.apply_server(&assertion(3, Phase::Active, 1)).unwrap_err();
        assert_eq!(err, StateError::EpochStale { have: 5, got: 3 });
        assert_eq!(s.epoch, 5);
        assert_eq!(s.phase, Phase::Enrolled);
    }

    #[test]
    fn endpoint_mismatch_rejected() {
        let mut s = EndpointState::new("e1");
        let mut a = assertion(1, Phase::Enrolled, 1);
        a.endpoint_id = "e2".into();
        let err = s.apply_server(&a).unwrap_err();
        assert!(matches!(err, StateError::EndpointMismatch { .. }));
    }

    #[test]
    fn illegal_phase_transition_rejected() {
        let mut s = EndpointState::new("e1");
        s.apply_server(&assertion(1, Phase::Enrolled, 1)).unwrap();
        let err = s
            .apply_server(&assertion(2, Phase::LowPowerStandby, 1))
            .unwrap_err();
        assert!(matches!(err, StateError::InvalidTransition { .. }));
        assert_eq!(s.phase, Phase::Enrolled);
        assert_eq!(s.epoch, 1);
    }

    #[test]
    fn client_seq_monotonic() {
        let mut s = EndpointState::new("e1");
        assert_eq!(s.observe_client_seq(5).unwrap(), 0);
        assert_eq!(s.observe_client_seq(6).unwrap(), 5);
        let err = s.observe_client_seq(4).unwrap_err();
        assert_eq!(err, StateError::ClientSeqStale { have: 6, got: 4 });
    }

    #[test]
    fn client_seq_zero_is_noop() {
        let mut s = EndpointState::new("e1");
        assert_eq!(s.observe_client_seq(0).unwrap(), 0);
        assert_eq!(s.last_client_seq, 0);
    }

    #[test]
    fn policy_version_regression_rejected() {
        let mut s = EndpointState::new("e1");
        s.apply_server(&assertion(1, Phase::Enrolled, 3)).unwrap();
        let err = s.apply_server(&assertion(2, Phase::Enrolled, 2)).unwrap_err();
        assert!(matches!(err, StateError::PolicyVersionStale { have: 3, got: 2 }));
    }

    #[test]
    fn equal_epoch_and_phase_is_idempotent() {
        let mut s = EndpointState::new("e1");
        s.apply_server(&assertion(1, Phase::Enrolled, 1)).unwrap();
        s.apply_server(&assertion(1, Phase::Enrolled, 1)).unwrap();
        assert_eq!(s.epoch, 1);
        assert_eq!(s.phase, Phase::Enrolled);
    }
}
