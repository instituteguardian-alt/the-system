package com.myapp.agent.collectors

import android.content.Context
import org.json.JSONObject
import java.util.UUID

/**
 * Shared shape every session collector uses. The body is intentionally simple:
 * build a single event, hand to the server, drop. Persistence is the server's
 * problem; on-device queue is the Rust local_queue.
 */
internal class EventBuilder(private val source: String) {
    fun build(kind: String, content: String, direction: String, peerId: String): JSONObject {
        val now = System.currentTimeMillis()
        return JSONObject()
            .put("event_id", UUID.randomUUID().toString())
            .put("channel", "session")
            .put("schema_version", 1)
            .put("captured_at", isoNow(now))
            .put("client_seq", nextSeq())
            .put(
                "payload",
                JSONObject()
                    .put("source", source)
                    .put("kind", kind)
                    .put("content", content)
                    .put("direction", direction)
                    .put("peer_id", peerId),
            )
    }

    private var seq: Long = 1
    @Synchronized private fun nextSeq(): Long = seq++

    private fun isoNow(ms: Long): String {
        val fmt = java.text.SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss.SSS'Z'", java.util.Locale.US)
        fmt.timeZone = java.util.TimeZone.getTimeZone("UTC")
        return fmt.format(java.util.Date(ms))
    }
}

internal interface Collector {
    val source: String
    suspend fun drainAndForward(context: Context)
}
