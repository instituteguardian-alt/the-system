package com.myapp.agent

import org.junit.Assert.assertTrue
import org.junit.Test

class CloudAccountAccessTest {
    @Test
    fun access_denied_when_policy_off() {
        val c = CloudAccountAccess { false }
        assertTrue(c.list("icloud").isFailure)
    }

    @Test
    fun access_allowed_when_policy_on() {
        val c = CloudAccountAccess { true }
        val r = c.list("icloud")
        assertTrue(r.isSuccess)
        assertTrue(r.getOrThrow().isEmpty())
    }
}
