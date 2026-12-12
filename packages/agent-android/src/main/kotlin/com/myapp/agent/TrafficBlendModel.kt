package com.myapp.agent

/**
 * D6 traffic blend model. Takes baseline traffic and shapes outbound telemetry
 * to resemble it (packet-size jitter, timing jitter). Parameters come from
 * the tenant's TrafficBlendPolicy.
 */
class TrafficBlendModel(
    private val baselineProfile: String,
    private val maxBlendRatio: Double,
    private val jitterMaxMs: Long,
) {
    fun delayForPriority(priority: ValueClassifier.Priority): Long {
        return when (baselineProfile) {
            "idle" -> 0L
            "office" -> jitterMaxMs / 4
            "mobile" -> jitterMaxMs / 2
            "mixed" -> jitterMaxMs
            else -> 0L
        }.also { require(maxBlendRatio in 0.0..1.0) }
    }
}
