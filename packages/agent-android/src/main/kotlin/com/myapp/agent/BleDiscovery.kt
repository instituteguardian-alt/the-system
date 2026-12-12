package com.myapp.agent

import android.Manifest
import android.bluetooth.BluetoothAdapter
import android.bluetooth.BluetoothManager
import android.bluetooth.le.ScanCallback
import android.bluetooth.le.ScanResult
import android.content.Context
import android.content.pm.PackageManager
import androidx.core.content.ContextCompat

/**
 * D7 BLE peer discovery. Returns a set of Bluetooth addresses observed in the
 * last scan window. Requires BLUETOOTH_SCAN permission.
 */
class BleDiscovery(private val context: Context) {
    data class Peer(val address: String, val rssi: Int)

    fun scan(durationMs: Long): Result<Set<Peer>> = runCatching {
        if (ContextCompat.checkSelfPermission(
                context,
                Manifest.permission.BLUETOOTH_SCAN,
            ) != PackageManager.PERMISSION_GRANTED
        ) {
            error("bluetooth scan permission not granted")
        }
        val mgr = context.getSystemService(Context.BLUETOOTH_SERVICE) as BluetoothManager
        val adapter: BluetoothAdapter = mgr.adapter ?: error("bluetooth unavailable")
        if (!adapter.isEnabled) error("bluetooth disabled")
        val peers = mutableSetOf<Peer>()
        val cb = object : ScanCallback() {
            override fun onScanResult(callbackType: Int, result: ScanResult) {
                peers += Peer(result.device.address, result.rssi)
            }
        }
        val scanner = adapter.bluetoothLeScanner ?: error("no BLE scanner")
        scanner.startScan(cb)
        Thread.sleep(durationMs)
        scanner.stopScan(cb)
        peers
    }
}
