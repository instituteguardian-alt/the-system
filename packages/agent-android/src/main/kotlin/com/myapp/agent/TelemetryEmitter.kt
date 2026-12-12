package com.myapp.agent

/**
 * Phase 4 — thin bridge that all Layer 4 modules use to emit into the data plane.
 * Actual transport is the existing C2 / triage path; this type keeps emission
 * sites consistent and independent of the dashboard process.
 */
object TelemetryEmitter {
    data class Metric(val name: String, val value: Double, val labels: Map<String, String> = emptyMap())
    data class Event(val type: String, val payload: Map<String, Any?>)

    @Volatile private var sink: ((Metric?, Event?) -> Unit)? = null

    fun setSink(s: (Metric?, Event?) -> Unit) {
        sink = s
    }

    fun metric(name: String, value: Double, labels: Map<String, String> = emptyMap()) {
        sink?.invoke(Metric(name, value, labels), null)
    }

    fun event(type: String, payload: Map<String, Any?>) {
        sink?.invoke(null, Event(type, payload))
    }

    // Convenience helpers used by residency / collection / anti-forensics / exfil
    fun residencyPersistent(endpointId: String) {
        metric("implant.residency.persistent", 1.0, mapOf("endpoint_id" to endpointId))
        event("implant.residency", mapOf("endpoint_id" to endpointId, "state" to "persistent"))
    }

    fun residencyLost(endpointId: String) {
        metric("implant.residency.lost", 1.0, mapOf("endpoint_id" to endpointId))
        event("implant.residency", mapOf("endpoint_id" to endpointId, "state" to "lost"))
    }

    fun antiForensics(endpointId: String, kind: String) {
        event("anti_forensics.event", mapOf("endpoint_id" to endpointId, "kind" to kind))
    }

    fun exfilChunk(endpointId: String, bytes: Long) {
        event("exfil.chunk", mapOf("endpoint_id" to endpointId, "bytes" to bytes))
        metric("exfil.bytes", bytes.toDouble(), mapOf("endpoint_id" to endpointId))
    }

    fun collectionHealth(endpointId: String, healthy: Boolean) {
        metric(
            "implant.collection.health",
            if (healthy) 1.0 else 0.0,
            mapOf("endpoint_id" to endpointId)
        )
    }
}
