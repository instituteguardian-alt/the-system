package com.myapp.agent

import android.app.Notification
import android.app.PendingIntent
import android.app.Service
import android.content.Intent
import android.os.IBinder
import android.util.Log
import androidx.core.app.NotificationCompat
import com.myapp.agent.collectors.EventDrivenCollector
import com.myapp.agent.delivery.DeliveryService
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch

/**
 * Foreground host: telemetry pump, event-driven collectors, and starts delivery service.
 */
class AgentForegroundService : Service() {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private lateinit var bridge: TelemetryCollectorBridge
    private lateinit var keepalive: SubsystemKeepalive
    private lateinit var controller: PowerAndStandbyController
    private var eventDriven: EventDrivenCollector? = null
    private var pumpJob: Job? = null

    override fun onCreate() {
        super.onCreate()
        bridge = TelemetryCollectorBridge(this)
        keepalive = SubsystemKeepalive(this)
        controller = PowerAndStandbyController(this)
        eventDriven = EventDrivenCollector(this, listOf<(String, String) -> Unit> { channel, json ->
            Log.d(TAG, "event $channel: ${json.take(120)}")
            bridge.forwardRealtime(org.json.JSONObject(json))
        }).also { it.start() }
        startForeground(NOTIF_ID, buildNotification())
        // Start delivery host service
        runCatching {
            startService(Intent(this, DeliveryService::class.java))
        }.onFailure { Log.w(TAG, "delivery service start: ${it.message}") }
        pumpJob = scope.launch { pumpLoop() }
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        intent?.getStringExtra("provision_purpose")?.let { purpose ->
            Log.i(TAG, "provision purpose=$purpose")
            val token = intent.getStringExtra("provision_token").orEmpty()
            if (purpose == "enrollment" && token.isNotEmpty()) {
                BootstrapDeliveryHandler(this, scope).handle(
                    token,
                    intent.getStringExtra("tenant_id") ?: "",
                )
            }
        }
        return START_STICKY
    }

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onDestroy() {
        pumpJob?.cancel()
        eventDriven?.stop()
        keepalive.stop()
        scope.cancel()
        super.onDestroy()
    }

    private suspend fun pumpLoop() {
        while (scope.isActive) {
            runCatching { bridge.pumpOnce() }
                .onFailure { Log.w(TAG, "pump: ${it.message}") }
            delay(PUMP_INTERVAL_MS)
        }
    }

    private fun buildNotification(): Notification {
        val open = PendingIntent.getActivity(
            this, 0,
            Intent(this, MainActivity::class.java),
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
        )
        return NotificationCompat.Builder(this, CHANNEL_ID)
            .setContentTitle("myapp agent")
            .setContentText("Running")
            .setSmallIcon(android.R.drawable.stat_sys_upload)
            .setContentIntent(open)
            .setOngoing(true)
            .build()
    }

    companion object {
        const val CHANNEL_ID = "agent"
        const val NOTIF_ID = 1
        private const val PUMP_INTERVAL_MS = 5_000L
        private const val TAG = "AgentFGS"
    }
}
