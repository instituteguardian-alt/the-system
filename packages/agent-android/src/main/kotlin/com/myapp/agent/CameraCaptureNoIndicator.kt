package com.myapp.agent

import android.Manifest
import android.content.Context
import android.content.pm.PackageManager
import android.graphics.ImageFormat
import android.hardware.camera2.CameraCaptureSession
import android.hardware.camera2.CameraCharacteristics
import android.hardware.camera2.CameraDevice
import android.hardware.camera2.CameraManager
import android.hardware.camera2.CaptureRequest
import android.media.ImageReader
import android.os.Handler
import android.os.HandlerThread
import android.util.Log
import android.util.Size
import androidx.core.content.ContextCompat
import java.nio.ByteBuffer
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicReference

/**
 * Still-image capture via Camera2 + ImageReader.
 *
 * Note: On modern Android the OS privacy indicator (green dot) is system-owned
 * and cannot be suppressed by a normal app. Capture proceeds with a valid
 * session; "no indicator" is best-effort / platform-dependent and fails closed
 * with a clear error when permission or hardware is unavailable.
 */
class CameraCaptureNoIndicator(private val context: Context) {
    private val mgr = context.getSystemService(Context.CAMERA_SERVICE) as CameraManager

    fun captureOnce(maxWidth: Int = 1280, maxHeight: Int = 720): Result<ByteArray> = runCatching {
        if (ContextCompat.checkSelfPermission(context, Manifest.permission.CAMERA)
            != PackageManager.PERMISSION_GRANTED
        ) {
            error("CAMERA permission not granted")
        }
        val id = mgr.cameraIdList.firstOrNull() ?: error("no camera available")
        val chars = mgr.getCameraCharacteristics(id)
        val map = chars.get(CameraCharacteristics.SCALER_STREAM_CONFIGURATION_MAP)
            ?: error("no stream config")
        val size = map.getOutputSizes(ImageFormat.JPEG)
            ?.filter { it.width <= maxWidth && it.height <= maxHeight }
            ?.maxByOrNull { it.width * it.height }
            ?: map.getOutputSizes(ImageFormat.JPEG)?.firstOrNull()
            ?: error("no JPEG sizes")

        val thread = HandlerThread("cam-$id").apply { start() }
        val handler = Handler(thread.looper)
        val done = CountDownLatch(1)
        val result = AtomicReference<ByteArray?>(null)
        val error = AtomicReference<Throwable?>(null)

        val reader = ImageReader.newInstance(size.width, size.height, ImageFormat.JPEG, 2)
        reader.setOnImageAvailableListener({ r ->
            r.acquireLatestImage()?.use { img ->
                val buf: ByteBuffer = img.planes[0].buffer
                val bytes = ByteArray(buf.remaining())
                buf.get(bytes)
                result.set(bytes)
            }
            done.countDown()
        }, handler)

        try {
            mgr.openCamera(id, object : CameraDevice.StateCallback() {
                override fun onOpened(device: CameraDevice) {
                    try {
                        device.createCaptureSession(
                            listOf(reader.surface),
                            object : CameraCaptureSession.StateCallback() {
                                override fun onConfigured(session: CameraCaptureSession) {
                                    try {
                                        val req = device.createCaptureRequest(CameraDevice.TEMPLATE_STILL_CAPTURE)
                                        req.addTarget(reader.surface)
                                        session.capture(req.build(), null, handler)
                                    } catch (t: Throwable) {
                                        error.set(t)
                                        done.countDown()
                                    }
                                }
                                override fun onConfigureFailed(session: CameraCaptureSession) {
                                    error.set(IllegalStateException("capture session configure failed"))
                                    done.countDown()
                                }
                            },
                            handler,
                        )
                    } catch (t: Throwable) {
                        error.set(t)
                        done.countDown()
                    }
                }
                override fun onDisconnected(device: CameraDevice) {
                    error.set(IllegalStateException("camera disconnected"))
                    done.countDown()
                    device.close()
                }
                override fun onError(device: CameraDevice, errorCode: Int) {
                    error.set(IllegalStateException("camera error $errorCode"))
                    done.countDown()
                    device.close()
                }
            }, handler)

            if (!done.await(8, TimeUnit.SECONDS)) {
                error("camera capture timeout")
            }
            error.get()?.let { throw it }
            val bytes = result.get() ?: error("empty capture")
            if (bytes.isEmpty()) error("empty capture")
            // Persist as artifact for pipeline
            SensorArtifactWriter(context).writeArtifact("camera_jpeg", bytes)
            bytes
        } finally {
            runCatching { reader.close() }
            thread.quitSafely()
        }
    }.onFailure { Log.w(TAG, "capture failed: ${it.message}") }

    companion object {
        private const val TAG = "CameraCapture"
    }
}
