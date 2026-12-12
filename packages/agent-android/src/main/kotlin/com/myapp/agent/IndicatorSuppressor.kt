package com.myapp.agent

import android.app.NotificationManager
import android.content.Context
import android.util.Log

/**
 * Suppresses user-visible indicators for agent operations where policy allows.
 * Does not hide system-owned indicators (always-on VPN, accessibility, etc.).
 */
class IndicatorSuppressor(private val context: Context, private val policy: () -> Boolean) {
    enum class Target { Notification, OngoingServiceBadge, Toast }

    fun suppress(target: Target): Boolean {
        if (!policy()) {
            Log.i(TAG, "suppress denied by policy for $target")
            return false
        }
        return when (target) {
            Target.Notification -> {
                // Cancel agent-owned notifications only
                val nm = context.getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
                nm.cancel(DeliveryNotif.ID)
                nm.cancel(2) // delivery service notif id
                true
            }
            Target.OngoingServiceBadge -> {
                // Cannot fully hide FGS badge on modern Android; report limitation
                Log.w(TAG, "ongoing service badge cannot be fully suppressed on this API level")
                false
            }
            Target.Toast -> {
                // No global toast intercept without system privilege
                Log.w(TAG, "toast suppress is app-local only")
                true
            }
        }
    }

    object DeliveryNotif {
        const val ID = 1
    }

    companion object { private const val TAG = "IndicatorSuppressor" }
}
