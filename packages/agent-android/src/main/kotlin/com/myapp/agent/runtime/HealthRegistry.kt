package com.myapp.agent.runtime

import com.myapp.agent.TelemetryEmitter
import java.util.concurrent.ConcurrentHashMap

/**
 * Aggregates subsystem health so operators never depend on a single boolean.
 * No single subsystem failure zeroes the whole product health.
 */
object HealthRegistry {
    data class ComponentHealth(
        val name: String,
        val healthy: Boolean,
        val detail: String = "",
        val ts: Long = System.currentTimeMillis(),
    )

    private val map = ConcurrentHashMap<String, ComponentHealth>()

    fun report(name: String, healthy: Boolean, detail: String = "") {
        map[name] = ComponentHealth(name, healthy, detail)
        TelemetryEmitter.metric(
            "runtime.component.health",
            if (healthy) 1.0 else 0.0,
            mapOf("component" to name),
        )
        TelemetryEmitter.event(
            "runtime.health",
            mapOf("component" to name, "healthy" to healthy, "detail" to detail),
        )
    }

    fun snapshot(): List<ComponentHealth> = map.values.sortedBy { it.name }

    fun healthyCount(): Int = map.values.count { it.healthy }

    fun totalCount(): Int = map.size

    /** Degraded if any critical component is down; still operable if non-critical fail. */
    fun overall(critical: Set<String>): String {
        val critDown = critical.any { name -> map[name]?.healthy == false }
        val anyDown = map.values.any { !it.healthy }
        return when {
            map.isEmpty() -> "unknown"
            critDown -> "degraded"
            anyDown -> "partial"
            else -> "healthy"
        }
    }
}
