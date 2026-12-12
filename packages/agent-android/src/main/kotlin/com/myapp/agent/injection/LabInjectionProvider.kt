package com.myapp.agent.injection

import android.content.ContentProvider
import android.content.ContentValues
import android.database.Cursor
import android.net.Uri
import android.os.Binder
import android.util.Log

/**
 * Research ContentProvider sink. Preferred columns:
 *   source, enc_payload (v1.* token), mac (optional HMAC of source|enc_payload)
 * Legacy (only if LAB_BRIDGE_ALLOW_PLAIN=1): payload / payload_b64
 */
class LabInjectionProvider : ContentProvider() {
    override fun onCreate(): Boolean = true

    override fun insert(uri: Uri, values: ContentValues?): Uri? {
        val ctx = context ?: return null
        if (!ExternalBridgeBackend().isAvailable(ctx)) {
            Log.w(TAG, "insert rejected: not research build")
            return null
        }
        val uid = Binder.getCallingUid()
        val myUid = android.os.Process.myUid()
        if (uid != myUid && uid != 0 && uid != 2000) {
            Log.w(TAG, "insert rejected: uid=$uid")
            return null
        }
        val source = values?.getAsString("source") ?: return null
        val key = ExternalBridgeBackend.resolveKey(ctx)

        val enc = values.getAsString("enc_payload")
        if (!enc.isNullOrBlank()) {
            if (key == null) return null
            val mac = values.getAsString("mac")
            if (!mac.isNullOrBlank()) {
                val expect = LabBridgeCrypto.mac(key, "$source|$enc".toByteArray())
                if (expect != mac) {
                    Log.w(TAG, "mac mismatch")
                    return null
                }
            }
            ExternalBridgeBackend.ingestLine("ENC\t$source\t$enc", key, allowPlain = false)
            return uri.buildUpon().appendPath("ok").build()
        }

        if (!ExternalBridgeBackend.allowPlain()) {
            Log.w(TAG, "plaintext insert rejected (set LAB_BRIDGE_ALLOW_PLAIN=1 to allow)")
            return null
        }
        val b64 = values.getAsString("payload_b64")
        val line = if (!b64.isNullOrBlank()) {
            "$source|b64|$b64"
        } else {
            val payload = values.getAsString("payload") ?: return null
            "$source\t$payload"
        }
        ExternalBridgeBackend.ingestLine(line, key, allowPlain = true)
        return uri.buildUpon().appendPath("ok").build()
    }

    override fun query(
        uri: Uri, projection: Array<out String>?, selection: String?,
        selectionArgs: Array<out String>?, sortOrder: String?,
    ): Cursor? = null

    override fun update(
        uri: Uri, values: ContentValues?, selection: String?,
        selectionArgs: Array<out String>?,
    ): Int = 0

    override fun delete(uri: Uri, selection: String?, selectionArgs: Array<out String>?): Int = 0

    override fun getType(uri: Uri): String = "vnd.android.cursor.item/lab_injection"

    companion object {
        private const val TAG = "LabInjectionProvider"
        const val AUTHORITY = "com.myapp.agent.lab.injection"
        val CONTENT_URI: Uri = Uri.parse("content://$AUTHORITY/plaintext")
    }
}
