use agent_core::policy_manager::test_support::{resign, signed_policy, test_keys, trust_root};
use agent_core::policy_manager::verify::{sign, verify_signature};
use agent_core::policy_manager::PolicyManager;
use agent_core::PolicyError;
use time::OffsetDateTime;
use uuid::Uuid;

#[test]
fn i14_signed_policy_applies_and_tamper_fails() {
    let trust = trust_root();
    let now = OffsetDateTime::now_utc();
    let mut mgr = PolicyManager::new(Uuid::nil());

    let env = signed_policy(&trust, 1, now);
    verify_signature(&env, &trust).unwrap();
    mgr.apply(&env, &trust, now).unwrap();
    assert_eq!(mgr.current_version(), 1);

    let mut tampered = signed_policy(&trust, 2, now);
    tampered.policy.version = 99;
    let err = verify_signature(&tampered, &trust).unwrap_err();
    assert_eq!(err, PolicyError::SignatureInvalid);
}

#[test]
fn i14_multi_key_trust_root_accepts_any_valid_signer() {
    let trust = trust_root();
    let now = OffsetDateTime::now_utc();
    let k = test_keys();

    let mut env = signed_policy(&trust, 1, now);
    sign(&mut env, &k.signing).unwrap();
    verify_signature(&env, &trust).unwrap();
    resign(&mut env, &trust);
    verify_signature(&env, &trust).unwrap();
}
