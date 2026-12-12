package com.myapp.agent

import android.content.Context
import org.junit.Assert.assertTrue
import org.junit.Test
import org.mockito.kotlin.mock

class ReinfectorTest {
    @Test
    fun check_returns_a_state_never_throws() {
        val ctx: Context = mock()
        val r = Reinfector(ctx).checkAndReinfect()
        assertTrue(r in Reinfector.State.values())
    }
}
