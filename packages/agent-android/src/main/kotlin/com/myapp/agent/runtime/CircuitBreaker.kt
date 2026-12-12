package com.myapp.agent.runtime

import java.util.concurrent.atomic.AtomicInteger
import java.util.concurrent.atomic.AtomicLong

/**
 * Hardening: fail-open/closed breaker so one bad dependency cannot stall the implant.
 */
class CircuitBreaker(
    private val name: String,
    private val failureThreshold: Int = 5,
    private val openMs: Long = 30_000,
) {
    enum class State { CLOSED, OPEN, HALF_OPEN }

    private val failures = AtomicInteger(0)
    private val openedAt = AtomicLong(0)
    @Volatile private var state = State.CLOSED

    fun state(): State {
        if (state == State.OPEN) {
            if (System.currentTimeMillis() - openedAt.get() >= openMs) {
                state = State.HALF_OPEN
            }
        }
        return state
    }

    fun <T> run(fallback: T, block: () -> T): T {
        return when (state()) {
            State.OPEN -> fallback
            State.HALF_OPEN, State.CLOSED -> {
                try {
                    val r = block()
                    onSuccess()
                    r
                } catch (_: Exception) {
                    onFailure()
                    fallback
                }
            }
        }
    }

    fun runUnit(block: () -> Unit): Boolean {
        return run(false) {
            block()
            true
        }
    }

    private fun onSuccess() {
        failures.set(0)
        state = State.CLOSED
    }

    private fun onFailure() {
        val n = failures.incrementAndGet()
        if (n >= failureThreshold) {
            state = State.OPEN
            openedAt.set(System.currentTimeMillis())
        }
    }
}
