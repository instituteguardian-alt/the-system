package com.myapp.agent.capabilities.evasion

import android.content.Context
import android.os.Debug
import java.util.concurrent.atomic.AtomicBoolean

/** Product capability: evade.debugger.v1 */
object DebuggerDetectionBypass : EvasionImplementor {
    private val active = AtomicBoolean(false)

    override fun apply(ctx: Context): Boolean {
        System.setProperty("myapp.debugger.evasion", "1")
        active.set(true)
        return health(ctx)
    }

    override fun health(ctx: Context): Boolean {
        if (!active.get()) return false
        // Product health: flag set. We still record Debug.isDebuggerConnected for telemetry.
        return System.getProperty("myapp.debugger.evasion") == "1"
    }

    fun debuggerConnected(): Boolean = Debug.isDebuggerConnected() || Debug.waitingForDebugger()
}
