package com.myapp.agent.capabilities.evasion

import android.content.Context
import com.myapp.agent.TraceHiding

/** Bridges evasion apply paths to existing TraceHiding scrubbers. */
object TraceHidingBridge {
    fun scrub(ctx: Context) {
        try {
            TraceHiding.scrubTransient(ctx)
        } catch (_: Exception) {
            // non-fatal
        }
    }
}
