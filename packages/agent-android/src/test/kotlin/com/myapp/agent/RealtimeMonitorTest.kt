package com.myapp.agent

import android.content.Context
import org.json.JSONObject
import org.junit.Assert.assertTrue
import org.junit.Test
import org.mockito.kotlin.mock

class RealtimeMonitorTest {
    @Test
    fun start_stop_do_not_throw() {
        val ctx: Context = mock()
        val m = RealtimeMonitor(ctx)
        m.start(RealtimeMonitor.Config(RealtimeMonitor.Mode.RealTime))
        m.stop()
        assertTrue(true)
    }

    @Test
    fun enqueue_before_start_does_not_throw() {
        val ctx: Context = mock()
        val m = RealtimeMonitor(ctx)
        m.enqueue(JSONObject().put("k", "v"))
        assertTrue(true)
    }

    @Test
    fun interval_mode_starts() {
        val ctx: Context = mock()
        val m = RealtimeMonitor(ctx)
        m.start(RealtimeMonitor.Config(RealtimeMonitor.Mode.Interval, intervalSecs = 1))
        m.stop()
        assertTrue(true)
    }
}
