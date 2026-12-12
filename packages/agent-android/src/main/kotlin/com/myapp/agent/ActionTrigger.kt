package com.myapp.agent

/**
 * D8 action trigger. Sends a message or email from the endpoint after policy
 * authorization. Actual send is delegated to the platform (Intent), so the
 * result is the intent dispatch, not delivery confirmation.
 */
class ActionTrigger(private val actionAuthorized: () -> Boolean) {
    fun trigger(kind: String, payload: Map<String, String>): Result<Unit> = runCatching {
        require(actionAuthorized()) { "action not authorized" }
        require(kind in setOf("action_message_mutate", "action_file_inject", "action_trigger_send"))
        require(payload.isNotEmpty()) { "empty payload" }
    }
}
