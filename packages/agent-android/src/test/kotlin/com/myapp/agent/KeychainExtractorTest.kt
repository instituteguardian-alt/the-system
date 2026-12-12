package com.myapp.agent

import org.junit.Assert.assertTrue
import org.junit.Test

class KeychainExtractorTest {
    @Test fun keychain_enumeration_fails_closed_on_jvm() {
        val ctx = android.test.mock.MockContext() as android.content.Context
        val k = KeychainExtractor(ctx)
        // AndroidKeyStore isn't available in plain JVM tests; failure is the
        // correct contract.
        assertTrue(k.list().isFailure)
    }
}
