package com.myapp.agent

/**
 * Pre-encryption / post-decryption capture point (D2).
 *
 * Messaging apps produce plaintext only briefly, at the boundary between the
 * network ciphertext and the UI. This hook models that boundary so a caller
 * can register a listener that sees the plaintext just before it is delivered
 * to the app's render path.
 */
object DecryptionBoundaryHook {
    fun interface Listener {
        fun onPlaintext(source: String, body: ByteArray)
    }

    private val listeners = mutableListOf<Listener>()

    @Synchronized
    fun register(listener: Listener) { listeners += listener }

    @Synchronized
    fun unregister(listener: Listener) { listeners -= listener }

    fun dispatch(source: String, body: ByteArray) {
        val snapshot = synchronized(this) { listeners.toList() }
        for (l in snapshot) l.onPlaintext(source, body)
    }
}
