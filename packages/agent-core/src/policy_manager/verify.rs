use base64::Engine;
use ed25519_dalek::{Signature, Signer, SigningKey, Verifier, VerifyingKey};
use serde::{Deserialize, Serialize};
use time::OffsetDateTime;
use uuid::Uuid;

use crate::error::PolicyError;
use crate::policy_manager::{Budget, Policy, ShedThresholds};

#[derive(Debug, Clone)]
pub struct TrustRoot {
    pub keys: Vec<VerifyingKey>,
}

impl TrustRoot {
    pub fn from_public_keys(keys: Vec<VerifyingKey>) -> Self {
        Self { keys }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PolicyEnvelope {
    pub policy: PolicyWire,
    pub signature_b64: String,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct PolicyWire {
    pub policy_id: Uuid,
    pub tenant_id: Uuid,
    pub version: u64,
    pub issued_at: OffsetDateTime,
    pub expires_at: Option<OffsetDateTime>,
    pub budgets: BudgetsWire,
    pub shed: ShedWire,
    pub allowed_channels: std::collections::BTreeMap<String, bool>,
    pub actions_enabled: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct BudgetsWire {
    pub bytes_per_day: u64,
    pub events_per_hour: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ShedWire {
    pub critical: u8,
    pub high: u8,
    pub normal: u8,
    pub low: u8,
}

pub fn canonical_bytes(p: &PolicyWire) -> Result<Vec<u8>, PolicyError> {
    serde_json::to_vec(p).map_err(|e| PolicyError::Malformed {
        reason: format!("canonicalization: {e}"),
    })
}

pub fn verify_signature(env: &PolicyEnvelope, trust: &TrustRoot) -> Result<(), PolicyError> {
    if env.signature_b64.is_empty() {
        return Err(PolicyError::SignatureMissing);
    }
    let sig_bytes = base64::engine::general_purpose::STANDARD
        .decode(env.signature_b64.as_bytes())
        .map_err(|_| PolicyError::SignatureInvalid)?;
    let sig_arr: [u8; 64] = sig_bytes
        .try_into()
        .map_err(|_| PolicyError::SignatureInvalid)?;
    let signature = Signature::from_bytes(&sig_arr);

    let msg = canonical_bytes(&env.policy)?;

    for key in &trust.keys {
        if key.verify(&msg, &signature).is_ok() {
            return Ok(());
        }
    }
    Err(PolicyError::SignatureInvalid)
}

pub fn sign(env: &mut PolicyEnvelope, signing: &SigningKey) -> Result<(), PolicyError> {
    let msg = canonical_bytes(&env.policy)?;
    let sig = signing.sign(&msg);
    env.signature_b64 = base64::engine::general_purpose::STANDARD.encode(sig.to_bytes());
    Ok(())
}

impl From<PolicyWire> for Policy {
    fn from(w: PolicyWire) -> Self {
        Policy {
            policy_id: w.policy_id,
            tenant_id: w.tenant_id,
            version: w.version,
            issued_at: w.issued_at,
            expires_at: w.expires_at,
            budgets: Budget {
                bytes_per_day: w.budgets.bytes_per_day,
                events_per_hour: w.budgets.events_per_hour,
            },
            shed: ShedThresholds {
                critical: w.shed.critical,
                high: w.shed.high,
                normal: w.shed.normal,
                low: w.shed.low,
            },
            allowed_channels: w.allowed_channels,
            actions_enabled: w.actions_enabled,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::policy_manager::test_support::{signed_policy, test_keys, trust_root};
    use ed25519_dalek::SigningKey;

    #[test]
    fn sign_then_verify_round_trip() {
        let trust = trust_root();
        let signing = test_keys().signing;
        let mut env = signed_policy(&trust, 1, OffsetDateTime::now_utc());
        env.signature_b64.clear();
        let err = verify_signature(&env, &trust).unwrap_err();
        assert_eq!(err, PolicyError::SignatureMissing);
        sign(&mut env, &signing).unwrap();
        verify_signature(&env, &trust).unwrap();
    }

    #[test]
    fn tampered_body_fails_signature() {
        let trust = trust_root();
        let mut env = signed_policy(&trust, 1, OffsetDateTime::now_utc());
        env.policy.version = 999;
        let err = verify_signature(&env, &trust).unwrap_err();
        assert_eq!(err, PolicyError::SignatureInvalid);
    }

    #[test]
    fn wrong_key_fails_signature() {
        let trust = trust_root();
        let other = {
            let mut sk = [0u8; 32];
            rand_core::RngCore::fill_bytes(&mut rand_core::OsRng, &mut sk);
            SigningKey::from_bytes(&sk)
        };
        let mut env = signed_policy(&trust, 1, OffsetDateTime::now_utc());
        sign(&mut env, &other).unwrap();
        let err = verify_signature(&env, &trust).unwrap_err();
        assert_eq!(err, PolicyError::SignatureInvalid);
    }

    #[test]
    fn malformed_base64_rejected() {
        let trust = trust_root();
        let mut env = signed_policy(&trust, 1, OffsetDateTime::now_utc());
        env.signature_b64 = "!!!not-base64!!!".into();
        let err = verify_signature(&env, &trust).unwrap_err();
        assert_eq!(err, PolicyError::SignatureInvalid);
    }

    #[test]
    fn wrong_length_signature_rejected() {
        let trust = trust_root();
        let mut env = signed_policy(&trust, 1, OffsetDateTime::now_utc());
        env.signature_b64 = base64::engine::general_purpose::STANDARD.encode([0u8; 10]);
        let err = verify_signature(&env, &trust).unwrap_err();
        assert_eq!(err, PolicyError::SignatureInvalid);
    }
}
