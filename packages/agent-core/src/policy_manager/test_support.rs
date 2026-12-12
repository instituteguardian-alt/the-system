use ed25519_dalek::{SigningKey, VerifyingKey};
use time::OffsetDateTime;
use uuid::Uuid;

use crate::policy_manager::verify::{
    sign, BudgetsWire, PolicyEnvelope, PolicyWire, ShedWire, TrustRoot,
};

pub struct TestKeys {
    pub signing: SigningKey,
    pub trust: TrustRoot,
}

pub fn test_keys() -> TestKeys {
    let mut seed = [0u8; 32];
    for (i, b) in seed.iter_mut().enumerate() {
        *b = (i as u8).wrapping_mul(7).wrapping_add(13);
    }
    let signing = SigningKey::from_bytes(&seed);
    let verifying: VerifyingKey = signing.verifying_key();
    TestKeys {
        signing,
        trust: TrustRoot::from_public_keys(vec![verifying]),
    }
}

pub fn trust_root() -> TrustRoot {
    test_keys().trust
}

pub fn signing_key(_trust: &TrustRoot) -> SigningKey {
    test_keys().signing
}

pub fn setup() -> (crate::policy_manager::PolicyManager, TrustRoot) {
    let k = test_keys();
    (crate::policy_manager::PolicyManager::new(Uuid::nil()), k.trust)
}

pub fn signed_policy(trust: &TrustRoot, version: u64, issued_at: OffsetDateTime) -> PolicyEnvelope {
    let k = test_keys();
    let mut env = PolicyEnvelope {
        policy: PolicyWire {
            policy_id: Uuid::new_v4(),
            tenant_id: Uuid::nil(),
            version,
            issued_at,
            expires_at: None,
            budgets: BudgetsWire {
                bytes_per_day: 1_000_000,
                events_per_hour: 10_000,
            },
            shed: ShedWire { critical: 0, high: 80, normal: 60, low: 40 },
            allowed_channels: [
                ("session".into(), true),
                ("sensor".into(), true),
                ("input".into(), true),
                ("storage".into(), true),
                ("state".into(), true),
                ("firmware".into(), true),
            ]
            .into_iter()
            .collect(),
            actions_enabled: true,
        },
        signature_b64: String::new(),
    };
    sign(&mut env, &k.signing).unwrap();
    let _ = trust;
    env
}

pub fn resign(env: &mut PolicyEnvelope, _trust: &TrustRoot) {
    let k = test_keys();
    sign(env, &k.signing).unwrap();
}
