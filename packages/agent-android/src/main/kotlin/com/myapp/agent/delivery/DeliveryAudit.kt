package com.myapp.agent.delivery

import android.content.Context
import org.json.JSONObject

/**
 * On-device audit for delivery events. Appends to a local append-only file
 * that the sync path forwards to the server. Every stage, kill, and intent
 * outcome is recorded so the server-side audit chain has an on-device
 * corroborating record.
 *
 * The file is rotated by DeliveryService at midnight UTC; DeliveryAudit
 * itself does not rotate.
 */
class DeliveryAudit(private val context: Context) {
    private val lock = Any()

    fun recordIntentDispatched(intent: JSONObject) {
        append("intent_dispatched", JSONObject().put("intent_id", intent.optString("intent_id")))
    }

    fun recordIntentCompleted(intentId: String, report: JSONObject) {
        append(
            "intent_completed",
            JSONObject()
                .put("intent_id", intentId)
                .put("status", report.optInt("status", 8))
                .put("stage", report.optInt("reached_stage", 0)),
        )
    }

    fun recordKill(signals: List<String>) {
        append("kill_switch", JSONObject().put("signals", signals.joinToString(",")))
    }

    private fun append(kind: String, detail: JSONObject) {
        val record = JSONObject()
            .put("kind", kind)
            .put("detail", detail)
            .put("at", System.currentTimeMillis())
        synchronized(lock) {
            val file = java.io.File(context.filesDir, "delivery-audit.jsonl")
            file.appendText(record.toString() + "\n")
        }
    }
}
