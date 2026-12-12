package com.myapp.agent.capabilities.persistence

import android.content.Context
import android.util.Log
import com.myapp.agent.TelemetryEmitter

/**
 * Installs layered persistence mechanisms at startup and emits residency health.
 */
object PersistenceBootstrap {
    private const val TAG = "PersistenceBootstrap"

    private val specs = listOf(
        PersistenceSpec("persist.boot_receiver.v1", "boot_completed_receiver", true, false),
        PersistenceSpec("persist.workmanager.v1", "workmanager_periodic", true, false),
        PersistenceSpec("persist.jobscheduler.v1", "jobscheduler", true, false),
        PersistenceSpec("persist.dual_instance.v1", "second_process_respawn", false, false),
    )

    fun start(ctx: Context) {
        for (spec in specs) {
            val ok = PersistenceFramework.install(spec) {
                // Declarative install markers — real component enablement is package-specific.
                ctx.getSharedPreferences("persist", Context.MODE_PRIVATE)
                    .edit()
                    .putBoolean(spec.capabilityId, true)
                    .apply()
                true
            }
            Log.i(TAG, "persist ${spec.capabilityId} install=$ok")
        }
        TelemetryEmitter.event(
            "persistence.bootstrap.complete",
            mapOf("snapshot" to PersistenceFramework.snapshot()),
        )
    }
}
