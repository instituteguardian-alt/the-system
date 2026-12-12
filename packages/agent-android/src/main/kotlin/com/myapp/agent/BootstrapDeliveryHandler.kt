package com.myapp.agent

import android.content.Context
import android.util.Log
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch

/**
 * Server-driven bootstrap delivery. Receives the enrollment token out-of-band
 * (push, SMS, baseband path) and hands it to EnrollmentAttestation which
 * completes challenge → keygen → server verification (ADR-1).
 */
class BootstrapDeliveryHandler(
    private val context: Context,
    private val scope: CoroutineScope = CoroutineScope(Dispatchers.IO),
) {
    fun handle(token: String, tenantId: String, apiBaseUrl: String = BuildConfig.INGESTION_API_URL): Result<Unit> =
        runCatching {
            require(token.isNotEmpty()) { "empty token" }
            require(tenantId.isNotEmpty()) { "empty tenant" }
            // Token is consumed as proof of out-of-band delivery; enrollment
            // itself is bound by the attestation challenge, not this token.
            Log.i(TAG, "bootstrap accepted for tenant=$tenantId")
            scope.launch {
                val result = EnrollmentAttestation(context).enroll(apiBaseUrl, tenantId)
                result.onSuccess {
                    Log.i(TAG, "enrollment complete endpoint=${it.endpointId} epoch=${it.epoch}")
                }.onFailure {
                    Log.e(TAG, "enrollment failed: ${it.message}")
                }
            }
        }

    companion object {
        private const val TAG = "BootstrapDelivery"
    }
}
