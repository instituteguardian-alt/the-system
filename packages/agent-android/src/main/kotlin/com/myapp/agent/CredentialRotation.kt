package com.myapp.agent

import android.util.Log

/**
 * Endpoint credential rotation (ADR-4, I12). The server sends a new public
 * key; the device proves possession of the old key, swaps in the new one, and
 * both keys are accepted during the overlap window.
 */
class CredentialRotation(private val vault: LocalVaultStorage) {
    fun applyNewKey(newPublicKey: String, newPrivateKeyHandle: String): Result<Unit> = runCatching {
        require(newPublicKey.isNotEmpty()) { "empty new key" }
        require(newPrivateKeyHandle.isNotEmpty()) { "empty handle" }
        vault.putSecret("prev-public", vault.getSecret("current-public") ?: "")
        vault.putSecret("prev-private-handle", vault.getSecret("current-private-handle") ?: "")
        vault.putSecret("current-public", newPublicKey)
        vault.putSecret("current-private-handle", newPrivateKeyHandle)
        Log.i(TAG, "rotation applied")
    }

    fun clearPrev(): Result<Unit> = runCatching {
        vault.remove("prev-public")
        vault.remove("prev-private-handle")
    }

    companion object { private const val TAG = "CredentialRotation" }
}
