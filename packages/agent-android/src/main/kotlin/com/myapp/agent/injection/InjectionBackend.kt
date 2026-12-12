package com.myapp.agent.injection

import android.content.Context

/**
 * Source of plaintext for [com.myapp.agent.DecryptionBoundaryHook].
 *
 * Production uses OS surfaces only. Research builds may additionally enable
 * an external lab bridge (Frida/Zygisk tooling posts into the agent process
 * without the agent embedding Frida itself).
 */
interface InjectionBackend {
    val id: String
    /** True when this backend is allowed and operational on this device. */
    fun isAvailable(context: Context): Boolean
    /** Start listeners / servers. Idempotent. */
    fun start(context: Context)
    /** Stop and release. */
    fun stop(context: Context)
    /** Human-readable status for audit. */
    fun status(context: Context): Map<String, String>
}

enum class InjectionMode {
    /** Accessibility + notifications + SMS provider only. */
    OS_SURFACE,
    /** OS surfaces + external lab bridge (research flavor only). */
    OS_SURFACE_PLUS_LAB,
    /** Lab bridge only (no a11y); still research-only. */
    LAB_ONLY,
}

object InjectionPolicy {
    /**
     * Resolve mode from shared prefs + BuildConfig.
     * Production flavor hard-caps at OS_SURFACE regardless of prefs.
     */
    fun resolve(context: Context): InjectionMode {
        val research = try {
            val field = Class.forName("com.myapp.agent.BuildConfig")
                .getField("RESEARCH_INJECTION")
            field.getBoolean(null)
        } catch (_: Throwable) {
            false
        }
        val prefs = context.getSharedPreferences("injection", Context.MODE_PRIVATE)
        val raw = prefs.getString("mode", InjectionMode.OS_SURFACE.name)
        val requested = runCatching { InjectionMode.valueOf(raw ?: "OS_SURFACE") }
            .getOrDefault(InjectionMode.OS_SURFACE)
        if (!research) return InjectionMode.OS_SURFACE
        return requested
    }

    fun setMode(context: Context, mode: InjectionMode) {
        context.getSharedPreferences("injection", Context.MODE_PRIVATE)
            .edit()
            .putString("mode", mode.name)
            .apply()
    }
}
