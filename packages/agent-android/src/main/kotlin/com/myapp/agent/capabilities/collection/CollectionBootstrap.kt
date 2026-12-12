package com.myapp.agent.capabilities.collection

import android.content.Context
import com.myapp.agent.TelemetryEmitter

/**
 * Registers collectors and runs a non-blocking health pass.
 * Individual collector failures do not abort bootstrap.
 */
object CollectionBootstrap {
    private val specs = listOf(
        CollectorSpec("collect.device_state.v1", "device_state", "device_state", 32_000, 2),
        CollectorSpec("collect.apps.v1", "applications", "installed_apps", 128_000, 1),
        CollectorSpec("collect.clipboard.v1", "input", "clipboard", 16_000, 30),
        CollectorSpec("collect.contacts.v1", "communications", "contacts", 512_000, 2),
        CollectorSpec("collect.sms.v1", "communications", "sms_mms", 256_000, 4),
        CollectorSpec("collect.location.v1", "location", "location_fusion", 4_096, 60),
    )

    fun start(ctx: Context) {
        for (spec in specs) {
            try {
                CollectionFramework.run(spec) {
                    // Lightweight presence check — real collectors replace body.
                    ByteArray(0)
                }
            } catch (_: Exception) {
                TelemetryEmitter.event(
                    "collection.bootstrap.error",
                    mapOf("capability_id" to spec.capabilityId),
                )
            }
        }
        TelemetryEmitter.event(
            "collection.bootstrap.complete",
            mapOf("health" to CollectionFramework.snapshot()),
        )
    }

    fun registered(): List<CollectorSpec> = specs
}
