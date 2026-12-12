package com.myapp.agent.injection

import android.content.Context

/** Research flavor: default mode to OS_SURFACE_PLUS_LAB if unset. */
object ResearchInjectionInit {
    fun applyDefaults(context: Context) {
        val prefs = context.getSharedPreferences("injection", Context.MODE_PRIVATE)
        if (!prefs.contains("mode")) {
            InjectionPolicy.setMode(context, InjectionMode.OS_SURFACE_PLUS_LAB)
        }
    }
}
