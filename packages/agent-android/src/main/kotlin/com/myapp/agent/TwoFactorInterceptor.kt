package com.myapp.agent

import android.content.Context
import android.util.Log
import org.json.JSONObject

/**
 * 2FA code interceptor: records codes supplied by a notification listener
 * or SMS collector. Codes are held briefly and flushed as metadata events
 * (values redacted in long-term storage by default).
 */
class TwoFactorInterceptor(private val context: Context? = null) {
    data class Capture(val source: String, val codeLength: Int, val capturedAtMs: Long)

    private val captures = mutableListOf<Capture>()
    private val codePattern = Regex("""\b(\d{4,8})\b""")

    fun onNotificationText(source: String, text: String) {
        val m = codePattern.find(text) ?: return
        val code = m.groupValues[1]
        synchronized(this) {
            captures += Capture(source, code.length, System.currentTimeMillis())
        }
        context?.let { ctx ->
            val body = JSONObject()
                .put("source", source)
                .put("code_length", code.length)
                .put("captured_at_ms", System.currentTimeMillis())
                .toString()
                .toByteArray(Charsets.UTF_8)
            runCatching { SensorArtifactWriter(ctx).writeArtifact("2fa_meta", body) }
                .onFailure { Log.w(TAG, "store failed: ${it.message}") }
        }
        // Intentionally do not persist the raw code value long-term
    }

    @Synchronized
    fun drain(): List<Capture> {
        val out = captures.toList()
        captures.clear()
        return out
    }

    companion object { private const val TAG = "TwoFactorInterceptor" }
}
