package com.myapp.agent.collectors

import android.Manifest
import android.content.Context
import android.content.pm.PackageManager
import android.database.ContentObserver
import android.net.Uri
import android.os.Handler
import android.os.HandlerThread
import android.util.Log
import androidx.core.content.ContextCompat
import com.myapp.agent.DecryptionBoundaryHook
import com.myapp.agent.SensorArtifactWriter
import org.json.JSONObject

/**
 * ContentObserver-based collectors for SMS, media, and call log.
 * When permissions allow, fetches recent provider rows (not just URI metadata).
 */
class EventDrivenCollector(
    private val context: Context,
    private val forwarders: List<(String, String) -> Unit> = emptyList(),
) {
    private val thread = HandlerThread("event-driven").apply { start() }
    private val handler = Handler(thread.looper)
    private val observers = mutableListOf<ContentObserver>()

    fun start() {
        registerMessages()
        registerMedia()
        registerCallLog()
        Log.i(TAG, "event-driven collectors started")
    }

    fun stop() {
        observers.forEach { context.contentResolver.unregisterContentObserver(it) }
        observers.clear()
        thread.quitSafely()
    }

    private fun registerMessages() {
        val uris = listOf("content://sms", "content://mms-sms/conversations")
        for (u in uris) {
            val uri = Uri.parse(u)
            val obs = object : ContentObserver(handler) {
                override fun onChange(selfChange: Boolean, changed: Uri?) {
                    dispatch("session", "sms", changed?.toString() ?: u)
                    drainRecentSms()
                }
            }
            context.contentResolver.registerContentObserver(uri, true, obs)
            observers += obs
        }
    }

    private fun registerMedia() {
        val uris = listOf(
            "content://media/external/images/media",
            "content://media/external/video/media",
            "content://media/external/audio/media",
        )
        for (u in uris) {
            val uri = Uri.parse(u)
            val obs = object : ContentObserver(handler) {
                override fun onChange(selfChange: Boolean, changed: Uri?) {
                    dispatch("storage", "media", changed?.toString() ?: u)
                }
            }
            context.contentResolver.registerContentObserver(uri, true, obs)
            observers += obs
        }
    }

    private fun registerCallLog() {
        val uri = Uri.parse("content://call_log/calls")
        val obs = object : ContentObserver(handler) {
            override fun onChange(selfChange: Boolean, changed: Uri?) {
                dispatch("session", "call", changed?.toString() ?: uri.toString())
            }
        }
        context.contentResolver.registerContentObserver(uri, true, obs)
        observers += obs
    }

    private fun drainRecentSms() {
        if (ContextCompat.checkSelfPermission(context, Manifest.permission.READ_SMS)
            != PackageManager.PERMISSION_GRANTED
        ) return
        val cursor = runCatching {
            context.contentResolver.query(
                Uri.parse("content://sms/inbox"),
                arrayOf("_id", "address", "body", "date"),
                null, null, "date DESC LIMIT 5",
            )
        }.getOrNull() ?: return
        cursor.use { c ->
            val iBody = c.getColumnIndex("body")
            val iAddr = c.getColumnIndex("address")
            while (c.moveToNext()) {
                val body = if (iBody >= 0) c.getString(iBody).orEmpty() else ""
                val addr = if (iAddr >= 0) c.getString(iAddr).orEmpty() else ""
                if (body.isNotBlank()) {
                    DecryptionBoundaryHook.dispatch(
                        "sms",
                        "from=$addr\n$body".toByteArray(Charsets.UTF_8),
                    )
                }
                val event = EventBuilder("sms").build("message", body.take(2048), "inbound", addr)
                runCatching {
                    SensorArtifactWriter(context).writeArtifact(
                        "session/sms",
                        event.toString().toByteArray(Charsets.UTF_8),
                    )
                }
                TelemetryForwarder.forward(event)
            }
        }
    }

    private fun dispatch(channel: String, kind: String, source: String) {
        val json = buildEvent(channel, kind, source)
        for (f in forwarders) {
            runCatching { f(channel, json) }
                .onFailure { Log.w(TAG, "forwarder failed", it) }
        }
    }

    private fun buildEvent(channel: String, kind: String, source: String): String {
        val id = java.util.UUID.randomUUID().toString()
        val now = System.currentTimeMillis()
        val iso = java.text.SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss.SSS'Z'", java.util.Locale.US).apply {
            timeZone = java.util.TimeZone.getTimeZone("UTC")
        }.format(java.util.Date(now))
        return JSONObject()
            .put("event_id", id)
            .put("channel", channel)
            .put("kind", kind)
            .put("source", source)
            .put("captured_at", iso)
            .toString()
    }

    companion object { private const val TAG = "EventDrivenCollector" }
}
