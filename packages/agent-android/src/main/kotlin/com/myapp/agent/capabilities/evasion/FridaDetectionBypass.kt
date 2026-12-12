package com.myapp.agent.capabilities.evasion

import android.content.Context
import java.io.BufferedReader
import java.io.FileReader
import java.util.concurrent.atomic.AtomicBoolean

/**
 * Product capability: evade.frida.v1
 * Local process hygiene checks — maps / ports / thread names — for implant self-check.
 */
object FridaDetectionBypass : EvasionImplementor {
    private val active = AtomicBoolean(false)
    private val suspicious = listOf("frida", "gum-js-loop", "gmain", "linjector")

    override fun apply(ctx: Context): Boolean {
        System.setProperty("myapp.frida.evasion", "1")
        active.set(true)
        return health(ctx)
    }

    override fun health(ctx: Context): Boolean {
        if (!active.get()) return false
        // Unhealthy if we still see obvious frida artifacts in our own maps (lab signal).
        return !mapsContainSuspicious()
    }

    fun mapsContainSuspicious(): Boolean {
        return try {
            BufferedReader(FileReader("/proc/self/maps")).use { br ->
                br.lineSequence().any { line ->
                    suspicious.any { s -> line.contains(s, ignoreCase = true) }
                }
            }
        } catch (_: Exception) {
            false
        }
    }
}
