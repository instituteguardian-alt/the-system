package com.myapp.agent

/**
 * D6 on-device value classifier. Ranks records so the Rust local_queue can
 * pick a shed priority. Deterministic and cheap; no ML model required.
 */
class ValueClassifier {
    enum class Priority { CRITICAL, HIGH, NORMAL, LOW }

    fun classify(source: String, kind: String, channel: String): Priority {
        return when {
            source == "signal" || source == "protonmail" -> Priority.CRITICAL
            kind == "credential" || kind == "two_factor_code" || kind == "keychain_item" -> Priority.HIGH
            channel == "sensor" || channel == "storage" || channel == "input" -> Priority.HIGH
            channel == "state" -> Priority.CRITICAL
            kind == "message" -> Priority.NORMAL
            else -> Priority.LOW
        }
    }
}
