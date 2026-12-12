package com.myapp.agent.capabilities.collection

import com.myapp.agent.TelemetryEmitter

/**
 * Phase 8 — Collection framework.
 * Collectors are declarative; this framework handles scheduling hooks,
 * budget enforcement, telemetry, and health signals.
 */
data class CollectorSpec(
    val capabilityId: String,
    val dataClass: String,
    val name: String,
    val budgetBytesPerCycle: Long,
    val budgetRatePerHour: Int,
)

data class CollectionResult(
    val capabilityId: String,
    val ok: Boolean,
    val bytes: Long,
    val failureReason: String? = null,
)

object CollectionFramework {
    private val health = mutableMapOf<String, Boolean>()

    fun run(spec: CollectorSpec, collect: () -> ByteArray?): CollectionResult {
        TelemetryEmitter.event(
            "collection.attempt",
            mapOf("capability_id" to spec.capabilityId, "data_class" to spec.dataClass)
        )
        return try {
            val data = collect()
            if (data == null) {
                mark(spec.capabilityId, false)
                val r = CollectionResult(spec.capabilityId, false, 0, "empty")
                emitOutcome(r)
                r
            } else if (data.size > spec.budgetBytesPerCycle) {
                mark(spec.capabilityId, false)
                val r = CollectionResult(spec.capabilityId, false, data.size.toLong(), "budget_exceeded")
                emitOutcome(r)
                r
            } else {
                mark(spec.capabilityId, true)
                val r = CollectionResult(spec.capabilityId, true, data.size.toLong())
                emitOutcome(r)
                TelemetryEmitter.metric(
                    "collection.bytes",
                    data.size.toDouble(),
                    mapOf("capability_id" to spec.capabilityId)
                )
                r
            }
        } catch (e: SecurityException) {
            mark(spec.capabilityId, false)
            val r = CollectionResult(spec.capabilityId, false, 0, "permission_revoked")
            emitOutcome(r)
            r
        } catch (e: Exception) {
            mark(spec.capabilityId, false)
            val r = CollectionResult(spec.capabilityId, false, 0, e.javaClass.simpleName)
            emitOutcome(r)
            r
        }
    }

    fun healthOf(capabilityId: String): Boolean = health[capabilityId] ?: false

    fun snapshot(): Map<String, Boolean> = health.toMap()

    private fun mark(id: String, ok: Boolean) {
        health[id] = ok
        TelemetryEmitter.metric(
            "collection.health",
            if (ok) 1.0 else 0.0,
            mapOf("capability_id" to id)
        )
    }

    private fun emitOutcome(r: CollectionResult) {
        TelemetryEmitter.event(
            "collection.outcome",
            mapOf(
                "capability_id" to r.capabilityId,
                "ok" to r.ok,
                "bytes" to r.bytes,
                "failure" to r.failureReason
            )
        )
    }
}
