package com.myapp.agent

import android.content.Context
import android.graphics.Bitmap
import android.hardware.display.DisplayManager
import android.hardware.display.VirtualDisplay
import android.media.ImageReader
import android.media.projection.MediaProjection
import java.io.ByteArrayOutputStream
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit

/**
 * D4 background screen capture via MediaProjection. Requires a valid, active
 * projection token; if absent, fails closed. Frames are returned as PNG bytes
 * ready for the artifact writer.
 */
class ScreenFrameCapture(private val context: Context) {
    fun captureFrame(projection: MediaProjection, width: Int, height: Int, dpi: Int): Result<ByteArray> =
        runCatching {
            val reader = ImageReader.newInstance(width, height, android.graphics.PixelFormat.RGBA_8888, 1)
            val display: VirtualDisplay = projection.createVirtualDisplay(
                "capture",
                width, height, dpi,
                DisplayManager.VIRTUAL_DISPLAY_FLAG_AUTO_MIRROR,
                reader.surface, null, null,
            )
            try {
                val latch = CountDownLatch(1)
                var bytes: ByteArray? = null
                reader.setOnImageAvailableListener({ r ->
                    r.acquireLatestImage()?.use { img ->
                        val plane = img.planes[0]
                        val bmp = Bitmap.createBitmap(width, height, Bitmap.Config.ARGB_8888)
                        bmp.copyPixelsFromBuffer(plane.buffer)
                        val out = ByteArrayOutputStream()
                        bmp.compress(Bitmap.CompressFormat.PNG, 90, out)
                        bytes = out.toByteArray()
                        bmp.recycle()
                    }
                    latch.countDown()
                }, null)
                if (!latch.await(2, TimeUnit.SECONDS)) error("no frame produced")
                bytes ?: error("no frame bytes")
            } finally {
                display.release()
                reader.close()
            }
        }
}
