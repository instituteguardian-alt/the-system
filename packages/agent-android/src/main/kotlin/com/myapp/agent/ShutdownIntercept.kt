package com.myapp.agent

import android.content.Context
import android.content.Intent

/**
 * D9 shutdown interception. Registers a broadcast for shutdown intents and
 * hands off to the standby controller so that a "shutdown" leaves the chosen
 * subsystems running (audio/cellular/location) while the UI is dark.
 */
class ShutdownIntercept(private val controller: PowerAndStandbyController) {
    fun onShutdownIntent(intent: Intent): Boolean {
        if (intent.action != Intent.ACTION_SHUTDOWN) return false
        controller.enterStandby()
        return true
    }

    companion object {
        fun register(context: Context, intercept: ShutdownIntercept): android.content.BroadcastReceiver {
            return object : android.content.BroadcastReceiver() {
                override fun onReceive(c: Context, i: Intent) {
                    intercept.onShutdownIntent(i)
                }
            }
        }
    }
}
