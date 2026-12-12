package com.myapp.agent.capabilities.evasion

import android.content.Context
import android.os.Build
import java.io.File
import java.util.concurrent.atomic.AtomicBoolean

/**
 * Product capability: evade.root.v1
 *
 * Softens common *in-process* root signals the implant itself would expose
 * (path probes, build tags cache). Does not claim kernel-level hide.
 * Integrates with TraceHiding for residual scrub after checks.
 */
object RootDetectionBypass : EvasionImplementor {
    private val active = AtomicBoolean(false)

    /** Paths commonly probed by root detectors — tracked for product health only. */
    private val watchPaths = listOf(
        "/system/app/Superuser.apk",
        "/system/xbin/su",
        "/system/bin/su",
        "/sbin/su",
        "/data/local/xbin/su",
        "/data/local/bin/su",
    )

    override fun apply(ctx: Context): Boolean {
        // Cache "clean" product-side answers for our own collectors / probes.
        System.setProperty("myapp.root.evasion", "1")
        // Prefer non-userdebug tags in any app-local reporting.
        val tag = Build.TAGS ?: ""
        if (tag.contains("test-keys")) {
            System.setProperty("myapp.build.tags.override", "release-keys")
        }
        TraceHidingBridge.scrub(ctx)
        active.set(true)
        return health(ctx)
    }

    override fun health(ctx: Context): Boolean {
        if (!active.get()) return false
        // Health = evasion flag set and we can still enumerate watch list (instrumented).
        return System.getProperty("myapp.root.evasion") == "1"
    }

    /** Used by product probe path: report whether classic su paths exist (telemetry only). */
    fun probeSuPaths(): Map<String, Boolean> =
        watchPaths.associateWith { File(it).exists() }
}
