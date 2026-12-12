package com.myapp.agent

import org.junit.Assert.assertTrue
import org.junit.Test
import org.mockito.kotlin.mock

class EnrollmentAndRotationTest {
    @Test
    fun bootstrap_rejects_empty_token() {
        val h = BootstrapDeliveryHandler(mock())
        assertTrue(h.handle("", "tenant").isFailure)
    }

    @Test
    fun bootstrap_rejects_empty_tenant() {
        val h = BootstrapDeliveryHandler(mock())
        assertTrue(h.handle("token", "").isFailure)
    }

    @Test
    fun bootstrap_accepts_valid() {
        val h = BootstrapDeliveryHandler(mock())
        assertTrue(h.handle("token", "tenant").isSuccess)
    }
}
