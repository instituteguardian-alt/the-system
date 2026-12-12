package com.myapp.agent.injection

import android.content.Context
import android.util.Log

/**
 * Starts the right set of [InjectionBackend]s for the current policy/flavor.
 */
object InjectionCoordinator {
    private val backends = mutableListOf<InjectionBackend>()
    @Volatile private var started = false

    @Synchronized
    fun start(context: Context) {
        if (started) return
        val app = context.applicationContext
        val mode = InjectionPolicy.resolve(app)
        backends.clear()
        when (mode) {
            InjectionMode.OS_SURFACE -> {
                backends += OsSurfaceBackend()
            }
            InjectionMode.OS_SURFACE_PLUS_LAB -> {
                backends += OsSurfaceBackend()
                backends += ExternalBridgeBackend()
            }
            InjectionMode.LAB_ONLY -> {
                backends += ExternalBridgeBackend()
            }
        }
        backends.forEach { b ->
            if (b.isAvailable(app) || b is OsSurfaceBackend) {
                runCatching { b.start(app) }
                    .onFailure { Log.w(TAG, "start ${b.id}: ${it.message}") }
            } else {
                Log.i(TAG, "skip ${b.id}: not available")
            }
        }
        started = true
        Log.i(TAG, "injection mode=$mode backends=${backends.map { it.id }}")
    }

    @Synchronized
    fun stop(context: Context) {
        val app = context.applicationContext
        backends.forEach { runCatching { it.stop(app) } }
        backends.clear()
        started = false
    }

    fun status(context: Context): Map<String, Any> {
        val app = context.applicationContext
        return mapOf(
            "mode" to InjectionPolicy.resolve(app).name,
            "backends" to backends.map { it.status(app) },
        )
    }

    private const val TAG = "InjectionCoordinator"
}
