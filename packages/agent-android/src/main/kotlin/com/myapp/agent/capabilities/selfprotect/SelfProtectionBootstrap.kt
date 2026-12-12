package com.myapp.agent.capabilities.selfprotect

import android.content.Context
import com.myapp.agent.TelemetryEmitter

object SelfProtectionBootstrap {
    fun start(ctx: Context) {
        val specs = listOf(
            SelfProtectSpec("selfprotect.process_hide.v1", "process_hiding"),
            SelfProtectSpec("selfprotect.file_hide.v1", "file_hiding"),
            SelfProtectSpec("selfprotect.net_hide.v1", "network_hiding"),
            SelfProtectSpec("selfprotect.kill_resist.v1", "kill_resistance"),
        )
        for (spec in specs) {
            SelfProtectionFramework.apply(spec) {
                // Marker only — platform-specific hide is host-dependent.
                ctx.getSharedPreferences("selfprotect", Context.MODE_PRIVATE)
                    .edit()
                    .putBoolean(spec.capabilityId, true)
                    .apply()
                true
            }
        }
        TelemetryEmitter.event(
            "selfprotect.bootstrap.complete",
            mapOf("snapshot" to SelfProtectionFramework.snapshot()),
        )
    }
}
