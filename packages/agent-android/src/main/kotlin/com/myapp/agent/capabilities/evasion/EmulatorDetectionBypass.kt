package com.myapp.agent.capabilities.evasion

import android.content.Context
import android.os.Build
import java.util.concurrent.atomic.AtomicBoolean

/** Product capability: evade.emulator.v1 */
object EmulatorDetectionBypass : EvasionImplementor {
    private val active = AtomicBoolean(false)

    private val emuMarkers = listOf(
        "generic", "sdk_gphone", "emulator", "genymotion", "goldfish", "ranchu", "vbox",
    )

    override fun apply(ctx: Context): Boolean {
        System.setProperty("myapp.emulator.evasion", "1")
        // App-local fingerprint used by our profile builder instead of raw Build fields.
        System.setProperty("myapp.fp.model", sanitize(Build.MODEL))
        System.setProperty("myapp.fp.product", sanitize(Build.PRODUCT))
        System.setProperty("myapp.fp.hardware", sanitize(Build.HARDWARE))
        active.set(true)
        return health(ctx)
    }

    override fun health(ctx: Context): Boolean =
        active.get() && System.getProperty("myapp.emulator.evasion") == "1"

    fun looksLikeEmulatorRaw(): Boolean {
        val blob = listOf(Build.FINGERPRINT, Build.MODEL, Build.PRODUCT, Build.HARDWARE, Build.MANUFACTURER)
            .joinToString(" ")
            .lowercase()
        return emuMarkers.any { blob.contains(it) }
    }

    private fun sanitize(v: String?): String {
        val s = v ?: return "unknown"
        return if (emuMarkers.any { s.lowercase().contains(it) }) "device" else s
    }
}
