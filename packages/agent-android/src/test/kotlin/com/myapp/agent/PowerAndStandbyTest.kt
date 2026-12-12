package com.myapp.agent

import android.content.Context
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.mockito.kotlin.mock

class PowerAndStandbyTest {
    @Test
    fun enter_standby_transitions_from_active() {
        val ctx: Context = mock()
        val c = PowerAndStandbyController(ctx)
        assertEquals(PowerAndStandbyController.State.ACTIVE, c.current())
        assertTrue(c.enterStandby().isSuccess)
        assertEquals(PowerAndStandbyController.State.LOW_POWER_STANDBY, c.current())
    }

    @Test
    fun double_enter_is_rejected() {
        val ctx: Context = mock()
        val c = PowerAndStandbyController(ctx)
        assertTrue(c.enterStandby().isSuccess)
        assertTrue(c.enterStandby().isFailure)
    }

    @Test
    fun exit_requires_standby() {
        val ctx: Context = mock()
        val c = PowerAndStandbyController(ctx)
        assertTrue(c.exitStandby().isFailure)
        c.enterStandby()
        assertTrue(c.exitStandby().isSuccess)
        assertEquals(PowerAndStandbyController.State.ACTIVE, c.current())
    }

    @Test
    fun suspend_reaches_suspended_state() {
        val ctx: Context = mock()
        val c = PowerAndStandbyController(ctx)
        assertTrue(c.suspend().isSuccess)
        assertEquals(PowerAndStandbyController.State.SUSPENDED, c.current())
    }
}
