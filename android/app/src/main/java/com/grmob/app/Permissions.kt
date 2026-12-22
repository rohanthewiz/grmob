package com.grmob.app

import android.Manifest
import android.app.AlarmManager
import android.content.Context
import android.content.Intent
import android.content.SharedPreferences
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.provider.Settings
import android.util.Log
import androidx.activity.ComponentActivity
import androidx.activity.result.ActivityResultLauncher
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.app.NotificationManagerCompat
import androidx.core.content.ContextCompat
import org.json.JSONObject

/**
 * The Android half of Go's permission package.
 *
 *   permission.Check   ──▶ "permission" {command:"check",   kind:…} ──▶ here
 *   permission.Request ──▶ "permission" {command:"request", kind:…} ──▶ here
 *   permission.Current ◀── "permission" host event ◀── here
 *                       └──▶ LocationSensor.permissionAnswer  (see [send])
 *
 * That second arrow is this process talking to itself. It is there because one
 * sensor here cannot hear the platform: LocationManager has no
 * authorization-change callback, so a location start the permission refused
 * learns it was granted from [send] or not at all. See [send].
 *
 * # Why this one needs the Activity when nothing else here does
 *
 * SystemEvents keeps only an application context, deliberately, so an Activity
 * handed to it is not leaked past its own lifetime. A runtime permission
 * cannot be requested that way: `registerForActivityResult` is an Activity API
 * and the registration has to happen before the Activity is STARTED, which
 * means during onCreate and nowhere else. So MainActivity attaches this
 * directly and the launcher is built there and then.
 *
 * The Activity is held as a plain reference, which is safe here for the reason
 * it usually is not: this is a single-Activity app whose Activity is recreated
 * on rotation, [attach] replaces the reference each time onCreate runs, and
 * [detach] drops it in onDestroy, so a destroyed Activity is neither kept for
 * the process's life nor asked to launch a dialog. A multi-Activity shell would
 * want a weak reference and a null check on every use.
 *
 * # The state Android does not have
 *
 * `checkSelfPermission` answers GRANTED or DENIED and nothing else, so the
 * three states Go's Status carries have to be reconstructed:
 *
 *     GRANTED                                        -> granted
 *     DENIED + shouldShowRequestPermissionRationale   -> denied  (asked, refused)
 *     DENIED + no rationale + we have asked before    -> denied  (refused for good)
 *     DENIED + no rationale + we have never asked     -> prompt
 *
 * The middle two are the same word on purpose. They differ in whether a
 * further request will show anything, and the platform will not say which —
 * `shouldShowRequestPermissionRationale` is false both for "never asked" and
 * for "don't ask again", which is the ambiguity the third column resolves.
 * Answering "prompt" for a permanently refused permission would put a screen
 * into a loop offering a button that does nothing, so the tie is broken
 * towards denied and the only thing tracked is whether this install has ever
 * asked.
 *
 * # The flag is on disk, and why that changed
 *
 * That flag used to be in memory only, on the argument that a framework shell
 * should not write to disk unasked. The cost was a real one and it was paid on
 * every cold start: a permanently refused permission read as "prompt" until
 * the next request proved otherwise, so the first thing the user saw was a
 * button offering to ask, and pressing it did nothing at all. One dead press
 * per launch, forever.
 *
 * It is in [SharedPreferences] now. What tipped it: the fact being remembered
 * is not the app's, it is the *platform's* — "has this install ever asked for
 * X" is bookkeeping Android itself keeps and simply will not answer — and a
 * quirk of one platform belongs in the one file that knows about it rather
 * than in every app built on top. The write is a string set in the app's own
 * private preferences, it happens on the request path only (never on a check,
 * which is the path a render pass takes), and it goes away with the app's data
 * like every other thing here.
 *
 * # Auto-reset, which is why a denied request still launches
 *
 * Persisting the flag introduces a failure the in-memory version could not
 * have: Android 11+ revokes permissions for apps the user has not opened in
 * months and *resets* the don't-ask-again state with them. The flag on disk
 * still says "asked", so [status] answers "denied" while the truth is that a
 * request would show the dialog again — and a request path that short-circuits
 * on "denied" would lock the user out of a permission the system had just
 * handed back.
 *
 * So [request] short-circuits on "granted" and "unavailable" only, and lets
 * the launcher decide the rest. That is safe because
 * `registerForActivityResult` always delivers a result: a permanently refused
 * permission comes straight back as DENIED with nothing on screen, which is
 * one no-op round trip and the same answer as before, while an auto-reset one
 * shows the dialog and can be granted.
 *
 * # The manifest is the other half
 *
 * A permission not declared in AndroidManifest.xml is never granted and never
 * prompts — `requestPermissions` returns DENIED immediately, with nothing on
 * screen. That is [PERMISSIONS]'s reason for existing as a table here: a kind
 * whose manifest entry is missing is reported "unavailable" rather than
 * "denied", because it is a build-time fact the user cannot fix in Settings.
 */
object Permissions {
    private const val TAG = "GrMobPermissions"

    /**
     * Go's Permission constants, mapped to the Android permission strings each
     * one asks for. A kind with an empty array is one this platform has no
     * runtime permission for.
     *
     * Storage is the API-level-dependent one. Android 13 split the old
     * READ_EXTERNAL_STORAGE into per-media-type permissions and stopped
     * granting the old one at all, so asking for the wrong one on the wrong
     * release is an immediate silent denial.
     *
     * Location asks for the coarse permission alone. Go has one Location
     * constant that means the narrower thing on every platform (see its doc),
     * and requesting ACCESS_FINE_LOCATION additionally would show the
     * precise/approximate chooser for a promise the API did not make.
     */
    private val PERMISSIONS: Map<String, Array<String>> = mapOf(
        "camera" to arrayOf(Manifest.permission.CAMERA),
        "microphone" to arrayOf(Manifest.permission.RECORD_AUDIO),
        "location" to arrayOf(Manifest.permission.ACCESS_COARSE_LOCATION),
        "storage" to if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            arrayOf(Manifest.permission.READ_MEDIA_IMAGES)
        } else {
            @Suppress("DEPRECATION")
            arrayOf(Manifest.permission.READ_EXTERNAL_STORAGE)
        },
        // Empty below 13 on purpose: there is no runtime permission to ask
        // for, and status() reads the app's notification switch instead of
        // treating the empty array as "unavailable" — see [status].
        "notifications" to if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            arrayOf(Manifest.permission.POST_NOTIFICATIONS)
        } else {
            emptyArray()
        },
        // Empty on every release: "Alarms & reminders" is a special app
        // access, granted on a Settings page rather than through
        // requestPermissions, so there is no runtime permission to launch.
        // status() and request() answer it by their own arm — see
        // [exactAlarmStatus].
        "exact_alarms" to emptyArray(),
        // Empty for the same reason: USE_FULL_SCREEN_INTENT is a normal
        // permission below 14 and a special app access from 14, never a
        // dialog. Answered by [alarmStatus].
        "alarms" to emptyArray(),
        // And again: Do Not Disturb access is a Settings switch on every
        // release. Answered by DoNotDisturb.accessStatus.
        "do_not_disturb" to emptyArray(),
    )

    private var activity: ComponentActivity? = null

    /**
     * The application context, for the answers that are properties of the
     * app rather than of an Activity (see [recheckExactAlarms]). Set by
     * [attach] with the Activity, and never released: the application
     * context lives as long as the process.
     */
    private var appContext: Context? = null
    private var launcher: ActivityResultLauncher<Array<String>>? = null
    private var report: ((String, String) -> Unit)? = null

    /** The Go kind whose request is in flight, or null. */
    private var pending: String? = null

    /**
     * The preferences file the asked-before flag lives in, and the key inside
     * it. Its own file rather than the default one, so an app that keeps its
     * own preferences beside this cannot collide with the key and cannot have
     * its own file cleared by something here.
     */
    private const val PREFS_NAME = "grmob-permissions"
    private const val ASKED_KEY = "asked"

    /** Kinds this install has already requested at least once; see the class doc. */
    private val asked = mutableSetOf<String>()

    /** Where [asked] is persisted. Null until [attach] runs. */
    private var prefs: SharedPreferences? = null

    /**
     * Wires this to the Activity that can show a permission dialog.
     *
     * Must be called from [ComponentActivity.onCreate] — `registerForActivityResult`
     * throws if the Activity is already STARTED — and is called again on every
     * recreation, which replaces both the Activity and its launcher. A
     * request that was in flight across a rotation is answered by the new
     * launcher, because the result is delivered to whichever registration is
     * live under the same key.
     */
    fun attach(host: ComponentActivity, report: (String, String) -> Unit) {
        activity = host
        appContext = host.applicationContext
        this.report = report
        loadAsked(host)
        launcher = host.registerForActivityResult(
            ActivityResultContracts.RequestMultiplePermissions(),
        ) { granted ->
            val kind = pending ?: return@registerForActivityResult
            pending = null
            // RequestMultiplePermissions answers per permission. Every kind
            // here asks for exactly one today, and `all` is what keeps that
            // from silently becoming "the first one" if a kind ever asks for
            // two — a partial grant is not a grant.
            send(kind, if (granted.values.isNotEmpty() && granted.values.all { it }) {
                "granted"
            } else {
                "denied"
            })
        }
    }

    /**
     * Lets go of [host], from its onDestroy. Only if it is still the attached
     * one: on a configuration change the old Activity is destroyed before the
     * new one's onCreate attaches, but an order that ever ran the other way
     * must not cost the new Activity its launcher.
     *
     * [pending] is kept. A request in flight across a rotation is answered to
     * the next Activity's registration (see [attach]), and that answer needs
     * to know which kind it is for. Between the two, a request has no
     * Activity, and [request] answers it "unavailable" rather than launching
     * on a destroyed one.
     */
    fun detach(host: ComponentActivity) {
        if (activity !== host) return
        activity = null
        launcher = null
    }

    /**
     * Dispatches one "permission" system event. Unknown kinds and commands are
     * dropped, matching every host's contract for unknown events.
     */
    fun handle(data: JSONObject) {
        val kind = data.optString("kind")
        if (!PERMISSIONS.containsKey(kind)) return
        when (data.optString("command")) {
            "check" -> send(kind, status(kind))
            "request" -> request(kind)
        }
    }

    /**
     * Re-sends the exact-alarm status after the system broadcast that it was
     * granted (Notifications.kt's NotificationBootReceiver).
     *
     * The answer is read from the application context, not the Activity:
     * whether AlarmManager honours exact alarms is a fact about the app, and
     * this used to return early without an Activity even though nothing in the
     * answer needed one. What it does need is somewhere to send it, so the
     * gate is the host-event channel [attach] wired. A process the system
     * started only to deliver the broadcast has neither — no Go runs in it to
     * hear an answer — and the next launch checks afresh.
     */
    fun recheckExactAlarms() {
        val context = appContext ?: return
        if (report == null) return
        send("exact_alarms", exactAlarmStatus(context))
    }

    private fun request(kind: String) {
        val host = activity
        val launch = launcher
        if (host == null || launch == null) {
            Log.w(TAG, "permission request before attach(); nothing can prompt")
            send(kind, "unavailable")
            return
        }
        // The two states where launching cannot tell us anything we do not
        // already know: a granted permission comes straight back granted, and
        // one the manifest never declared comes back DENIED, which would turn
        // "unavailable" into "denied" and send the user to a settings page
        // with no switch on it.
        //
        // "denied" is deliberately not in this list — see "Auto-reset" in the
        // class doc. The flag that produced it may be stale, and the launcher
        // is the only thing that can say so.
        val current = status(kind)
        // Exact alarms: the remedy is a Settings page, not a dialog. The page
        // is opened and the current answer sent at once, so a screen is never
        // left waiting on a result no launcher will deliver; the grant, if the
        // user gives one, is read when the app comes back to the foreground
        // (Go's permission.WatchForeground re-checks there). Nothing is opened
        // when already granted, or below 31 where the page does not exist.
        if (kind == "exact_alarms") {
            if (current != "granted" && Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                try {
                    host.startActivity(
                        Intent(Settings.ACTION_REQUEST_SCHEDULE_EXACT_ALARM,
                            Uri.parse("package:" + host.packageName)),
                    )
                } catch (e: Exception) {
                    // A device whose Settings app has no such page (some
                    // vendor builds). The status is still true; only the
                    // shortcut to changing it is missing.
                    Log.w(TAG, "cannot open the exact-alarm settings page", e)
                }
            }
            send(kind, current)
            return
        }
        // Alarms: the same shape as exact alarms — a Settings page from 14,
        // opened only when it can change the answer ("denied"; "unavailable"
        // is a build without the declaration, where the page has no switch
        // for this app).
        if (kind == "alarms") {
            if (current == "denied" && Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
                try {
                    host.startActivity(
                        Intent(Settings.ACTION_MANAGE_APP_USE_FULL_SCREEN_INTENT,
                            Uri.parse("package:" + host.packageName)),
                    )
                } catch (e: Exception) {
                    Log.w(TAG, "cannot open the full-screen-intent settings page", e)
                }
            }
            send(kind, current)
            return
        }
        // Do Not Disturb: a Settings page once more. The page for this one app
        // exists from 11 but its action is not public API, so it is tried and
        // the public list of apps is the fallback.
        if (kind == "do_not_disturb") {
            if (current == "denied") openDoNotDisturbSettings(host)
            send(kind, current)
            return
        }
        // A kind with no runtime permission (notifications below 13) has no
        // dialog either: launching an empty request would answer "denied"
        // whatever the switch says, so the current status is the answer.
        // Kept apart from the short-circuit below, which is pinned to exactly
        // granted and unavailable by TestTheAndroidAskedFlagSurvivesARestart.
        if (PERMISSIONS.getValue(kind).isEmpty()) {
            send(kind, current)
            return
        }
        if (current == "granted" || current == "unavailable") {
            send(kind, current)
            return
        }
        rememberAsked(kind)
        pending = kind
        launch.launch(PERMISSIONS.getValue(kind))
    }

    /** The three-state reconstruction described in the class doc. */
    private fun status(kind: String): String {
        val wanted = PERMISSIONS.getValue(kind)
        // The two answers that are app-wide settings rather than runtime
        // permissions read the application context, so they do not hang on
        // an Activity being attached (see [recheckExactAlarms]).
        val app = appContext
        // Notifications below 13: no runtime permission exists, so the answer
        // is the app's notification switch in Settings. Never "prompt" —
        // there is no dialog that could change it — and never "unavailable",
        // since the user can turn it on.
        if (app != null && wanted.isEmpty() && kind == "notifications") {
            return if (NotificationManagerCompat.from(app).areNotificationsEnabled()) "granted" else "denied"
        }
        if (app != null && kind == "exact_alarms") return exactAlarmStatus(app)
        if (app != null && kind == "alarms") return alarmStatus(app)
        if (app != null && kind == "do_not_disturb") return DoNotDisturb.accessStatus(app)
        val host = activity ?: return "unavailable"
        if (wanted.isEmpty() || !declared(host, wanted)) return "unavailable"

        val allGranted = wanted.all {
            ContextCompat.checkSelfPermission(host, it) == PackageManager.PERMISSION_GRANTED
        }
        if (allGranted) return "granted"

        val rationale = wanted.any { host.shouldShowRequestPermissionRationale(it) }
        if (rationale || kind in asked) return "denied"
        return "prompt"
    }

    /**
     * Whether AlarmManager will honour an exact alarm for this app — the
     * question Notifications.kt asks before choosing setExactAndAllowWhileIdle
     * over its inexact fallback, so a screen and the scheduler never disagree.
     *
     *     API < 31                       -> granted (no such access existed)
     *     canScheduleExactAlarms() true  -> granted
     *     otherwise                      -> denied
     *
     * Never "prompt": there is no dialog that could change it, only the
     * Settings page. Never "unavailable" either — the manifest declares
     * SCHEDULE_EXACT_ALARM, and a user can always switch it on.
     */
    private fun exactAlarmStatus(context: Context): String {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.S) return "granted"
        val alarms = context.getSystemService(AlarmManager::class.java) ?: return "denied"
        return if (alarms.canScheduleExactAlarms()) "granted" else "denied"
    }

    /**
     * permission.Alarms: whether an alarm notification may open the app over
     * the lock screen — the question Notifications.kt asks before it sets a
     * full-screen intent, answered by the same function so the two agree.
     *
     *     USE_FULL_SCREEN_INTENT not declared   -> unavailable (not opted in)
     *     API < 34, declared                    -> granted
     *     canUseFullScreenIntent() true          -> granted
     *     otherwise                              -> denied
     *
     * Never "prompt", for the reason [exactAlarmStatus] gives.
     */
    private fun alarmStatus(context: Context): String = when {
        !Notifications.alarmsDeclared(context) -> "unavailable"
        Notifications.canUseFullScreenIntent(context) -> "granted"
        else -> "denied"
    }

    /**
     * Opens the Settings page where Do Not Disturb access is granted: this
     * app's own where the system has one, else the list of every app that
     * declares it. A device with neither is logged; the status already sent is
     * still true.
     */
    private fun openDoNotDisturbSettings(host: ComponentActivity) {
        val own = Intent("android.settings.NOTIFICATION_POLICY_ACCESS_DETAIL_SETTINGS",
            Uri.parse("package:" + host.packageName))
        val list = Intent(Settings.ACTION_NOTIFICATION_POLICY_ACCESS_SETTINGS)
        for (page in listOf(own, list)) {
            try {
                host.startActivity(page)
                return
            } catch (e: Exception) {
                Log.w(TAG, "cannot open ${page.action}", e)
            }
        }
    }

    /**
     * Reads the asked-before flags back off disk, replacing whatever this
     * process had.
     *
     * Called from [attach], which runs again on every Activity recreation; the
     * clear is what keeps a rotation from being able to widen the set with a
     * stale in-memory entry. A read failure is not fatal — the set simply
     * stays empty, which is the behaviour this had before it was persisted at
     * all.
     *
     * The returned Set is copied rather than kept. SharedPreferences hands
     * back an instance it owns and whose contents are undefined after the next
     * read, and mutating it is explicitly not allowed; a shell holding onto it
     * would be writing into the store's own state.
     */
    private fun loadAsked(host: Context) {
        val store = try {
            host.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)
        } catch (e: Exception) {
            Log.w(TAG, "cannot open the permission preferences; asked-before is memory only", e)
            null
        }
        prefs = store
        asked.clear()
        val saved = store?.getStringSet(ASKED_KEY, null) ?: return
        asked += saved
    }

    /**
     * Records that this install has now asked for [kind], on disk as well as
     * in memory.
     *
     * The early return keeps a repeated request off the disk entirely: the set
     * only ever grows, so a kind already in it has nothing to write.
     *
     * `apply()` rather than `commit()`: the write is asynchronous and does not
     * block the gesture that started the request, and the in-memory set is
     * already correct for every read between now and the write landing. A
     * process killed in that window forgets one flag, which is exactly the
     * state this whole file used to be in permanently.
     *
     * A fresh Set is passed in, not [asked] itself, for the reason [loadAsked]
     * copies: the store keeps the instance it is given, and handing it a
     * collection this object goes on mutating makes the file's contents depend
     * on when it happened to be flushed.
     */
    private fun rememberAsked(kind: String) {
        if (!asked.add(kind)) return
        prefs?.edit()?.putStringSet(ASKED_KEY, asked.toSet())?.apply()
    }

    /**
     * Whether the manifest declares every permission this kind needs.
     *
     * An undeclared permission is not a refusal — it is a build the user
     * cannot influence — so it maps to "unavailable" and not "denied". Without
     * this a screen would offer an "Open Settings" button leading to a page
     * with no switch on it.
     */
    // Internal rather than private: PhotoCapture asks the same question about
    // CAMERA, since declaring it is what makes the camera intent need it.
    internal fun declared(context: Context, wanted: Array<String>): Boolean {
        val declaredNames = try {
            context.packageManager
                .getPackageInfo(context.packageName, PackageManager.GET_PERMISSIONS)
                .requestedPermissions ?: emptyArray()
        } catch (e: PackageManager.NameNotFoundException) {
            Log.w(TAG, "cannot read this package's own manifest", e)
            return false
        }
        return wanted.all { it in declaredNames }
    }

    private fun send(kind: String, status: String) {
        // This process's own sensors first, because one of them cannot ask.
        // LocationManager has no authorization-change callback — CoreLocation
        // does, which is why iOS needs no equivalent line — so a location
        // start that the permission refused has no way to learn it was granted
        // except from here. Every answer goes through, a check's as well as a
        // request's, which is what also covers the user granting it in Settings
        // and coming back to a screen using hooks.UsePermissionLive.
        //
        // The dependency points this way round on purpose: the answer
        // originates here, and LocationSensor.permissionAnswer ignores
        // everything that is not an outstanding location start. An observer
        // registry for one observer would be machinery around a fact.
        LocationSensor.permissionAnswer(kind, status)
        val out = report
        if (out == null) {
            Log.w(TAG, "permission answer with no host-event channel attached")
            return
        }
        out("permission", JSONObject().put("kind", kind).put("status", status).toString())
    }
}
