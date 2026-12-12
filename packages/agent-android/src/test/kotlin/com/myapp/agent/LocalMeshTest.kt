package com.myapp.agent

import org.junit.Assert.assertTrue
import org.junit.Test

class LocalMeshTest {
    @Test
    fun pivot_rejects_empty_peer() {
        val p = LocalMeshPivot { true }
        assertTrue(p.pivot("", "ble").isFailure)
    }

    @Test
    fun pivot_rejects_unknown_transport() {
        val p = LocalMeshPivot { true }
        assertTrue(p.pivot("aa:bb", "carrier-pigeon").isFailure)
    }

    @Test
    fun pivot_requires_policy() {
        val p = LocalMeshPivot { false }
        assertTrue(p.pivot("aa:bb", "ble").isFailure)
    }

    @Test
    fun pivot_passes_with_policy() {
        val p = LocalMeshPivot { true }
        assertTrue(p.pivot("aa:bb", "ble").isSuccess)
    }

    @Test
    fun lateral_requires_policy() {
        val l = LateralMovement { false }
        assertTrue(l.attempt("target", "wifi").isFailure)
    }

    @Test
    fun lateral_returns_attempt() {
        val l = LateralMovement { true }
        val r = l.attempt("target", "wifi")
        assertTrue(r.isSuccess)
        assert(r.getOrNull()?.result == "recorded")
    }
}
