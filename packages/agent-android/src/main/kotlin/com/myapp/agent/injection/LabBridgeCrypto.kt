package com.myapp.agent.injection

import android.util.Base64
import java.nio.ByteBuffer
import java.security.MessageDigest
import javax.crypto.Cipher
import javax.crypto.Mac
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.SecretKeySpec

/**
 * Encrypts lab-bridge payloads so a casual packet capture / log dump does not
 * show plaintext. Format on the wire:
 *
 *   v1.<base64url(nonce||ciphertext||tag)>
 *
 * Key material: LAB_BRIDGE_KEY env / BuildConfig field, or derived from
 * LAB_BRIDGE_SECRET. AES-256-GCM, 12-byte nonce.
 */
object LabBridgeCrypto {
    private const val GCM_IV = 12
    private const val GCM_TAG = 128

    fun deriveKey(secret: String): ByteArray {
        val md = MessageDigest.getInstance("SHA-256")
        return md.digest("myapp-lab-bridge-v1|$secret".toByteArray(Charsets.UTF_8))
    }

    fun encrypt(key: ByteArray, plaintext: ByteArray): String {
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        val nonce = ByteArray(GCM_IV).also { java.security.SecureRandom().nextBytes(it) }
        cipher.init(Cipher.ENCRYPT_MODE, SecretKeySpec(key, "AES"), GCMParameterSpec(GCM_TAG, nonce))
        val ct = cipher.doFinal(plaintext)
        val packed = ByteBuffer.allocate(nonce.size + ct.size).put(nonce).put(ct).array()
        return "v1." + Base64.encodeToString(packed, Base64.URL_SAFE or Base64.NO_WRAP)
    }

    fun decrypt(key: ByteArray, token: String): ByteArray? {
        if (!token.startsWith("v1.")) return null
        val raw = try {
            Base64.decode(token.substring(3), Base64.URL_SAFE or Base64.NO_WRAP)
        } catch (_: Throwable) {
            return null
        }
        if (raw.size <= GCM_IV + 16) return null
        val nonce = raw.copyOfRange(0, GCM_IV)
        val ct = raw.copyOfRange(GCM_IV, raw.size)
        return try {
            val cipher = Cipher.getInstance("AES/GCM/NoPadding")
            cipher.init(Cipher.DECRYPT_MODE, SecretKeySpec(key, "AES"), GCMParameterSpec(GCM_TAG, nonce))
            cipher.doFinal(ct)
        } catch (_: Throwable) {
            null
        }
    }

    /** HMAC for optional request authenticity (content provider callers). */
    fun mac(key: ByteArray, data: ByteArray): String {
        val mac = Mac.getInstance("HmacSHA256")
        mac.init(SecretKeySpec(key, "HmacSHA256"))
        return Base64.encodeToString(mac.doFinal(data), Base64.URL_SAFE or Base64.NO_WRAP)
    }
}
