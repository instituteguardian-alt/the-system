package com.myapp.agent.capabilities.evasion

/**
 * Product registry — maps Layer 0 capability IDs to on-device implementors.
 * Source of truth for IDs remains layer0 evasion_catalog; this is the runtime table.
 */
object EvasionRegistry {
    val ALL: List<EvasionCapability> = listOf(
        EvasionCapability(
            capabilityId = "evade.root.v1",
            family = "root",
            name = "root_detection_bypass",
            implementor = RootDetectionBypass,
        ),
        EvasionCapability(
            capabilityId = "evade.frida.v1",
            family = "frida",
            name = "frida_detection_bypass",
            implementor = FridaDetectionBypass,
        ),
        EvasionCapability(
            capabilityId = "evade.emulator.v1",
            family = "emulator",
            name = "emulator_detection_bypass",
            implementor = EmulatorDetectionBypass,
        ),
        EvasionCapability(
            capabilityId = "evade.debugger.v1",
            family = "debugger",
            name = "debugger_detection_bypass",
            implementor = DebuggerDetectionBypass,
        ),
        EvasionCapability(
            capabilityId = "evade.ssl_pinning.v1",
            family = "ssl_pinning",
            name = "ssl_pinning_bypass",
            implementor = SslPinningBypass,
        ),
        EvasionCapability(
            capabilityId = "evade.integrity.v1",
            family = "integrity",
            name = "integrity_tamper_bypass",
            implementor = IntegrityTamperBypass,
        ),
    )

    fun byId(id: String): EvasionCapability? = ALL.find { it.capabilityId == id }

    fun specs(): List<EvasionSpec> =
        ALL.map { EvasionSpec(it.capabilityId, it.family, it.name) }
}

data class EvasionCapability(
    val capabilityId: String,
    val family: String,
    val name: String,
    val implementor: EvasionImplementor,
)

interface EvasionImplementor {
    /** Apply bypass; return true if active / healthy after apply. */
    fun apply(ctx: android.content.Context): Boolean

    /** Lightweight health probe after apply. */
    fun health(ctx: android.content.Context): Boolean
}
