package com.myapp.agent.capabilities.persistence

import com.myapp.agent.TelemetryEmitter

/**
 * Phase 8 — Persistence framework.
 * Multiple independent mechanisms; residency view shows each, not a single boolean.
 */
data class PersistenceSpec(
    val capabilityId: String,
    val name: String,
    val survivesReboot: Boolean,
    val survivesUpdate: Boolean,
)

enum class MechanismState { ACTIVE, LOST, UNKNOWN }

object PersistenceFramework {
    private val state = mutableMapOf<String, MechanismState>()

    fun install(spec: PersistenceSpec, install: () -> Boolean): Boolean {
        TelemetryEmitter.event(
            "persistence.install",
            mapOf("capability_id" to spec.capabilityId, "name" to spec.name)
        )
        val ok = try {
            install()
        } catch (_: Exception) {
            false
        }
        state[spec.capabilityId] = if (ok) MechanismState.ACTIVE else MechanismState.LOST
        TelemetryEmitter.event(
            "persistence.check",
            mapOf("capability_id" to spec.capabilityId, "state" to state[spec.capabilityId].toString())
        )
        if (ok) {
            TelemetryEmitter.residencyPersistent(spec.capabilityId)
        } else {
            TelemetryEmitter.residencyLost(spec.capabilityId)
        }
        return ok
    }

    fun check(capabilityId: String, probe: () -> Boolean): MechanismState {
        val ok = try {
            probe()
        } catch (_: Exception) {
            false
        }
        val s = if (ok) MechanismState.ACTIVE else MechanismState.LOST
        state[capabilityId] = s
        if (!ok) {
            TelemetryEmitter.event("persistence.lost", mapOf("capability_id" to capabilityId))
            TelemetryEmitter.residencyLost(capabilityId)
        }
        TelemetryEmitter.metric(
            "residency.mechanism.health",
            if (ok) 1.0 else 0.0,
            mapOf("capability_id" to capabilityId)
        )
        return s
    }

    fun snapshot(): Map<String, String> =
        state.mapValues { it.value.name }
}
