package com.myapp.agent.capabilities.c2

import com.myapp.agent.TelemetryEmitter
import java.util.UUID
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.Executors
import java.util.concurrent.Future
import java.util.concurrent.TimeUnit

/**
 * Phase 9 — Tasking executor.
 * Isolated worker so a hung task does not stall the beacon loop.
 * Tasks are enqueued only after audited Layer 6 control writes.
 */
data class Task(
    val taskId: String = UUID.randomUUID().toString(),
    val type: String,
    val payload: Map<String, Any?>,
    val priority: Int = 50,
    val deadlineMs: Long = System.currentTimeMillis() + 60_000,
    val sessionId: String,
)

data class TaskResult(
    val taskId: String,
    val ok: Boolean,
    val result: Map<String, Any?>,
    val failureReason: String? = null,
)

object TaskingExecutor {
    private val pool = Executors.newCachedThreadPool()
    private val inflight = ConcurrentHashMap<String, Future<*>>()
    private val results = ConcurrentHashMap<String, TaskResult>()

    fun enqueue(task: Task, handler: (Task) -> TaskResult): String {
        TelemetryEmitter.event(
            "c2.task.queued",
            mapOf("task_id" to task.taskId, "type" to task.type, "session_id" to task.sessionId)
        )
        val future = pool.submit {
            TelemetryEmitter.event(
                "c2.task.started",
                mapOf("task_id" to task.taskId, "type" to task.type)
            )
            val result = try {
                handler(task)
            } catch (e: Exception) {
                TaskResult(task.taskId, false, emptyMap(), e.javaClass.simpleName)
            }
            results[task.taskId] = result
            if (result.ok) {
                TelemetryEmitter.event(
                    "c2.task.completed",
                    mapOf("task_id" to task.taskId, "type" to task.type)
                )
            } else {
                TelemetryEmitter.event(
                    "c2.task.failed",
                    mapOf(
                        "task_id" to task.taskId,
                        "type" to task.type,
                        "reason" to (result.failureReason ?: "unknown")
                    )
                )
            }
            TelemetryEmitter.metric(
                "c2.task.health",
                if (result.ok) 1.0 else 0.0,
                mapOf("type" to task.type)
            )
            inflight.remove(task.taskId)
        }
        inflight[task.taskId] = future
        return task.taskId
    }

    fun cancel(taskId: String): Boolean {
        val f = inflight.remove(taskId) ?: return false
        return f.cancel(true)
    }

    fun result(taskId: String): TaskResult? = results[taskId]

    fun shutdown() {
        pool.shutdown()
        pool.awaitTermination(5, TimeUnit.SECONDS)
    }
}
