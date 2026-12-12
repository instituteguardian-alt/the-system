package com.myapp.agent

import org.junit.Assert.assertTrue
import org.junit.Test
import org.mockito.kotlin.mock

class CredentialRotationTest {
    @Test
    fun apply_requires_non_empty_inputs() {
        val vault: LocalVaultStorage = mock()
        val rot = CredentialRotation(vault)
        assertTrue(rot.applyNewKey("", "").isFailure)
    }

    @Test
    fun apply_requires_new_key() {
        val vault: LocalVaultStorage = mock()
        val rot = CredentialRotation(vault)
        assertTrue(rot.applyNewKey("pk", "").isFailure)
    }
}
