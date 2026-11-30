package com.grmob.app

import android.content.Context
import com.grmob.runtime.GrMobRuntime

/**
 * The process's one GrMob runtime, and the wiring that belongs to it rather
 * than to an Activity.
 *
 * # Why the runtime outlives the Activity
 *
 * MainActivity used to build a bridge, a runtime and its TreeStore in every
 * onCreate. The manifest claims no configChanges, so a rotation, a dark-mode
 * switch and a fold all recreate the Activity, and each recreation (plan R5):
 *
 *  - lost pushes: a pass Go pushed while the new runtime was rendering and
 *    parsing was delivered to the old, dead store;
 *  - restarted GrMobRuntime.lastEditSeq at 0 while Go's per-field ledger kept
 *    its high-water mark (core/text_edit.go), so a rewrite could rebase from
 *    an edit Go had not applied;
 *  - called Mobile.setTimeZone again, which mobile/timezone.go calls a data
 *    race and which N-013's decision assumes runs once;
 *  - paid a full Go render plus the decode on the main thread, and left the
 *    old runtime's events thread running for the life of the process;
 *  - re-reported the launch's deep link (plan R6; see MainActivity).
 *
 * Go's side was always a process-wide singleton, so nothing about the tree
 * needed rebuilding: only the composition does, and that is the Activity's
 * whole job now (setContent over this runtime's store).
 *
 *   process ─── GrMobProcess ── GomobileBridge, GrMobRuntime + TreeStore,
 *                               SystemEvents, AppLifecycle      (once)
 *   Activity ── setContent, Permissions, AppWindow, deep link   (per instance)
 *
 * What stays per Activity is what needs one: the permission launcher
 * (registerForActivityResult), the window being measured, and the composition.
 *
 * # Why an object and not GrMobApplication
 *
 * The plan named the Application as the owner. An object is the same lifetime
 * without the coupling: an app that declares its own Application class in its
 * manifest would otherwise lose the runtime (or crash on the cast), and a
 * process the system starts only to deliver a broadcast (the boot and
 * exact-alarm receivers in Notifications.kt) never builds one, because nothing
 * asks until an Activity is created.
 */
object GrMobProcess {
    private var runtime: GrMobRuntime? = null

    /**
     * Whether this process has built its runtime, which is to say whether an
     * Activity of it has been created before. Main thread only.
     */
    val started: Boolean
        get() = runtime != null

    /**
     * The process's runtime, built and started by the first call. Main thread
     * only (the lifecycle observer AppLifecycle registers requires it, and
     * the single thread is what makes the null check below a once).
     *
     * The order is the one MainActivity used to follow, for the reasons it
     * gave: the bridge first, because its constructor registers the data
     * directory and time zone with Go before anything renders; system events
     * before start(), so an event emitted during the very first render pass
     * has a sink (without a listener Go drops them); and start() last, which
     * only queues the initial render (see GrMobRuntime.start).
     */
    fun runtime(context: Context): GrMobRuntime {
        runtime?.let { return it }
        // The application context, never the Activity: this outlives it.
        val app = context.applicationContext
        val bridge = GomobileBridge(app.filesDir.absolutePath)
        val created = GrMobRuntime(bridge)
        SystemEvents.attach(app, bridge, created)
        // Foreground/background transitions, observed on the process
        // lifecycle (see AppLifecycle.kt), so once per process like this.
        // Its first report, ON_RESUME after the Activity resumes, queues on
        // the events executor behind the initial render start() queues below.
        AppLifecycle.attach(created)
        created.start()
        runtime = created
        return created
    }
}
