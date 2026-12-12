package com.myapp.agent

import org.junit.Assert.assertTrue
import org.junit.Test

class LocalVaultStorageTest {
    @Test fun vault_construction_fails_closed_on_jvm() {
        val ctx = android.test.mock.MockContext() as android.content.Context
        // StrongBox / KeyStore not available in plain JVM; the constructor
        // must throw rather than silently create an in-memory vault.
        val threw = runCatching { LocalVaultStorage(ctx) }.isFailure
        assertTrue(threw)
    }
}
