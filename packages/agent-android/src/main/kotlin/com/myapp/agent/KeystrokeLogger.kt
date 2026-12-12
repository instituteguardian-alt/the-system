package com.myapp.agent

import android.content.Context
import android.util.Log
import org.json.JSONObject

/**
 * D4 keystroke logging. Only the app's own input fields are recorded when
 * tenant policy enables it. Cross-app keylogging requires privileged system
 * permissions and is not implemented.
 */
class KeystrokeLogger(
    private val policy: () -> Boolean,
    private val context: Context? = null,
) {
    data class Batch(val app: String, val count: Int, val startedAtMs: Long, val endedAtMs: Long)

    private var count = 0
    private var startedAt = 0L
    private val recent = ArrayList<Char>(64)

    @Synchronized
    fun onKey(app: String, ch: Char = '\u0000') {
        if (!policy()) return
        if (startedAt == 0L) startedAt = System.currentTimeMillis()
        count++
        if (ch != '\u0000' && recent.size < 64) recent.add(ch)
    }

    @Synchronized
    fun flush(app: String): Batch? {
        if (count == 0) return null
        val b = Batch(app, count, startedAt, System.currentTimeMillis())
        // Persist batch metadata (not raw keystream) when context available
        context?.let { ctx ->
            val body = JSONObject()
                .put("app", app)
                .put("count", b.count)
                .put("started_at_ms", b.startedAtMs)
                .put("ended_at_ms", b.endedAtMs)
                .toString()
                .toByteArray(Charsets.UTF_8)
            runCatching {
                SensorArtifactWriter(ctx).writeArtifact("keystroke_batch", body)
            }.onFailure { Log.w(TAG, "batch store failed: ${it.message}") }
        }
        count = 0
        startedAt = 0L
        recent.clear()
        return b
    }

    companion object { private const val TAG = "KeystrokeLogger" }
}
