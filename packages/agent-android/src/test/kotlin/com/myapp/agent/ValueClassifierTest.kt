package com.myapp.agent

import org.junit.Assert.assertEquals
import org.junit.Test

class ValueClassifierTest {
    private val c = ValueClassifier()

    @Test
    fun signal_is_critical() {
        assertEquals(ValueClassifier.Priority.CRITICAL, c.classify("signal", "message", "session"))
    }

    @Test
    fun protonmail_is_critical() {
        assertEquals(ValueClassifier.Priority.CRITICAL, c.classify("protonmail", "message", "session"))
    }

    @Test
    fun credential_is_high() {
        assertEquals(ValueClassifier.Priority.HIGH, c.classify("email", "credential", "input"))
    }

    @Test
    fun state_channel_is_critical() {
        assertEquals(ValueClassifier.Priority.CRITICAL, c.classify("email", "message", "state"))
    }

    @Test
    fun message_is_normal() {
        assertEquals(ValueClassifier.Priority.NORMAL, c.classify("email", "message", "session"))
    }

    @Test
    fun unknown_is_low() {
        assertEquals(ValueClassifier.Priority.LOW, c.classify("email", "unknown", "session"))
    }
}
