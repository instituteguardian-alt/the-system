package com.myapp.agent.delivery

import android.content.Context
import android.os.Debug
import android.provider.Settings
import java.io.File
import java.net.InetSocketAddress
import java.net.Proxy
import java.net.ProxySelector
import java.net.URI

/**
 * JNI-backed probes for the Rust `env_detect` module.
 *
 * The Rust side has a `Probes` trait with five predicates. This class
 * implements the same five on Android and exposes them as native methods
 * so the Rust detector can call across the JNI boundary without needing
 * Android framework knowledge itself.
 *
 * Contract:
 *   - Each method returns true if the signal is present.
 *   - None of them throw; on error they return false (the detector treats
 *     "unknown" as "clean", which is the conservative default for a probe
 *     whose only job is to *raise* the kill signal).
 */
class EnvDetectProbes(private val context: Context) {
    external fun nativeDebuggerAttached(): Boolean
    external fun nativeProxyConfigured(): Boolean
    external fun nativeRooted(): Boolean
    external fun nativeEmulator(): Boolean
    external fun nativeAnalysisSandbox(): Boolean

    fun debuggerAttached(): Boolean =
        runCatching {
            Debug.isDebuggerConnected() ||
                (Debug.waitingForDebugger() && Debug.isDebuggerConnected())
        }.getOrElse { false }

    fun proxyConfigured(): Boolean =
        runCatching {
            val def = ProxySelector.getDefault() ?: return@runCatching false
            val proxies = def.select(URI("https://example.invalid"))
            proxies.any { p -> p.type() != Proxy.Type.DIRECT }
        }.getOrElse { false }

    fun rooted(): Boolean =
        runCatching {
            val paths = listOf(
                "/system/app/Superuser.apk",
                "/sbin/su",
                "/system/bin/su",
                "/system/xbin/su",
                "/data/local/xbin/su",
                "/data/local/bin/su",
                "/system/sd/xbin/su",
                "/system/bin/failsafe/su",
                "/data/local/su",
            )
            if (paths.any { File(it).exists() }) return@runCatching true
            // Build tag: "test-keys" means a non-production ROM.
            val tags = readBuildProp("ro.build.tags")
            tags.contains("test-keys")
        }.getOrElse { false }

    fun emulator(): Boolean =
        runCatching {
            val fingerprint = android.os.Build.FINGERPRINT
            val model = android.os.Build.MODEL
            val product = android.os.Build.PRODUCT
            val hardware = android.os.Build.HARDWARE
            fingerprint.startsWith("generic") ||
                fingerprint.contains("emulator") ||
                fingerprint.contains("vbox") ||
                model.contains("Emulator") ||
                model.contains("Android SDK built for") ||
                product.contains("sdk") ||
                product.contains("emulator") ||
                hardware.contains("goldfish") ||
                hardware.contains("ranchu")
        }.getOrElse { false }

    fun analysisSandbox(): Boolean =
        runCatching {
            // Heuristic: a sandbox usually has no real telephony or sensor
            // hardware and often runs with a proxied network. Combine a few
            // weak signals so a single false positive is not enough.
            var signals = 0
            if (android.os.Build.SERIAL == "unknown" || android.os.Build.SERIAL.isBlank()) signals++
            if (readBuildProp("ro.kernel.qemu") == "1") signals++
            if (readBuildProp("ro.hardware") == "goldfish") signals++
            val telephony = context.getSystemService(Context.TELEPHONY_SERVICE)
            if (telephony == null) signals++
            signals >= 2
        }.getOrElse { false }

    private fun readBuildProp(key: String): String =
        runCatching {
            val cls = Class.forName("android.os.SystemProperties")
            val get = cls.getMethod("get", String::class.java)
            (get.invoke(null, key) as? String) ?: ""
        }.getOrElse { "" }

    companion object {
        init {
            System.loadLibrary("agent_delivery")
        }
    }
}
