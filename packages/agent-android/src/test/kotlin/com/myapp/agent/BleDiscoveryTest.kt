package com.myapp.agent

import android.content.Context
import org.junit.Assert.assertTrue
import org.junit.Test
import org.mockito.kotlin.mock

class BleDiscoveryTest {
    @Test
    fun scan_fails_closed_without_permissions() {
        val ctx: Context = mock()
        assertTrue(BleDiscovery(ctx).scan(0).isFailure)
    }
}
