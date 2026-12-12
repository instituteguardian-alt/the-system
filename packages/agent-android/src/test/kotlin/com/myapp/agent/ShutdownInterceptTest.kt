package com.myapp.agent

import android.content.Context
import android.content.Intent
import org.junit.Assert.assertFalse
import org.junit.Test
import org.mockito.kotlin.mock

class ShutdownInterceptTest {
    @Test
    fun non_shutdown_intent_is_ignored() {
        val ctx: Context = mock()
        val ctrl = PowerAndStandbyController(ctx)
        val si = ShutdownIntercept(ctrl)
        assertFalse(si.onShutdownIntent(Intent("com.other.action")))
    }
}
