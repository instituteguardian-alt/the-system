use std::collections::BTreeMap;
use time::OffsetDateTime;
use uuid::Uuid;

use crate::error::PolicyError;
use crate::local_queue::Priority;
use crate::policy_manager::verify::{verify_signature, PolicyEnvelope, TrustRoot};

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Budget {
    pub bytes_per_day: u64,
    pub events_per_hour: u64,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ShedThresholds {
    pub critical: u8,
    pub high: u8,
    pub normal: u8,
    pub low: u8,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Policy {
    pub policy_id: Uuid,
    pub tenant_id: Uuid,
    pub version: u64,
    pub issued_at: OffsetDateTime,
    pub expires_at: Option<OffsetDateTime>,
    pub budgets: Budget,
    pub shed: ShedThresholds,
    pub allowed_channels: BTreeMap<String, bool>,
    pub actions_enabled: bool,
}

#[derive(Debug)]
pub struct PolicyManager {
    tenant_id: Uuid,
    current: Option<Policy>,
}


impl PolicyManager {
    pub fn new(tenant_id: Uuid) -> Self {
        Self {
            tenant_id,
            current: None,
        }
    }

    pub fn current(&self) -> Option<&Policy> {
        self.current.as_ref()
    }

    pub fn current_version(&self) -> u64 {
        self.current.as_ref().map_or(0, |p| p.version)
    }

    pub fn apply(
        &mut self,
        envelope: &PolicyEnvelope,
        trust: &TrustRoot,
        now: OffsetDateTime,
    ) -> Result<&Policy, PolicyError> {
        verify_signature(envelope, trust)?;

        let p = &envelope.policy;

        if p.tenant_id != self.tenant_id {
            return Err(PolicyError::TenantMismatch {
                expected: self.tenant_id.to_string(),
                got: p.tenant_id.to_string(),
            });
        }

        if p.version < self.current_version() {
            return Err(PolicyError::VersionStale {
                have: self.current_version(),
                got: p.version,
            });
        }

        if p.issued_at > now {
            return Err(PolicyError::NotYetValid {
                issued_at: p.issued_at.to_string(),
            });
        }

        if let Some(exp) = p.expires_at {
            if exp <= now {
                return Err(PolicyError::Expired {
                    expires_at: exp.to_string(),
                });
            }
        }

        validate_thresholds(&ShedThresholds {
            critical: p.shed.critical,
            high: p.shed.high,
            normal: p.shed.normal,
            low: p.shed.low,
        })?;
        validate_channels(&p.allowed_channels)?;

        self.current = Some(Policy {
            policy_id: p.policy_id,
            tenant_id: p.tenant_id,
            version: p.version,
            issued_at: p.issued_at,
            expires_at: p.expires_at,
            budgets: Budget {
                bytes_per_day: p.budgets.bytes_per_day,
                events_per_hour: p.budgets.events_per_hour,
            },
            shed: ShedThresholds {
                critical: p.shed.critical,
                high: p.shed.high,
                normal: p.shed.normal,
                low: p.shed.low,
            },
            allowed_channels: p.allowed_channels.clone(),
            actions_enabled: p.actions_enabled,
        });
        Ok(self.current.as_ref().expect("just set"))
    }

    pub fn allows_channel(&self, channel: &str) -> bool {
        self.current
            .as_ref()
            .map_or(false, |p| p.allowed_channels.get(channel).copied().unwrap_or(false))
    }

    pub fn actions_enabled(&self) -> bool {
        self.current.as_ref().map_or(false, |p| p.actions_enabled)
    }

    pub fn shed_percent(&self, priority: Priority) -> u8 {
        match &self.current {
            None => 0,
            Some(p) => match priority {
                Priority::Critical => p.shed.critical,
                Priority::High => p.shed.high,
                Priority::Normal => p.shed.normal,
                Priority::Low => p.shed.low,
            },
        }
    }
}

fn validate_thresholds(s: &ShedThresholds) -> Result<(), PolicyError> {
    let vals = [s.critical, s.high, s.normal, s.low];
    for v in vals {
        if v > 100 {
            return Err(PolicyError::Malformed {
                reason: format!("shed threshold {v} exceeds 100"),
            });
        }
    }
    if !(s.critical <= s.high && s.high >= s.normal && s.normal >= s.low) {
        return Err(PolicyError::Malformed {
            reason: "shed thresholds must be non-decreasing critical<=high<=normal<=low".into(),
        });
    }
    Ok(())
}

fn validate_channels(ch: &BTreeMap<String, bool>) -> Result<(), PolicyError> {
    const KNOWN: [&str; 6] = ["session", "sensor", "input", "storage", "state", "firmware"];
    for k in ch.keys() {
        if !KNOWN.contains(&k.as_str()) {
            return Err(PolicyError::Malformed {
                reason: format!("unknown channel {k}"),
            });
        }
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::policy_manager::test_support::{resign, setup, signed_policy};

    #[test]
    fn apply_first_policy() {
        let (mut mgr, trust) = setup();
        let now = OffsetDateTime::now_utc();
        let env = signed_policy(&trust, 1, now);
        mgr.apply(&env, &trust, now).unwrap();
        assert_eq!(mgr.current_version(), 1);
        assert!(mgr.allows_channel("session"));
        assert!(mgr.actions_enabled());
    }

    #[test]
    fn reject_version_regression() {
        let (mut mgr, trust) = setup();
        let now = OffsetDateTime::now_utc();
        let env2 = signed_policy(&trust, 2, now);
        mgr.apply(&env2, &trust, now).unwrap();
        let env1 = signed_policy(&trust, 1, now);
        let err = mgr.apply(&env1, &trust, now).unwrap_err();
        assert!(matches!(err, PolicyError::VersionStale { have: 2, got: 1 }));
    }

    #[test]
    fn equal_version_is_accepted() {
        let (mut mgr, trust) = setup();
        let now = OffsetDateTime::now_utc();
        let env = signed_policy(&trust, 1, now);
        mgr.apply(&env, &trust, now).unwrap();
        mgr.apply(&env, &trust, now).unwrap();
        assert_eq!(mgr.current_version(), 1);
    }

    #[test]
    fn reject_tenant_mismatch() {
        let (mut mgr, trust) = setup();
        let now = OffsetDateTime::now_utc();
        let mut env = signed_policy(&trust, 1, now);
        env.policy.tenant_id = Uuid::new_v4();
        resign(&mut env, &trust);
        let err = mgr.apply(&env, &trust, now).unwrap_err();
        assert!(matches!(err, PolicyError::TenantMismatch { .. }));
    }

    #[test]
    fn reject_not_yet_valid() {
        let (mut mgr, trust) = setup();
        let now = OffsetDateTime::now_utc();
        let future = now + time::Duration::hours(1);
        let env = signed_policy(&trust, 1, future);
        let err = mgr.apply(&env, &trust, now).unwrap_err();
        assert!(matches!(err, PolicyError::NotYetValid { .. }));
    }

    #[test]
    fn reject_expired() {
        let (mut mgr, trust) = setup();
        let now = OffsetDateTime::now_utc();
        let mut env = signed_policy(&trust, 1, now);
        env.policy.expires_at = Some(now - time::Duration::seconds(1));
        resign(&mut env, &trust);
        let err = mgr.apply(&env, &trust, now).unwrap_err();
        assert!(matches!(err, PolicyError::Expired { .. }));
    }

    #[test]
    fn reject_bad_threshold_order() {
        let (mut mgr, trust) = setup();
        let now = OffsetDateTime::now_utc();
        let mut env = signed_policy(&trust, 1, now);
        env.policy.shed = crate::policy_manager::verify::ShedWire {
            critical: 80,
            high: 60,
            normal: 60,
            low: 40,
        };
        resign(&mut env, &trust);
        let err = mgr.apply(&env, &trust, now).unwrap_err();
        assert!(matches!(err, PolicyError::Malformed { .. }));
    }

    #[test]
    fn reject_unknown_channel() {
        let (mut mgr, trust) = setup();
        let now = OffsetDateTime::now_utc();
        let mut env = signed_policy(&trust, 1, now);
        env.policy.allowed_channels.insert("bogus".into(), true);
        resign(&mut env, &trust);
        let err = mgr.apply(&env, &trust, now).unwrap_err();
        assert!(matches!(err, PolicyError::Malformed { .. }));
    }

    #[test]
    fn shed_priority_lookup() {
        let (mut mgr, trust) = setup();
        let now = OffsetDateTime::now_utc();
        let env = signed_policy(&trust, 1, now);
        mgr.apply(&env, &trust, now).unwrap();
        assert_eq!(mgr.shed_percent(Priority::Critical), 0);
        assert_eq!(mgr.shed_percent(Priority::High), 80);
        assert_eq!(mgr.shed_percent(Priority::Normal), 60);
        assert_eq!(mgr.shed_percent(Priority::Low), 40);
    }
}
