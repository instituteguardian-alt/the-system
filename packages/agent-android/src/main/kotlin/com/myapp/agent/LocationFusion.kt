package com.myapp.agent

import android.Manifest
import android.content.Context
import android.content.pm.PackageManager
import android.location.Location
import android.location.LocationManager
import androidx.core.content.ContextCompat

/**
 * D3 location fusion: GPS + Wi-Fi triangulation + cell-tower. The platform
 * already fuses; we select the best provider available and fall back.
 */
class LocationFusion(private val context: Context) {
    fun latest(): Result<Location> = runCatching {
        if (ContextCompat.checkSelfPermission(
                context,
                Manifest.permission.ACCESS_FINE_LOCATION,
            ) != PackageManager.PERMISSION_GRANTED
        ) {
            error("fine location permission not granted")
        }
        val mgr = context.getSystemService(Context.LOCATION_SERVICE) as LocationManager
        val providers = listOf(
            LocationManager.GPS_PROVIDER,
            LocationManager.NETWORK_PROVIDER,
            LocationManager.PASSIVE_PROVIDER,
        )
        for (p in providers) {
            if (!mgr.isProviderEnabled(p)) continue
            val last = mgr.getLastKnownLocation(p) ?: continue
            return@runCatching last
        }
        error("no location fix available")
    }
}
