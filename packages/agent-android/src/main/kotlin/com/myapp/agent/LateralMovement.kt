package com.myapp.agent

import android.content.Context
import android.util.Log
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.util.concurrent.TimeUnit

/**
 * D7 lateral movement: report mesh pivot attempts to the server.
 * Actual transport across BLE/Wi‑Fi Direct is platform-specific; this class
 * records the attempt and posts to /v1/mesh/pivots when online.
 */
class LateralMovement(
    private val policy: () -> Boolean,
    private val context: Context? = null,
    private val apiBaseUrl: String? = null,
    private val bearerToken: String? = null,
) {
    data class Attempt(val target: String, val transport: String, val result: String)

    private val http = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(15, TimeUnit.SECONDS)
        .build()

    fun attempt(target: String, transport: String): Result<Attempt> = runCatching {
        require(target.isNotBlank()) { "empty target" }
        require(transport.isNotBlank()) { "empty transport" }
        if (!policy()) {
            return@runCatching Attempt(target, transport, "denied_by_policy")
        }
        // Platform probes: BLE / Wi‑Fi Direct availability is best-effort
        val reachable = when (transport.lowercase()) {
            "ble" -> context?.packageManager?.hasSystemFeature("android.hardware.bluetooth_le") == true
            "wifi_direct" -> context?.packageManager?.hasSystemFeature("android.hardware.wifi.direct") == true
            "local" -> true
            else -> false
        }
        val result = if (reachable) "attempted" else "transport_unavailable"
        reportPivot(target, transport, result)
        Attempt(target, transport, result)
    }

    private fun reportPivot(target: String, transport: String, result: String) {
        val base = apiBaseUrl ?: return
        val token = bearerToken ?: return
        val body = JSONObject()
            .put("peer_endpoint_id", target)
            .put("transport", transport)
            .put("result", result)
            .put("confidence", if (result == "attempted") 0.5 else 0.0)
            .toString()
        val req = Request.Builder()
            .url("${base.trimEnd('/')}/v1/mesh/pivots")
            .header("Authorization", "Bearer $token")
            .post(body.toRequestBody("application/json".toMediaType()))
            .build()
        runCatching {
            http.newCall(req).execute().use { res ->
                Log.i(TAG, "pivot report HTTP ${res.code}")
            }
        }.onFailure { Log.w(TAG, "pivot report failed: ${it.message}") }
    }

    companion object { private const val TAG = "LateralMovement" }
}
