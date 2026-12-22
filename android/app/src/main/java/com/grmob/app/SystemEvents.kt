package com.grmob.app

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.util.Log
import android.widget.Toast
import com.grmob.runtime.GrMobBridge
import com.grmob.runtime.GrMobRuntime
import org.json.JSONObject

/**
 * The Android half of grmob's system-event channel: the app→host events that
 * are deliberately not part of the view tree, because what they reach is the
 * platform itself rather than anything the reconciler could diff.
 *
 *   core.ShowToast  ──▶ "toast"     ──▶ android.widget.Toast
 *   core.OpenURL    ──▶ "open_url"  ──▶ Intent(ACTION_VIEW)
 *   core.Audio*     ──▶ "audio"     ──▶ AudioPlayer (Media3, in GrMobAudioService)
 *   core.StartHeading ▶ "sensor"    ──▶ HeadingSensor (SensorManager)
 *   core.StartLocation ▶ "sensor"   ──▶ LocationSensor (LocationManager)
 *   permission.Check  ▶ "permission"──▶ Permissions (runtime permissions)
 *   core.*Clipboard ──▶ "clipboard" ──▶ Clipboard (ClipboardManager)
 *   core.Share      ──▶ "share"     ──▶ Share (ACTION_SEND chooser)
 *   core.TakePhoto  ──▶ "photo"     ──▶ PhotoCapture (ACTION_IMAGE_CAPTURE)
 *   core.Haptic     ──▶ "haptic"    ──▶ Haptics (Vibrator)
 *   core.*Notification ▶ "notification" ▶ Notifications (NotificationCompat)
 *   core.*DoNotDisturb ▶ "do_not_disturb" ▶ DoNotDisturb (AutomaticZenRule)
 *   keystore.*      ──▶ "keystore"  ──▶ Keystore (AndroidKeyStore + SharedPreferences)
 *
 * Before this existed the events were emitted into a nil Go handler and
 * vanished on both natives — only the WASM host had a sink — so an app
 * calling ShowToast worked in the browser preview and silently did nothing on
 * a phone.
 *
 * Unknown event names are dropped, matching the contract every other host
 * applies: a newer app on an older shell degrades to silence rather than to a
 * crash.
 */
object SystemEvents {
    private const val TAG = "GrMobSystemEvents"

    /**
     * Wires Go's event stream to this process's UI. Once per process, from
     * GrMobProcess, which also owns the runtime: nothing here holds an
     * Activity, so nothing here needs redoing when one is recreated.
     *
     * Call before [GrMobRuntime.start] so an event emitted during the very
     * first render pass has somewhere to land.
     *
     * @param runtime the audio player reports its status back through
     *   [GrMobRuntime.hostEvent], which is the host→app return channel for
     *   events that answer no callback ID (see mobile/hostevents.go).
     * @param context any Context; only its application context is retained,
     *   so an Activity passed here is not leaked past its own lifetime. The
     *   consequence is that [Intent.FLAG_ACTIVITY_NEW_TASK] is mandatory
     *   below — an application context has no task of its own to launch into.
     */
    fun attach(context: Context, bridge: GrMobBridge, runtime: GrMobRuntime) {
        val appContext = context.applicationContext
        AudioPlayer.attach(appContext, runtime::hostEvent)
        HeadingSensor.attach(appContext, runtime::hostEvent)
        LocationSensor.attach(appContext, runtime::hostEvent)
        Clipboard.attach(appContext, runtime::hostEvent)
        Share.attach(appContext, runtime::hostEvent)
        Keystore.attach(appContext, runtime::hostEvent)
        Haptics.attach(appContext)
        // Creates the notification channel. The tap comes back through
        // MainActivity, which is the component the notification launches.
        Notifications.attach(appContext, runtime::hostEvent)
        // Picks up a session a previous process left, and ends it if its time
        // has passed. After Notifications only by convention; each keeps its
        // own store.
        DoNotDisturb.attach(appContext)
        // The callback runs on the Go goroutine that emitted the event. Both
        // actions below touch the UI (a Toast must be shown from a Looper
        // thread; startActivity from an arbitrary thread is unreliable), so
        // every event goes to the main thread, and through the same FIFO as
        // the patches: GrMobRuntime.inOrder runs it after every payload Go
        // sent before it has been applied. Patches now pass through a decode
        // thread on their way, and a direct main-thread post would overtake
        // them; through the funnel, a toast emitted before a navigation still
        // appears first, and one emitted after it still appears after.
        bridge.setSystemEventListener { name, payload ->
            runtime.inOrder { dispatch(appContext, name, payload) }
        }
    }

    private fun dispatch(context: Context, name: String, payload: String) {
        val data = try {
            JSONObject(payload)
        } catch (e: org.json.JSONException) {
            Log.w(TAG, "malformed payload for system event '$name'", e)
            return
        }
        when (name) {
            "toast" -> showToast(context, data)
            "open_url" -> openUrl(context, data)
            "audio" -> AudioPlayer.handle(data)
            // Sensors carry their own "kind", so one event name covers both of
            // them here. Each object answers for its own kind and drops the
            // rest, which is why this is two calls rather than a switch on the
            // kind: the dispatch stays one line per sensor, and a third sensor
            // is one more line rather than a second place that has to know the
            // vocabulary.
            "sensor" -> {
                HeadingSensor.handle(data)
                LocationSensor.handle(data)
            }
            // Authorization, which unlike the four above has an answer: each
            // command is replied to over the host-event channel. Attached from
            // MainActivity rather than here, because a runtime permission
            // needs the Activity this object deliberately does not keep — see
            // Permissions.kt.
            "permission" -> Permissions.handle(data)
            // Write is fire-and-forget; a read is answered over the host-event
            // channel with the id it carried (core/clipboard.go).
            "clipboard" -> Clipboard.handle(data)
            // The system share sheet; answered over the host-event channel
            // with the id it carried, ok when the chooser started
            // (core/share.go).
            "share" -> Share.handle(data)
            // The system camera app; answered over the host-event channel
            // with the id it carried (core/photo.go). Attached from
            // MainActivity, like Permissions, because launching the camera
            // and reading its result need the Activity.
            "photo" -> PhotoCapture.handle(data)
            // Save, get or delete one secret; every command is answered over
            // the host-event channel with the id it carried, from Keystore's
            // own worker thread (keystore/keystore.go).
            "keystore" -> Keystore.handle(data)
            // Fire-and-forget, one named effect (core/haptics.go).
            "haptic" -> Haptics.handle(data)
            // Post or cancel; a tap comes back through MainActivity, the
            // component a notification's PendingIntent launches.
            "notification" -> Notifications.handle(data)
            // Start or stop; nothing is answered, since whether it can work is
            // permission.DoNotDisturb's question (core/donotdisturb.go).
            "do_not_disturb" -> DoNotDisturb.handle(data)
        }
    }

    private fun showToast(context: Context, data: JSONObject) {
        val message = data.optString("message")
        if (message.isEmpty()) return
        // Go sends milliseconds; Android offers two fixed buckets and honors
        // nothing in between (a custom duration has been ignored since API
        // 30). 3000ms is the midpoint between SHORT's ~2s and LONG's ~3.5s,
        // so the default 2000 lands on SHORT and an app that deliberately
        // asked for longer gets LONG.
        val duration = if (data.optInt("duration", 2000) > 3000) {
            Toast.LENGTH_LONG
        } else {
            Toast.LENGTH_SHORT
        }
        // A styled toast's "style" key is ignored: since API 30 the platform
        // owns the toast's appearance and setView is a no-op. Honoring it
        // would mean drawing our own overlay, which is a view-tree feature
        // and belongs in the renderer, not here.
        Toast.makeText(context, message, duration).show()
    }

    private fun openUrl(context: Context, data: JSONObject) {
        val url = data.optString("url")
        if (url.isEmpty()) return
        val intent = Intent(Intent.ACTION_VIEW, Uri.parse(url))
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        try {
            context.startActivity(intent)
        } catch (e: ActivityNotFoundException) {
            // No app claims the scheme — a `tel:` link on a tablet with no
            // dialer, or a device with no browser. Logged and swallowed:
            // core.OpenURL is fire-and-forget by contract and a system event
            // has no return channel, so there is nothing to report back to Go.
            Log.w(TAG, "no activity can open $url", e)
        }
    }
}
