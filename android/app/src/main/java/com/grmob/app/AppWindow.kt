package com.grmob.app

import android.content.res.Configuration
import androidx.activity.ComponentActivity
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.lifecycleScope
import androidx.lifecycle.repeatOnLifecycle
import androidx.window.layout.FoldingFeature
import androidx.window.layout.WindowInfoTracker
import androidx.window.layout.WindowLayoutInfo
import androidx.window.layout.WindowMetricsCalculator
import com.grmob.runtime.GrMobRuntime
import kotlinx.coroutines.launch
import org.json.JSONObject

/**
 * The Android half of grmob's window event: tells Go how big the window is
 * and whether a fold crosses it, through the "window" host event
 * (core/window.go).
 *
 *   WindowMetricsCalculator ──▶ width, height          (px ÷ density → dp)
 *   FoldingFeature          ──▶ fold { state, orientation, separating,
 *                                      occluding, x, y, width, height }
 *   root WindowInsetsCompat ──▶ insets { top, bottom, left, right }
 *                           ──▶ keyboard true | false  (the IME's visibility)
 *   Configuration.uiMode    ──▶ scheme "light" | "dark"
 *
 * # Why Jetpack WindowManager
 *
 * The platform has no fold API of its own below Android 15 — hinge
 * geometry lives in each OEM's window extensions — and WindowManager is the
 * library that normalizes them, including the emulator's foldable profiles.
 * On a device with no extensions (every non-foldable) windowLayoutInfo
 * simply emits no features, which is the "no fold" report.
 *
 * # When it reports
 *
 * windowLayoutInfo emits once when collection starts and again on every
 * change to the features: a hinge bending from flat to half-opened is an
 * emission with no configuration change. Folding or unfolding the device
 * *is* a configuration change (screenSize), so the Activity is recreated,
 * [attach] runs on the new instance and collection starts over — which is
 * also how a resize in multi-window mode arrives. Go dedupes a window it
 * already has (core.ReceiveWindow), so the recreation's repeat costs a
 * bridge call and nothing else.
 *
 * Collection is scoped to STARTED with repeatOnLifecycle: the tracker holds
 * a listener on the window extensions, and a stopped Activity has no window
 * a report could describe. Coming back to STARTED re-emits the current
 * layout, so a posture change made while backgrounded still lands.
 *
 * The insets have their own trigger, because they move without the fold or
 * the window doing anything — a rotation that carries the cutout to the
 * other edge, a gesture-nav bar that changes height. The natural hook,
 * setOnApplyWindowInsetsListener, is *not* used: it replaces a view's
 * inset handling rather than observing it, and on the decor view that is
 * the chain edge-to-edge and Compose's own WindowInsets depend on.
 * OnGlobalLayoutListener is additive, consumes nothing, and fires on the
 * layout pass an inset change causes anyway; the reported set is remembered
 * so the frequent calls turn into a comparison and nothing more.
 *
 * # Which insets
 *
 * systemBars + displayCutout, which is WindowInsets.safeDrawing minus the
 * IME — the same set Renderer.kt's SafeArea node applies, on purpose, so
 * the numbers Go reads describe the edge its own SafeArea keeps content
 * off. The keyboard is deliberately not in them: it is a transient overlay
 * with its own story (core/keyboard.go), not an edge of the window.
 *
 * # The keyboard
 *
 * What the report does carry about the IME is whether it is up
 * (core.Window.KeyboardUp), and not its height: see "The keyboard" on
 * core.Window for why a bool. It is read from the same root insets at the
 * same moments as the bars. An IME showing or hiding changes the root's
 * insets, which requests a layout of the decor view, so the global layout
 * listener below hears it with no listener of its own. That matters for
 * the one case the bool exists for: Back, or the keyboard's own hide key,
 * putting the IME away while the field keeps focus, which no focus callback
 * reports.
 *
 * isVisible rather than "ime bottom > 0": a floating keyboard has no bottom
 * inset and is still up, and on a Compat level below API 30 isVisible is
 * the library's best reading of the same thing. It is also why the slide
 * costs nothing: the bottom inset changes on every frame of it, the
 * visibility does not, so those layout passes compare equal and send
 * nothing.
 *
 * Seen on the GrMob_Foldable emulator (2026-12-20, cats-mobile N-033,
 * Gboard): focus brought a report with the keyboard up; Back, and later
 * Gboard's own hide key, each brought one with it down while the field
 * kept its caret; a tap on the still-focused field brought it up again.
 *
 * # The colour scheme
 *
 * The system's dark mode is the night bit of the Activity's configuration.
 * Switching it is a configuration change the manifest does not claim
 * (no uiMode in configChanges), so the Activity is recreated, [attach] runs
 * on the new instance, and its first report carries the new scheme, the same
 * path a fold takes. Nothing has to watch for it.
 *
 * # Units and coordinates
 *
 * Both the window bounds and FoldingFeature.bounds are in window pixels with
 * the origin at the window's top-left — under the status bar, since
 * MainActivity is edge to edge. Dividing by density puts them in dp, which
 * is the unit Go lays out in, and changes nothing else: core documents the
 * same window coordinate space for every host.
 */
object AppWindow {
    /**
     * Starts reporting for [activity]. Call from onCreate after the runtime
     * exists; the coroutine is tied to the Activity's lifecycle, so a
     * recreated Activity's collection replaces the destroyed one's rather
     * than stacking beside it.
     */
    fun attach(activity: ComponentActivity, runtime: GrMobRuntime) {
        val tracker = WindowInfoTracker.getOrCreate(activity)
        // The two triggers share what the other one knows. Both run on the
        // main thread — collect resumes on the lifecycleScope's Main
        // dispatcher and a layout pass is by definition on it — so plain
        // vars need no synchronization, and both die with this Activity
        // rather than living on the object across a recreation.
        var latest: WindowLayoutInfo? = null
        var reported: Insets? = null

        activity.lifecycleScope.launch {
            activity.repeatOnLifecycle(Lifecycle.State.STARTED) {
                tracker.windowLayoutInfo(activity).collect { info ->
                    latest = info
                    val now = currentInsets(activity)
                    reported = now
                    report(activity, runtime, info, now)
                }
            }
        }

        activity.window.decorView.viewTreeObserver.addOnGlobalLayoutListener {
            val now = currentInsets(activity)
            if (now == reported) return@addOnGlobalLayoutListener
            reported = now
            // latest is null only before the first emission, which is the
            // one case where the size may not be measured yet either; the
            // collector above will report both together in a moment.
            latest?.let { report(activity, runtime, it, now) }
        }
    }

    /**
     * The window's safe-drawing edges in dp, and whether the IME is up. See
     * "Which insets" and "The keyboard" above. No root insets yet (before
     * the decor view is attached) reads as no bars and no keyboard.
     */
    private fun currentInsets(activity: ComponentActivity): Insets {
        val density = activity.resources.displayMetrics.density
        val root = ViewCompat.getRootWindowInsets(activity.window.decorView)
            ?: return Insets(0.0, 0.0, 0.0, 0.0)
        val i = root.getInsets(
            WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout(),
        )
        return Insets(
            top = i.top / density.toDouble(),
            bottom = i.bottom / density.toDouble(),
            left = i.left / density.toDouble(),
            right = i.right / density.toDouble(),
            keyboard = root.isVisible(WindowInsetsCompat.Type.ime()),
        )
    }

    /** core.Window.ColorScheme: the night bit of the configuration. See "The colour scheme". */
    private fun scheme(activity: ComponentActivity): String {
        val night = activity.resources.configuration.uiMode and Configuration.UI_MODE_NIGHT_MASK
        return if (night == Configuration.UI_MODE_NIGHT_YES) "dark" else "light"
    }

    /**
     * One report's insets, in dp, and whether the IME is up. A data class so
     * the "did they change?" test above is a value comparison, which is the
     * same thing core's record does with the whole Window. The keyboard
     * rides here rather than in its own listener because it is read from the
     * same root insets on the same layout passes (see "The keyboard").
     */
    private data class Insets(
        val top: Double,
        val bottom: Double,
        val left: Double,
        val right: Double,
        val keyboard: Boolean = false,
    )

    private fun report(
        activity: ComponentActivity,
        runtime: GrMobRuntime,
        info: WindowLayoutInfo,
        insets: Insets,
    ) {
        val density = activity.resources.displayMetrics.density
        // computeCurrentWindowMetrics, not the display's size: in split
        // screen or a freeform window the app has a fraction of the display,
        // and the window is what the tree is laid out in.
        val bounds = WindowMetricsCalculator.getOrCreate()
            .computeCurrentWindowMetrics(activity).bounds

        val payload = JSONObject()
            .put("width", bounds.width() / density)
            .put("height", bounds.height() / density)
            .put(
                "insets",
                JSONObject()
                    .put("top", insets.top)
                    .put("bottom", insets.bottom)
                    .put("left", insets.left)
                    .put("right", insets.right),
            )
            .put("scheme", scheme(activity))
            // core.Window.KeyboardUp. See "The keyboard" above.
            .put("keyboard", insets.keyboard)

        // At most one fold is reported. Every shipping foldable has one
        // hinge, and core's record has room for one; a device that someday
        // reports two gets its first, which still keeps First off a crease.
        val fold = info.displayFeatures.filterIsInstance<FoldingFeature>().firstOrNull()
        if (fold != null) {
            val b = fold.bounds
            payload.put(
                "fold",
                JSONObject()
                    .put("state", if (fold.state == FoldingFeature.State.HALF_OPENED) "half_opened" else "flat")
                    .put(
                        "orientation",
                        if (fold.orientation == FoldingFeature.Orientation.HORIZONTAL) "horizontal" else "vertical",
                    )
                    // isSeparating is WindowManager's own judgement — true
                    // for any half-opened hinge and for a flat seam between
                    // two panels — and is passed through rather than
                    // re-derived, so Go and Android agree on it.
                    .put("separating", fold.isSeparating)
                    .put("occluding", fold.occlusionType == FoldingFeature.OcclusionType.FULL)
                    .put("x", b.left / density)
                    .put("y", b.top / density)
                    .put("width", b.width() / density)
                    .put("height", b.height() / density),
            )
        }
        // hostEvent is safe from any thread and serializes with UI events on
        // the runtime's executor.
        runtime.hostEvent("window", payload.toString())
    }
}
