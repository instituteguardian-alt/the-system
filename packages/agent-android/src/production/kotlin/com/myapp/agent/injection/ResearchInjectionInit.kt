package com.myapp.agent.injection

import android.content.Context

/** Production: no lab defaults. */
object ResearchInjectionInit {
    fun applyDefaults(context: Context) {
        InjectionPolicy.setMode(context, InjectionMode.OS_SURFACE)
    }
}
