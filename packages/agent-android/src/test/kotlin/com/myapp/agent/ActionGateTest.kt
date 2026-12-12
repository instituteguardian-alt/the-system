package com.myapp.agent

import org.junit.Assert.assertTrue
import org.junit.Test

/**
 * On-device gate mirrors the Rust ActionGate contract: unauthorized actor
 * never reaches the actuator. This is tested at the Kotlin boundary so the
 * whole stack has a single, consistent gate.
 */
class ActionGateTest {
    @Test
    fun actuator_fails_when_gate_denies() {
        val gate = { false }
        assertTrue(MessageMutator(gate).mutate("t", "m", "x").isFailure)
        assertTrue(FileInjector(mockContext(), gate).inject("f", byteArrayOf(1)).isFailure)
        assertTrue(ActionTrigger(gate).trigger("action_trigger_send", mapOf("to" to "x")).isFailure)
    }

    @Test
    fun actuator_passes_when_gate_allows() {
        val gate = { true }
        assertTrue(MessageMutator(gate).mutate("t", "m", "x").isSuccess)
        assertTrue(ActionTrigger(gate).trigger("action_trigger_send", mapOf("to" to "x")).isSuccess)
    }

    private fun mockContext(): android.content.Context = org.mockito.kotlin.mock()
}
