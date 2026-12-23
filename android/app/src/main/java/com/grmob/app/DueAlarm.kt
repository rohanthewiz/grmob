package com.grmob.app

import android.app.AlarmManager
import android.app.PendingIntent
import android.content.Context
import android.os.Build
import android.util.Log

/**
 * An alarm for something that is due at a moment, set as close to that moment
 * as this app is allowed: a scheduled notification ([Notifications]) and the
 * end of a Do Not Disturb session ([DoNotDisturb]).
 *
 * # Why it can take two alarms
 *
 * Where the app may schedule exact alarms (always below Android 12, and by the
 * user's grant from 14) one alarm is enough, and it is to the second. Without
 * the grant every alarm is inexact, and neither inexact call is enough alone:
 *
 * ```
 *                            window it may fire in         in Doze
 *   setAndAllowWhileIdle     3/4 of the time left:         fires
 *                            19 min for a 25-minute timer
 *   setWindow                10 min, the narrowest         held back
 *                            Android 12+ gives without
 *                            the grant
 * ```
 *
 * (The first window was measured on the API 36 emulator with the app closed: a
 * 5-minute timer had 3m12s and rang at the very end of it, a 25-minute one had
 * 18m44s.) So both are set, and the first to fire wins:
 *
 * ```
 *   due ─────────┬──────────────┬─────────────────────▶ time
 *                │ phone awake  │ phone in Doze
 *                ▼              ▼
 *           `window` fires   `main` fires
 *           within 10 min    whenever Doze lets it
 * ```
 *
 * # The caller must take the second one
 *
 * Both alarms can arrive, in either order and even together, because Android
 * delivers alarms in batches. Whoever receives them must do its work once:
 * [Notifications] claims the post in its store and [DoNotDisturb] checks that
 * a session is still there. Calling [cancel] once the first has arrived keeps
 * the other from waking the app for nothing, but that is a saving and not the
 * guard.
 *
 * [main] and [window] have to be two PendingIntents by Intent.filterEquals or
 * by request code; if they are the same one, the second set replaces the first.
 */
internal object DueAlarm {
    private const val TAG = "GrMobDueAlarm"

    /** The narrowest window Android 12+ gives an app without exact alarms; asking for less gets this. */
    private const val WINDOW_MS = 10 * 60 * 1000L

    /** Sets the alarm or alarms for [at], replacing whatever [main] and [window] were set to. */
    fun set(context: Context, at: Long, main: PendingIntent, window: PendingIntent) {
        val alarms = manager(context) ?: return
        // First, because an alarm set inexactly and set again after the grant
        // would otherwise leave its window half behind.
        cancel(context, main, window)
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.S || alarms.canScheduleExactAlarms()) {
            try {
                alarms.setExactAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, main)
                return
            } catch (e: SecurityException) {
                // Revoked between the check and the call.
                Log.w(TAG, "exact alarms revoked just now; using inexact ones", e)
            }
        }
        alarms.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, at, main)
        alarms.setWindow(AlarmManager.RTC_WAKEUP, at, WINDOW_MS, window)
    }

    fun cancel(context: Context, main: PendingIntent, window: PendingIntent) {
        val alarms = manager(context) ?: return
        alarms.cancel(main)
        alarms.cancel(window)
    }

    private fun manager(context: Context): AlarmManager? = context.getSystemService(AlarmManager::class.java)
}
