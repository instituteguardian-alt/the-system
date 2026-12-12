package com.myapp.agent.firmware

import android.util.Log
import org.json.JSONObject
import java.net.HttpURLConnection
import java.net.URL
import java.util.concurrent.Executors

/**
 * Bridges firmware re-attestation to the server. After any firmware mutation,
 * call [reattest]; the native layer collects an attestation via
 * [nativeCollectAttestation] and this class posts it.
 *
 * A failed re-attestation quarantines the endpoint server-side (status becomes
 * `suspended` until manual review), so exceptions must propagate rather than be
 * silently swallowed.
 */
class ReattestBridge(
    private val serverBaseUrl: String,
    private val endpointId: String,
    private val bearerToken: String,
) {
    private val executor = Executors.newSingleThreadExecutor()

    external fun nativeCollectAttestation(): String

    companion object {
        private const val TAG = "ReattestBridge"
        init {
            System.loadLibrary("agent_delivery")
        }
    }

    fun reattachAsync(onResult: (Result<Unit>) -> Unit) {
        executor.execute {
            val result = runCatching { reattachBlocking() }
            onResult(result)
        }
    }

    fun reattachBlocking() {
        val json = nativeCollectAttestation()
        val obj = JSONObject(json)
        obj.put("endpoint_id", endpointId)

        val url = URL("$serverBaseUrl/v1/endpoints/$endpointId/reattest")
        val conn = (url.openConnection() as HttpURLConnection).apply {
            requestMethod = "POST"
            setRequestProperty("Content-Type", "application/json")
            setRequestProperty("Authorization", "Bearer $bearerToken")
            doOutput = true
            connectTimeout = 15_000
            readTimeout = 15_000
        }
        try {
            conn.outputStream.use { it.write(obj.toString().toByteArray()) }
            val code = conn.responseCode
            if (code !in 200..299) {
                val body = conn.errorStream?.bufferedReader()?.use { it.readText() } ?: ""
                throw IllegalStateException("reattest failed: HTTP $code $body")
            }
            Log.i(TAG, "reattest ok for $endpointId")
        } finally {
            conn.disconnect()
        }
    }

    fun shutdown() {
        executor.shutdown()
    }
}
