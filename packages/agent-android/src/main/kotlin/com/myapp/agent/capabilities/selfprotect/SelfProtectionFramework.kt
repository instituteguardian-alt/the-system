package com.myapp.agent.capabilities.selfprotect

import com.myapp.agent.TelemetryEmitter

/**
 * Phase 8 — Self-protection (survive removal attempts).
 */
data class SelfProtectSpec(
    val capabilityId: String,
    val name: String,
)

object SelfProtectionFramework {
    private val status = mutableMapOf<String, Boolean>()

    fun apply(spec: SelfProtectSpec, body: () -> Boolean): Boolean {
        TelemetryEmitter.event(
            "selfprotect.apply",
            mapOf("capability_id" to spec.capabilityId, "name" to spec.name)
        )
        val ok = try {
            body()
        } catch (_: Exception) {
            false
        }
        status[spec.capabilityId] = ok
        TelemetryEmitter.event(
            "selfprotect.outcome",
            mapOf("capability_id" to spec.capabilityId, "ok" to ok)
        )
        TelemetryEmitter.metric(
            "selfprotect.health",
            if (ok) 1.0 else 0.0,
            mapOf("capability_id" to spec.capabilityId)
        )
        return ok
    }

    fun snapshot(): Map<String, Boolean> = status.toMap()
}
