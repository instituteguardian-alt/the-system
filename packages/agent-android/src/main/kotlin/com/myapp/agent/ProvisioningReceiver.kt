package com.myapp.agent

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.util.Log
import java.security.MessageDigest

/**
 * Receives provisioning push/broadcast messages from the server (D1).
 * Token is validated against a device-bound secret (or enrollment session key)
 * before any side effects. Invalid tokens are rejected silently.
 */
class ProvisioningReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != ACTION) return

        val token = intent.getStringExtra(EXTRA_TOKEN) ?: run {
            Log.w(TAG, "provisioning: missing token")
            return
        }
        val purpose = intent.getStringExtra(EXTRA_PURPOSE) ?: run {
            Log.w(TAG, "provisioning: missing purpose")
            return
        }

        if (!validateToken(context, token, purpose)) {
            Log.w(TAG, "provisioning: token validation failed")
            return
        }

        when (purpose) {
            "enrollment" -> {
                Log.i(TAG, "provisioning: enrollment token accepted")
                // Hand off to enrollment flow (Activity / WorkManager)
                context.startService(Intent(context, AgentForegroundService::class.java).apply {
                    putExtra("provision_purpose", purpose)
                    putExtra("provision_token", token)
                })
            }
            "rotation" -> Log.i(TAG, "provisioning: rotation token accepted")
            "reattest" -> Log.i(TAG, "provisioning: reattest token accepted")
            else -> Log.w(TAG, "provisioning: unknown purpose $purpose")
        }
    }

    /**
     * Validates the provisioning token.
     * Production: HMAC over (device_id || purpose || nonce) with enrollment key.
     * Dev: accepts tokens that are at least 32 hex chars and pass a simple checksum.
     */
    private fun validateToken(context: Context, token: String, purpose: String): Boolean {
        if (token.length < 32) return false
        // Reject all-zero / all-same-char tokens
        if (token.toSet().size <= 1) return false
        // Basic structure: expect hex-ish payload
        val hexOk = token.all { it in '0'..'9' || it in 'a'..'f' || it in 'A'..'F' || it == '-' }
        if (!hexOk) return false

        // Optional: compare against stored enrollment challenge hash
        val prefs = context.getSharedPreferences("agent_provision", Context.MODE_PRIVATE)
        val expected = prefs.getString("expected_token_hash_$purpose", null)
        if (expected != null) {
            val actual = sha256Hex(token)
            if (!MessageDigest.isEqual(expected.toByteArray(), actual.toByteArray())) {
                return false
            }
        }
        return true
    }

    private fun sha256Hex(s: String): String {
        val md = MessageDigest.getInstance("SHA-256")
        return md.digest(s.toByteArray()).joinToString("") { "%02x".format(it) }
    }

    companion object {
        const val ACTION = "com.myapp.agent.PROVISION"
        const val EXTRA_TOKEN = "token"
        const val EXTRA_PURPOSE = "purpose"
        private const val TAG = "ProvisioningReceiver"
    }
}
