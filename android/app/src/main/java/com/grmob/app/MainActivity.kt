package com.grmob.app

import android.annotation.SuppressLint
import android.content.Intent
import android.os.Bundle
import android.os.SystemClock
import android.view.KeyEvent
import android.view.View
import android.view.ViewTreeObserver
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import com.grmob.runtime.GrMobRoot
import com.grmob.runtime.GrMobRuntime
import org.json.JSONObject

class MainActivity : ComponentActivity() {
    /**
     * The process's runtime (GrMobProcess), kept so [onNewIntent] can report a
     * link and [dispatchKeyEvent] can offer it keys. Null until onCreate has
     * fetched it, which is why the launch intent is reported at the end of
     * onCreate rather than at the top.
     */
    private var runtime: GrMobRuntime? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        // Edge to edge: the window stops fitting the system windows itself and
        // hands the insets to the composition, which is what makes them
        // readable at all — WindowInsets.ime and the safeDrawing padding on
        // the SafeArea node both report zero while the decor view is still
        // consuming them. Paired with android:windowSoftInputMode="adjustResize"
        // in the manifest, which is what makes the IME an inset rather than a
        // window pan. See Renderer.keyboardInset.
        enableEdgeToEdge()
        // Opt out of force dark (API 29+). The theme is Theme.Material.Light
        // and Go draws every colour itself, so from the platform's view this
        // is a light app it may recolour. When force dark is on — the
        // developer override, or a vendor's system-wide dark mode (MIUI sets
        // debug.hwui.force_dark) — HWUI re-tints draw calls by its own
        // heuristics, and on Compose's output they misfire: the page went
        // dark while Cards stayed light, and black lesson titles were
        // lightened until they vanished on those light Cards (a Mi Max 3 on
        // Android 10). Colours are the Go theme's to choose, so the shell
        // draws them as given.
        //
        // The primary switch is now android:forceDarkAllowed in Theme.GrMob
        // (res/values/themes.xml), which turns force dark off for the window's
        // renderer. This per-view flag alone proved not enough: it is honoured
        // while HWUI walks the render node tree, and on the Mi Max 3 the walk
        // stopped honouring it once 4.12's MapView (an AndroidView) had been
        // attached, fading every later lesson's Card text. It stays as a
        // second statement of the same intent, and is harmless.
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.Q) {
            window.decorView.isForceDarkAllowed = false
        }
        // A recreation in a process that has already run an Activity: a
        // rotation, a dark-mode switch, a fold, or this Activity destroyed in
        // the background and rebuilt. Its intent has been reported already,
        // by the create it came from or by onNewIntent. Read before the
        // runtime is fetched, because fetching it is what makes `started`
        // true. A process restored after it died has a saved state too, but
        // no runtime yet: Go starts there from nothing, and is told.
        val recreated = savedInstanceState != null && GrMobProcess.started
        // The process's runtime, built, wired to system events and the
        // process lifecycle, and started on the first Activity's create; a
        // recreation gets the same one back, tree and all, and only composes
        // it again (plan R5; see GrMobProcess for what one per Activity
        // cost). start() only queues the initial render, so on a cold launch
        // the tree lands a little later; see holdFirstFrame.
        val runtime = GrMobProcess.runtime(this)
        // Runtime permissions, which need the Activity GrMobProcess does not
        // retain — and need it *here*, because registerForActivityResult
        // throws once the Activity is STARTED. See Permissions.kt.
        Permissions.attach(this, runtime::hostEvent)
        // core.TakePhoto's camera intent and its permission dialog: launchers
        // registered here for the same reason as Permissions'. See
        // PhotoCapture.kt.
        PhotoCapture.attach(this, runtime::hostEvent)
        // Window size and fold posture, as the "window" host event. Per
        // Activity rather than once per process like the lifecycle: a fold
        // or unfold recreates this Activity, and the new instance's window
        // is the one to measure. See AppWindow.kt.
        AppWindow.attach(this, runtime)
        this.runtime = runtime
        setContent { GrMobRoot(runtime) }
        holdFirstFrame(runtime)
        // The URL this launch came from, if it came from one. The app cannot
        // be navigated before its tree exists (the subscriber lives in a hook
        // slot), and this report queues on the runtime's events executor
        // behind the initial render. See core/deeplink.go.
        //
        // Not on a recreation (plan R6). The rotated Activity is handed the
        // same intent again, and reporting it re-ran the app's OnDeepLink
        // handler: open a link, navigate on, rotate, and the app went back to
        // the link. The notification tap below has always been guarded for
        // the same reason; this one was not, and its comment in onNewIntent
        // said it was.
        if (!recreated) reportDeepLink(intent)
        // A tap on one of core's notifications that launched this process.
        // Only on a fresh create: a recreation (rotation) is handed the same
        // launch intent again, and re-reporting it would re-route the reader
        // to the banner they already opened.
        if (savedInstanceState == null) {
            reportNotificationTap(intent)
        } else {
            // A rotation while a ringing alarm holds the lock screen: the new
            // Activity takes the flags over, or the ringing screen would drop
            // under the keyguard mid-ring.
            Notifications.lockScreenAlarm()?.takeIf { it == Notifications.tapId(intent) }?.let(::showOverLockScreen)
        }
    }

    override fun onDestroy() {
        // A release closure for this Activity must not outlive it; see
        // Notifications "Over the lock screen". A configuration change keeps
        // the alarm's claim on the lock screen for the Activity that replaces
        // this one (see onCreate).
        Notifications.activityGone(isChangingConfigurations)
        // Permissions holds this Activity, to launch its dialogs from; let it
        // go, so a destroyed Activity is neither leaked for the process's life
        // nor asked to launch anything (plan R5).
        Permissions.detach(this)
        PhotoCapture.detach(this)
        super.onDestroy()
    }

    /**
     * Keeps the starting window on screen until the runtime's first tree has
     * landed, on a cold launch.
     *
     * GrMobRuntime.start renders and decodes off the main thread, so the
     * Activity's first frame can come before the tree exists. Drawn, that
     * frame is an empty window between the starting window and the app: a
     * flash the synchronous mount never had, since onCreate used to block
     * until the tree was built. Returning false from onPreDraw cancels a draw
     * (and schedules the next attempt), which is the platform's documented way
     * to keep the starting window up; the main thread stays free meanwhile,
     * where the old mount held it.
     *
     * [GrMobRuntime.mounted] is set by a failed mount too, so a payload Go
     * could not render is not hidden behind the starting window for good.
     * A recreation finds the tree already mounted and holds nothing.
     *
     * # At most FIRST_FRAME_HOLD_MAX_MS
     *
     * A window that has not drawn has no input focus, so a key pressed while
     * it is held (Back, most of all, on a launch that seems slow) waits with
     * nowhere to go, and after Android's 5 s key-dispatch timeout the system
     * reports an ANR: "Input dispatching timed out (Application does not have
     * a focused window)". Reproduced on the API 36 emulator with the first
     * render slowed to 7 s, by Back and by Tab 1.5 s into the launch (N-169).
     * Touches are not affected; they go to the starting window under the
     * finger.
     *
     * So the hold gives up before that timeout: past the cap the window draws
     * whatever it has, which is the empty frame this exists to hide, and takes
     * focus. A launch that slow shows a moment of blank before the tree rather
     * than an ANR dialog. The cap leaves a key pressed at the very start of
     * the launch a second of margin. The emulator's cold launch held 3.6 s,
     * under the cap, so a normal launch still shows no blank frame.
     */
    private fun holdFirstFrame(runtime: GrMobRuntime) {
        if (runtime.mounted) return
        val content = findViewById<View>(android.R.id.content)
        val until = SystemClock.uptimeMillis() + FIRST_FRAME_HOLD_MAX_MS
        content.viewTreeObserver.addOnPreDrawListener(object : ViewTreeObserver.OnPreDrawListener {
            override fun onPreDraw(): Boolean {
                // A cancelled draw schedules the next traversal, so this is
                // asked again every frame until one of the two holds.
                if (!runtime.mounted && SystemClock.uptimeMillis() < until) return false
                content.viewTreeObserver.removeOnPreDrawListener(this)
                return true
            }
        })
    }

    private companion object {
        /**
         * How long [holdFirstFrame] keeps the starting window up at most:
         * under Android's 5 s key-dispatch timeout, with a second to spare.
         */
        const val FIRST_FRAME_HOLD_MAX_MS = 4_000L
    }

    // core.AccessibilityKeyShortcuts from a hardware keyboard. Offered to the
    // runtime before the window's own dispatch, so a declared chord is
    // answered wherever focus is, including nowhere; see
    // GrMobRuntime.handleKeyEvent.
    //
    // RestrictedApi is suppressed deliberately. dispatchKeyEvent is public
    // Activity API; androidx's core ComponentActivity overrides it and marks
    // its override @RestrictTo(LIBRARY_GROUP_PREFIX), so lint flags every
    // subclass that overrides it again, and the super call. Overriding it is
    // the documented way to see a key before the focused view does, and the
    // super call keeps androidx's own handling (its KeyEventDispatcher) in
    // the chain.
    @SuppressLint("RestrictedApi")
    override fun dispatchKeyEvent(event: KeyEvent): Boolean {
        if (runtime?.handleKeyEvent(event) == true) return true
        if (restoreFocusForNavigation(event)) return true
        return super.dispatchKeyEvent(event)
    }

    /**
     * Gives the window its focus back when a focus-navigation key arrives and
     * no View holds it, and answers whether the key was spent doing so.
     *
     * # How the window ends up with no focus
     *
     * Compose clears the *View's* focus when the focused node leaves the
     * composition. In 1.7.6 FocusOwnerImpl.invalidateOwnerFocusState calls
     * AndroidComposeView.onClearFocusForOwner, which calls View.clearFocus.
     * 1.10.0 moved the step, not the outcome: FocusInvalidationManager's
     * invalidateOwnerFocusState calls clearOwnerFocus when no focus target is
     * active, and AndroidComposeView.clearOwnerFocus calls View.clearFocus.
     * Every GrMob navigation does that to whatever had focus, because Push,
     * Replace and Pop swap the screen's subtree: press "Next ›" from the
     * keyboard, or follow a deep link, and the focused button is gone. After
     * that, findFocus() is null and no Compose node hears a key.
     *
     * # Why the framework's own recovery is not enough
     *
     * ViewRootImpl answers an unhandled Tab or arrow with no focused View by
     * calling restoreDefaultFocus(), which is how the first Tab after a
     * navigation normally lands on the first control. With TalkBack running
     * that recovery never happened: on a Galaxy Z Fold6 (Android 16,
     * Samsung TalkBack 16.2) every Tab reached this Activity with no focused
     * View, went unhandled, and the next Tab found the window unchanged, from
     * both an injected key and a USB keyboard. Tab stayed dead until TalkBack
     * was turned off. Calling the same restoreDefaultFocus() here worked in
     * that state, so this does, ahead of the window's dispatch.
     *
     * # Why the key is consumed
     *
     * The framework's recovery consumes the key too (performFocusNavigation
     * returns true), and that is what puts the first Tab on the *first*
     * control. Passing it on as well would move focus a second time and skip
     * that control. Only the keys ViewRootImpl itself navigates with are
     * taken: Tab, with or without Shift, and the four arrows with no
     * modifier. A chord or any other key goes on as before.
     */
    private fun restoreFocusForNavigation(event: KeyEvent): Boolean {
        if (event.action != KeyEvent.ACTION_DOWN) return false
        val navigates = when (event.keyCode) {
            KeyEvent.KEYCODE_TAB ->
                event.hasNoModifiers() || event.hasModifiers(KeyEvent.META_SHIFT_ON)
            KeyEvent.KEYCODE_DPAD_UP, KeyEvent.KEYCODE_DPAD_DOWN,
            KeyEvent.KEYCODE_DPAD_LEFT, KeyEvent.KEYCODE_DPAD_RIGHT -> event.hasNoModifiers()
            else -> false
        }
        if (!navigates || window.decorView.findFocus() != null) return false
        // restoreDefaultFocus arrived in API 26 with android:focusedByDefault.
        // This app declares no default-focus View, and with none declared it
        // is requestFocus(FOCUS_DOWN), which is what API 24 and 25 get.
        if (android.os.Build.VERSION.SDK_INT < android.os.Build.VERSION_CODES.O) {
            return window.decorView.requestFocus(View.FOCUS_DOWN)
        }
        return window.decorView.restoreDefaultFocus()
    }

    /**
     * A link arriving while the app is already running.
     *
     * Reached because the manifest sets launchMode="singleTop": without it the
     * system would start a second MainActivity instead and this would never
     * fire. The Activity's own `intent` is also replaced, so `intent` names
     * what the reader last opened. That alone never kept a recreation from
     * re-reporting a link (a rotation re-reported this newer one); onCreate's
     * `recreated` guard is what does.
     */
    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        reportDeepLink(intent)
        reportNotificationTap(intent)
    }

    /**
     * Forwards one ACTION_VIEW intent's data to Go as the "deeplink" host
     * event, verbatim.
     *
     * Verbatim is the contract: a URL means whatever the app that registered
     * the scheme says it means, so parsing it here would put an app's
     * vocabulary in the shell. core/deeplink.go carries that argument.
     *
     * Everything that is not a VIEW with data is ignored, which is every
     * launch from the home screen (ACTION_MAIN, no data) and every intent some
     * other component might deliver.
     */
    private fun reportDeepLink(intent: Intent?) {
        if (intent?.action != Intent.ACTION_VIEW) return
        val url = intent.data?.toString() ?: return
        if (url.isEmpty()) return
        runtime?.hostEvent("deeplink", JSONObject().put("url", url).toString())
    }

    /**
     * Forwards a tap on one of core's notifications to Go as the
     * "notification_tap" host event, with the id it was posted under.
     *
     * Here and not in Notifications.kt because the tap's PendingIntent
     * launches this Activity: onCreate (cold launch) and onNewIntent (running
     * app, via singleTop) are the only two places it can be read. An intent
     * that did not come from a notification carries no id and is ignored.
     */
    private fun reportNotificationTap(intent: Intent?) {
        val id = Notifications.tapId(intent) ?: return
        val payload = JSONObject().put("id", id)
        // A ringing alarm's launch — the full-screen intent on a locked or
        // sleeping phone, or a tap while it rings — is reported as ringing,
        // so Go can take the ring over (core.OnRingingAlarmTap), and shows
        // this Activity over the lock screen for it.
        if (Notifications.tapRinging(intent)) {
            payload.put("ringing", true)
            showOverLockScreen(id)
        }
        runtime?.hostEvent("notification_tap", payload.toString())
    }

    /**
     * Shows this Activity over the keyguard, and wakes the screen, for alarm
     * [id] — and only until that alarm is answered, when Notifications calls
     * the release and the keyguard comes back over the app. See
     * Notifications "Over the lock screen" for why it is never left set.
     *
     * The two flags became Activity methods in API 27; below that they are
     * window flags with the same meaning.
     */
    private fun showOverLockScreen(id: String) {
        setLockScreenFlags(true)
        Notifications.showingOverLockScreen(id) { setLockScreenFlags(false) }
    }

    private fun setLockScreenFlags(on: Boolean) {
        if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.O_MR1) {
            setShowWhenLocked(on)
            setTurnScreenOn(on)
        } else {
            @Suppress("DEPRECATION")
            val flags = android.view.WindowManager.LayoutParams.FLAG_SHOW_WHEN_LOCKED or
                android.view.WindowManager.LayoutParams.FLAG_TURN_SCREEN_ON
            if (on) window.addFlags(flags) else window.clearFlags(flags)
        }
    }
}
