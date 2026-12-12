use crate::error::StateError;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash)]
pub enum Phase {
    Provisioned,
    Enrolled,
    Active,
    LowPowerStandby,
    Suspended,
    Offboarded,
}

impl Phase {
    pub fn as_str(self) -> &'static str {
        match self {
            Phase::Provisioned => "provisioned",
            Phase::Enrolled => "enrolled",
            Phase::Active => "active",
            Phase::LowPowerStandby => "low_power_standby",
            Phase::Suspended => "suspended",
            Phase::Offboarded => "offboarded",
        }
    }

    pub fn parse(s: &str) -> Option<Self> {
        Some(match s {
            "provisioned" => Phase::Provisioned,
            "enrolled" => Phase::Enrolled,
            "active" => Phase::Active,
            "low_power_standby" => Phase::LowPowerStandby,
            "suspended" => Phase::Suspended,
            "offboarded" => Phase::Offboarded,
            _ => return None,
        })
    }

    pub fn is_terminal(self) -> bool {
        matches!(self, Phase::Offboarded)
    }
}

pub fn check(from: Phase, to: Phase) -> Result<(), StateError> {
    use Phase::*;
    let ok = match (from, to) {
        (Provisioned, Enrolled) => true,
        (Enrolled, Active) => true,
        (Active, LowPowerStandby) => true,
        (LowPowerStandby, Active) => true,
        (Active, Suspended) => true,
        (LowPowerStandby, Suspended) => true,
        (Suspended, Active) => true,
        (Suspended, LowPowerStandby) => true,
        (a, b) if a == b => true,
        (a, Offboarded) if !a.is_terminal() => true,
        _ => false,
    };

    if ok {
        return Ok(());
    }
    Err(StateError::InvalidTransition {
        from: from.as_str(),
        to: to.as_str(),
        reason: if from.is_terminal() {
            "terminal state"
        } else {
            "not in transition table"
        },
    })
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn provisioning_path_is_linear() {
        assert!(check(Phase::Provisioned, Phase::Enrolled).is_ok());
        assert!(check(Phase::Enrolled, Phase::Active).is_ok());
        assert!(check(Phase::Provisioned, Phase::Active).is_err());
    }

    #[test]
    fn standby_round_trips() {
        assert!(check(Phase::Active, Phase::LowPowerStandby).is_ok());
        assert!(check(Phase::LowPowerStandby, Phase::Active).is_ok());
    }

    #[test]
    fn suspended_can_resume_either_way() {
        assert!(check(Phase::Suspended, Phase::Active).is_ok());
        assert!(check(Phase::Suspended, Phase::LowPowerStandby).is_ok());
    }

    #[test]
    fn offboard_is_reachable_and_terminal() {
        for p in [
            Phase::Provisioned,
            Phase::Enrolled,
            Phase::Active,
            Phase::LowPowerStandby,
            Phase::Suspended,
        ] {
            assert!(check(p, Phase::Offboarded).is_ok(), "from {p:?}");
        }
        assert!(Phase::Offboarded.is_terminal());
        assert!(check(Phase::Offboarded, Phase::Active).is_err());
        assert!(check(Phase::Offboarded, Phase::Offboarded).is_ok());
    }

    #[test]
    fn self_transition_is_idempotent() {
        for p in [
            Phase::Provisioned,
            Phase::Enrolled,
            Phase::Active,
            Phase::LowPowerStandby,
            Phase::Suspended,
            Phase::Offboarded,
        ] {
            assert!(check(p, p).is_ok());
        }
    }

    #[test]
    fn parse_round_trips() {
        for p in [
            Phase::Provisioned,
            Phase::Enrolled,
            Phase::Active,
            Phase::LowPowerStandby,
            Phase::Suspended,
            Phase::Offboarded,
        ] {
            assert_eq!(Phase::parse(p.as_str()), Some(p));
        }
        assert_eq!(Phase::parse("bogus"), None);
    }
}
