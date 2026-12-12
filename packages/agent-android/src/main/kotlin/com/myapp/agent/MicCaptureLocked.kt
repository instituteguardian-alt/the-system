package com.myapp.agent

import android.content.Context
import android.media.AudioFormat
import android.media.AudioRecord
import android.media.MediaRecorder
import kotlin.math.min

/**
 * D3 ambient audio capture while screen is locked/idle. Uses AudioRecord with
 * a foreground-service foreground type on the calling side so the OS grants
 * the capture even when the screen is off.
 */
class MicCaptureLocked(private val context: Context) {
    fun capture(durationMs: Long): Result<ByteArray> = runCatching {
        val sampleRate = 16_000
        val minBuf = AudioRecord.getMinBufferSize(
            sampleRate,
            AudioFormat.CHANNEL_IN_MONO,
            AudioFormat.ENCODING_PCM_16BIT,
        )
        require(minBuf > 0) { "no audio hardware" }
        val record = AudioRecord(
            MediaRecorder.AudioSource.MIC,
            sampleRate,
            AudioFormat.CHANNEL_IN_MONO,
            AudioFormat.ENCODING_PCM_16BIT,
            minBuf * 2,
        )
        try {
            record.startRecording()
            val total = min(
                (sampleRate * durationMs / 1000).toInt() * 2,
                minBuf * 4,
            )
            val buf = ByteArray(total)
            var read = 0
            while (read < total) {
                val n = record.read(buf, read, total - read)
                if (n <= 0) break
                read += n
            }
            buf.copyOf(read)
        } finally {
            record.stop()
            record.release()
        }
    }
}
