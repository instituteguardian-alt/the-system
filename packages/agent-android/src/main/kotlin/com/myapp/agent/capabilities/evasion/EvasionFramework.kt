package com.myapp.agent.capabilities.evasion

import android.content.Context
import com.myapp.agent.TelemetryEmitter

/**
 * Phase 8/9 — Evasion framework (fully wired).
 * Applies the registered set at startup; each family reports health.
 */
data class EvasionSpec(
    val capabilityId: String,
    val family: String,
    val name: String,
)

object EvasionFramework {
    private val applied = linkedMapOf<String, Boolean>()
    private val health = linkedMapOf<String, Boolean>()

    /**
     * Apply all registry capabilities using their implementors.
     */
    fun applyRegistered(ctx: Context): Map<String, Boolean> {
        val results = linkedMapOf<String, Boolean>()
        for (cap in EvasionRegistry.ALL) {
            TelemetryEmitter.event(
                "evasion.apply",
                mapOf(
                    "capability_id" to cap.capabilityId,
                    "family" to cap.family,
                    "name" to cap.name,
                ),
            )
            val ok = try {
                cap.implementor.apply(ctx)
            } catch (_: Exception) {
                false
            }
            val h = try {
                ok && cap.implementor.health(ctx)
            } catch (_: Exception) {
                false
            }
            applied[cap.capabilityId] = ok
            health[cap.capabilityId] = h
            results[cap.capabilityId] = h
            TelemetryEmitter.event(
                "evasion.outcome",
                mapOf(
                    "capability_id" to cap.capabilityId,
                    "family" to cap.family,
                    "ok" to ok,
                    "health" to h,
                ),
            )
            TelemetryEmitter.metric(
                "evasion.health",
                if (h) 1.0 else 0.0,
                mapOf("capability_id" to cap.capabilityId, "family" to cap.family),
            )
            if (h) {
                TelemetryEmitter.antiForensics("local", cap.family)
            }
        }
        return results
    }

    /** Legacy entry used by tests / partial apply. */
    fun applyAll(specs: List<EvasionSpec>, applyOne: (EvasionSpec) -> Boolean) {
        for (spec in specs) {
            TelemetryEmitter.event(
                "evasion.apply",
                mapOf("capability_id" to spec.capabilityId, "family" to spec.family),
            )
            val ok = try {
                applyOne(spec)
            } catch (_: Exception) {
                false
            }
            applied[spec.capabilityId] = ok
            health[spec.capabilityId] = ok
            TelemetryEmitter.event(
                "evasion.outcome",
                mapOf("capability_id" to spec.capabilityId, "ok" to ok),
            )
            TelemetryEmitter.metric(
                "evasion.health",
                if (ok) 1.0 else 0.0,
                mapOf("capability_id" to spec.capabilityId, "family" to spec.family),
            )
            if (ok) {
                TelemetryEmitter.antiForensics("local", spec.family)
            }
        }
    }

    fun recheckHealth(ctx: Context): Map<String, Boolean> {
        for (cap in EvasionRegistry.ALL) {
            val h = try {
                applied[cap.capabilityId] == true && cap.implementor.health(ctx)
            } catch (_: Exception) {
                false
            }
            health[cap.capabilityId] = h
            TelemetryEmitter.metric(
                "evasion.health",
                if (h) 1.0 else 0.0,
                mapOf("capability_id" to cap.capabilityId, "family" to cap.family),
            )
        }
        return health.toMap()
    }

    fun snapshot(): List<Map<String, Any?>> =
        EvasionRegistry.ALL.map { cap ->
            mapOf(
                "capability_id" to cap.capabilityId,
                "family" to cap.family,
                "name" to cap.name,
                "applied" to (applied[cap.capabilityId] ?: false),
                "health" to (health[cap.capabilityId] ?: false),
            )
        }

    fun snapshotMap(): Map<String, Boolean> = health.toMap()
}
