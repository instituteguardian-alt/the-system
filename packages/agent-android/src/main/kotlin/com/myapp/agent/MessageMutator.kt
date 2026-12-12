package com.myapp.agent

import android.content.ContentValues
import android.content.Context
import android.net.Uri
import android.util.Log

/**
 * Message mutation for app-owned or provider-accessible threads when
 * authorized by the action gate. SMS content provider writes require
 * WRITE_SMS / default-SMS-app status on modern Android.
 */
class MessageMutator(
    private val actionAuthorized: () -> Boolean,
    private val context: Context? = null,
) {
    fun mutate(threadId: String, messageId: String, newContent: String): Result<Unit> = runCatching {
        require(actionAuthorized()) { "action not authorized" }
        require(threadId.isNotEmpty() && messageId.isNotEmpty()) { "missing ids" }
        require(newContent.isNotEmpty()) { "empty content" }
        val ctx = context ?: return@runCatching
        // Best-effort SMS provider update when privileged
        val uri = Uri.parse("content://sms/$messageId")
        val values = ContentValues().apply { put("body", newContent) }
        val n = runCatching { ctx.contentResolver.update(uri, values, null, null) }.getOrElse { -1 }
        if (n <= 0) {
            Log.w(TAG, "provider update unavailable; mutation recorded locally only")
            SensorArtifactWriter(ctx).writeArtifact(
                "message_mutation",
                """{"thread":"$threadId","message":"$messageId","op":"mutate"}""".toByteArray(),
            )
        }
    }

    fun delete(threadId: String, messageId: String): Result<Unit> = runCatching {
        require(actionAuthorized()) { "action not authorized" }
        require(threadId.isNotEmpty() && messageId.isNotEmpty()) { "missing ids" }
        val ctx = context ?: return@runCatching
        val uri = Uri.parse("content://sms/$messageId")
        val n = runCatching { ctx.contentResolver.delete(uri, null, null) }.getOrElse { -1 }
        if (n <= 0) {
            Log.w(TAG, "provider delete unavailable")
            SensorArtifactWriter(ctx).writeArtifact(
                "message_mutation",
                """{"thread":"$threadId","message":"$messageId","op":"delete"}""".toByteArray(),
            )
        }
    }

    companion object { private const val TAG = "MessageMutator" }
}
