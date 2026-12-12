package com.myapp.agent

import org.junit.Assert.assertEquals
import org.junit.Assert.assertThrows
import org.junit.Test

class TrafficBlendModelTest {
    @Test
    fun idle_profile_has_zero_delay() {
        val m = TrafficBlendModel("idle", 0.5, 200)
        assertEquals(0L, m.delayForPriority(ValueClassifier.Priority.CRITICAL))
    }

    @Test
    fun office_profile_uses_quarter_jitter() {
        val m = TrafficBlendModel("office", 0.5, 200)
        assertEquals(50L, m.delayForPriority(ValueClassifier.Priority.HIGH))
    }

    @Test
    fun mobile_profile_uses_half_jitter() {
        val m = TrafficBlendModel("mobile", 0.5, 200)
        assertEquals(100L, m.delayForPriority(ValueClassifier.Priority.NORMAL))
    }

    @Test
    fun mixed_profile_uses_full_jitter() {
        val m = TrafficBlendModel("mixed", 0.5, 200)
        assertEquals(200L, m.delayForPriority(ValueClassifier.Priority.LOW))
    }

    @Test
    fun invalid_ratio_is_rejected() {
        val m = TrafficBlendModel("mixed", 2.0, 200)
        assertThrows(IllegalArgumentException::class.java) {
            m.delayForPriority(ValueClassifier.Priority.LOW)
        }
    }
}
