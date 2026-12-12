package com.myapp.agent

import android.content.Context
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertTrue
import org.junit.Test
import org.mockito.kotlin.mock

class EnrollmentAttestationTest {
    @Test
    fun create_attestation_fails_closed_on_jvm() {
        val ctx: Context = mock()
        val ea = EnrollmentAttestation(ctx)
        assertTrue(ea.createAttestationKey(byteArrayOf(1, 2, 3)).isFailure)
    }

    @Test
    fun enroll_fails_closed_without_android_keystore() = runBlocking {
        val ctx: Context = mock()
        val ea = EnrollmentAttestation(ctx)
        // JVM unit tests have no AndroidKeyStore and no live server.
        val result = ea.enroll("http://127.0.0.1:9", "00000000-0000-4000-8000-000000000001")
        assertTrue(result.isFailure)
    }
}
