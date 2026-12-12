use agent_core::action_gate::{ActionGate, ActionKind, ActionRequest, DenyReason, GateDecision};
use agent_core::policy_manager::test_support::{resign, signed_policy, test_keys};
use agent_core::policy_manager::PolicyManager;
use time::OffsetDateTime;
use uuid::Uuid;

fn gate_with_policy(actions_enabled: bool) -> (ActionGate, Uuid) {
    let k = test_keys();
    let mut env = signed_policy(&k.trust, 1, OffsetDateTime::now_utc());
    env.policy.actions_enabled = actions_enabled;
    resign(&mut env, &k.trust);
    let pid = env.policy.policy_id;
    let mut gate = ActionGate::new(PolicyManager::new(Uuid::nil()));
    gate.apply_policy(&env, &k.trust, OffsetDateTime::now_utc()).unwrap();
    (gate, pid)
}

fn req(policy_id: Uuid, actor: Uuid) -> ActionRequest {
    ActionRequest {
        action_id: Uuid::new_v4(),
        kind: ActionKind::TriggerSend,
        actor_id: actor,
        policy_id,
        requested_at: OffsetDateTime::now_utc(),
    }
}

#[test]
fn i14_action_gate_blocks_when_actions_disabled() {
    let (mut gate, pid) = gate_with_policy(false);
    let actor = Uuid::new_v4();
    gate.allow_actor(actor);
    let d = gate.evaluate(&req(pid, actor));
    assert!(matches!(
        d,
        GateDecision::Denied { reason: DenyReason::ActionsDisabled, .. }
    ));
}

#[test]
fn i14_action_gate_authorizes_then_rejects_duplicate() {
    let (mut gate, pid) = gate_with_policy(true);
    let actor = Uuid::new_v4();
    gate.allow_actor(actor);
    let r = req(pid, actor);
    assert!(matches!(gate.evaluate(&r), GateDecision::Authorized { .. }));
    let d = gate.evaluate(&r);
    assert!(matches!(
        d,
        GateDecision::Denied { reason: DenyReason::DuplicateAction { .. }, .. }
    ));
}

#[test]
fn i14_action_gate_rejects_wrong_policy_id() {
    let (mut gate, _pid) = gate_with_policy(true);
    let actor = Uuid::new_v4();
    gate.allow_actor(actor);
    let d = gate.evaluate(&req(Uuid::new_v4(), actor));
    assert!(matches!(
        d,
        GateDecision::Denied { reason: DenyReason::PolicyMismatch { .. }, .. }
    ));
}

#[test]
fn i14_action_gate_rejects_no_policy() {
    let mut gate = ActionGate::new(PolicyManager::new(Uuid::nil()));
    let actor = Uuid::new_v4();
    gate.allow_actor(actor);
    let d = gate.evaluate(&req(Uuid::new_v4(), actor));
    assert!(matches!(
        d,
        GateDecision::Denied { reason: DenyReason::NoPolicy, .. }
    ));
}

#[test]
fn i14_action_gate_rejects_unauthorized_actor() {
    let (mut gate, pid) = gate_with_policy(true);
    let d = gate.evaluate(&req(pid, Uuid::new_v4()));
    assert!(matches!(
        d,
        GateDecision::Denied { reason: DenyReason::ActorNotAuthorized, .. }
    ));
}
