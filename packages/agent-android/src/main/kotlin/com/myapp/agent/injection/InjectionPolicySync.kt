package com.myapp.agent.injection

import android.content.Context
import android.util.Log
import org.json.JSONObject
import java.net.HttpURLConnection
import java.net.URL

/**
 * Pulls desired injection tier from the control plane and applies local policy.
 * Production builds still hard-cap at OS_SURFACE inside InjectionPolicy.resolve.
 */
object InjectionPolicySync {
    fun pullAndApply(context: Context, baseUrl: String, bearer: String, endpointId: String) {
        try {
            val url = URL("$baseUrl/v1/endpoints/$endpointId/injection-policy")
            val conn = (url.openConnection() as HttpURLConnection).apply {
                requestMethod = "GET"
                setRequestProperty("Authorization", "Bearer $bearer")
                connectTimeout = 10_000
                readTimeout = 10_000
            }
            conn.inputStream.use { input ->
                val body = input.readBytes().toString(Charsets.UTF_8)
                val json = JSONObject(body)
                val mode = json.optString("mode", "OS_SURFACE")
                runCatching {
                    InjectionPolicy.setMode(context, InjectionMode.valueOf(mode))
                }
                val secret = json.optString("lab_bridge_key", "")
                if (secret.isNotBlank()) {
                    context.getSharedPreferences("injection", Context.MODE_PRIVATE)
                        .edit()
                        .putString("lab_bridge_secret", secret)
                        .apply()
                }
                // Restart backends for new mode
                InjectionCoordinator.stop(context)
                InjectionCoordinator.start(context)
                Log.i(TAG, "applied injection policy mode=$mode tier=${json.optString("tier")}")
            }
            conn.disconnect()
        } catch (e: Exception) {
            Log.w(TAG, "policy sync failed: ${e.message}")
        }
    }

    private const val TAG = "InjectionPolicySync"
}
