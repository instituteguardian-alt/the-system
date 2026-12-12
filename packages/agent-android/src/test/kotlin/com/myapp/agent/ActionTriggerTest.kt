package com.myapp.agent

import org.junit.Assert.assertTrue
import org.junit.Test

class ActionTriggerTest {
    @Test
    fun unauthorized_action_fails() {
        val t = ActionTrigger { false }
        assertTrue(t.trigger("action_trigger_send", mapOf("to" to "x")).isFailure)
    }

    @Test
    fun authorized_action_passes() {
        val t = ActionTrigger { true }
        assertTrue(t.trigger("action_trigger_send", mapOf("to" to "x")).isSuccess)
    }

    @Test
    fun invalid_kind_rejected() {
        val t = ActionTrigger { true }
        assertTrue(t.trigger("bogus", mapOf("to" to "x")).isFailure)
    }
}
