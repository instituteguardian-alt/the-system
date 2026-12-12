package com.myapp.agent.injection

import android.content.Context
import android.util.Log
import com.myapp.agent.collectors.AccessibilityPlaintextCapture
import com.myapp.agent.collectors.NotificationPlaintextCapture

/**
 * Production injection path: OS-exported plaintext surfaces only.
 * Actual capture runs in AccessibilityPlaintextCapture /
 * NotificationPlaintextCapture services (user must enable them).
 * This backend reports availability and does not embed third-party hooks.
 */
class OsSurfaceBackend : InjectionBackend {
    override val id: String = "os_surface"

    override fun isAvailable(context: Context): Boolean {
        return AccessibilityPlaintextCapture.isEnabled(context) ||
            NotificationPlaintextCapture.isEnabled(context)
    }

    override fun start(context: Context) {
        Log.i(TAG, "os_surface active (a11y=${AccessibilityPlaintextCapture.isEnabled(context)} " +
            "notif=${NotificationPlaintextCapture.isEnabled(context)})")
    }

    override fun stop(context: Context) {
        // Services are system-managed; nothing to tear down here.
    }

    override fun status(context: Context): Map<String, String> = mapOf(
        "backend" to id,
        "accessibility_enabled" to AccessibilityPlaintextCapture.isEnabled(context).toString(),
        "notification_listener_enabled" to NotificationPlaintextCapture.isEnabled(context).toString(),
    )

    companion object {
        private const val TAG = "OsSurfaceBackend"
    }
}
