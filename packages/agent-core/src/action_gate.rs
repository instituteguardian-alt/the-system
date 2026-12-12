use std::collections::BTreeSet;

use time::OffsetDateTime;
use uuid::Uuid;

use crate::error::PolicyError;
use crate::policy_manager::PolicyManager;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ActionKind {
    MessageMutate,
    FileInject,
    TriggerSend,
}

impl ActionKind {
    pub fn as_str(self) -> &'static str {
        match self {
            ActionKind::MessageMutate => "action_message_mutate",
            ActionKind::FileInject => "action_file_inject",
            ActionKind::TriggerSend => "action_trigger_send",
        }
    }
}

#[derive(Debug, Clone)]
pub struct ActionRequest {
    pub action_id: Uuid,
    pub kind: ActionKind,
    pub actor_id: Uuid,
    pub policy_id: Uuid,
    pub requested_at: OffsetDateTime,
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum GateDecision {
    Authorized { action_id: Uuid, policy_id: Uuid },
    Denied { action_id: Uuid, reason: DenyReason },
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum DenyReason {
    NoPolicy,
    ActionsDisabled,
    PolicyMismatch { expected: Uuid, got: Uuid },
    DuplicateAction { action_id: Uuid },
    ActorNotAuthorized,
}

impl DenyReason {
    pub fn as_str(&self) -> &'static str {
        match self {
            DenyReason::NoPolicy => "no_policy",
            DenyReason::ActionsDisabled => "actions_disabled",
            DenyReason::PolicyMismatch { .. } => "policy_mismatch",
            DenyReason::DuplicateAction { .. } => "duplicate_action",
            DenyReason::ActorNotAuthorized => "actor_not_authorized",
        }
    }
}

#[derive(Debug)]
pub struct ActionGate {
    mgr: PolicyManager,
    allowed_actors: BTreeSet<Uuid>,
    seen_actions: BTreeSet<Uuid>,
}

impl ActionGate {
    pub fn new(mgr: PolicyManager) -> Self {
        Self {
            mgr,
            allowed_actors: BTreeSet::new(),
            seen_actions: BTreeSet::new(),
        }
    }

    pub fn allow_actor(&mut self, actor_id: Uuid) {
        self.allowed_actors.insert(actor_id);
    }

    pub fn revoke_actor(&mut self, actor_id: &Uuid) -> bool {
        self.allowed_actors.remove(actor_id)
    }

    pub fn current_policy_id(&self) -> Option<Uuid> {
        self.mgr.current().map(|p| p.policy_id)
    }

    pub fn policy_version(&self) -> u64 {
        self.mgr.current_version()
    }

    pub fn evaluate(&mut self, req: &ActionRequest) -> GateDecision {
        let Some(policy) = self.mgr.current() else {
            return GateDecision::Denied {
                action_id: req.action_id,
                reason: DenyReason::NoPolicy,
            };
        };

        if !policy.actions_enabled {
            return GateDecision::Denied {
                action_id: req.action_id,
                reason: DenyReason::ActionsDisabled,
            };
        }

        if req.policy_id != policy.policy_id {
            return GateDecision::Denied {
                action_id: req.action_id,
                reason: DenyReason::PolicyMismatch {
                    expected: policy.policy_id,
                    got: req.policy_id,
                },
            };
        }

        if !self.allowed_actors.contains(&req.actor_id) {
            return GateDecision::Denied {
                action_id: req.action_id,
                reason: DenyReason::ActorNotAuthorized,
            };
        }

        if self.seen_actions.contains(&req.action_id) {
            return GateDecision::Denied {
                action_id: req.action_id,
                reason: DenyReason::DuplicateAction {
                    action_id: req.action_id,
                },
            };
        }

        self.seen_actions.insert(req.action_id);
        GateDecision::Authorized {
            action_id: req.action_id,
            policy_id: policy.policy_id,
        }
    }

    pub fn apply_policy(
        &mut self,
        envelope: &crate::policy_manager::PolicyEnvelope,
        trust: &crate::policy_manager::TrustRoot,
        now: OffsetDateTime,
    ) -> Result<(), PolicyError> {
        self.mgr.apply(envelope, trust, now).map(|_| ())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::policy_manager::test_support::{signed_policy, test_keys};

    fn setup() -> ActionGate {
        let k = test_keys();
        let mut gate = ActionGate::new(PolicyManager::new(Uuid::nil()));
        let now = OffsetDateTime::now_utc();
        let env = signed_policy(&k.trust, 1, now);
        gate.apply_policy(&env, &k.trust, now).unwrap();
        gate
    }

    fn request(policy_id: Uuid, actor_id: Uuid) -> ActionRequest {
        ActionRequest {
            action_id: Uuid::new_v4(),
            kind: ActionKind::MessageMutate,
            actor_id,
            policy_id,
            requested_at: OffsetDateTime::now_utc(),
        }
    }

    #[test]
    fn no_policy_denies() {
        let mut gate = ActionGate::new(PolicyManager::new(Uuid::nil()));
        let req = request(Uuid::new_v4(), Uuid::new_v4());
        let d = gate.evaluate(&req);
        assert!(matches!(d, GateDecision::Denied { reason: DenyReason::NoPolicy, .. }));
    }

    #[test]
    fn authorized_actor_passes() {
        let mut gate = setup();
        let actor = Uuid::new_v4();
        gate.allow_actor(actor);
        let policy_id = gate.current_policy_id().unwrap();
        let req = request(policy_id, actor);
        assert!(matches!(gate.evaluate(&req), GateDecision::Authorized { .. }));
    }

    #[test]
    fn unauthorized_actor_denied() {
        let mut gate = setup();
        let policy_id = gate.current_policy_id().unwrap();
        let req = request(policy_id, Uuid::new_v4());
        let d = gate.evaluate(&req);
        assert!(matches!(d, GateDecision::Denied { reason: DenyReason::ActorNotAuthorized, .. }));
    }

    #[test]
    fn wrong_policy_denied() {
        let mut gate = setup();
        let actor = Uuid::new_v4();
        gate.allow_actor(actor);
        let req = request(Uuid::new_v4(), actor);
        let d = gate.evaluate(&req);
        assert!(matches!(d, GateDecision::Denied { reason: DenyReason::PolicyMismatch { .. }, .. }));
    }

    #[test]
    fn duplicate_action_denied() {
        let mut gate = setup();
        let actor = Uuid::new_v4();
        gate.allow_actor(actor);
        let policy_id = gate.current_policy_id().unwrap();
        let req = request(policy_id, actor);
        assert!(matches!(gate.evaluate(&req), GateDecision::Authorized { .. }));
        let d = gate.evaluate(&req);
        assert!(matches!(d, GateDecision::Denied { reason: DenyReason::DuplicateAction { .. }, .. }));
    }

    #[test]
    fn revoked_actor_denied() {
        let mut gate = setup();
        let actor = Uuid::new_v4();
        gate.allow_actor(actor);
        assert!(gate.revoke_actor(&actor));
        let policy_id = gate.current_policy_id().unwrap();
        let req = request(policy_id, actor);
        let d = gate.evaluate(&req);
        assert!(matches!(d, GateDecision::Denied { reason: DenyReason::ActorNotAuthorized, .. }));
    }
}
