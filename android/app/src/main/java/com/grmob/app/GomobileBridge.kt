package com.grmob.app

import com.grmob.runtime.GrMobBridge
import mobile.Mobile
import mobile.PatchListener
import mobile.SystemEventListener

/**
 * GrMobBridge implementation over the gomobile-generated classes.
 *
 * `mobile.Mobile` / `mobile.PatchListener` come from app/libs/grmob.aar,
 * produced by ../build.sh from the Go `mobile` package (see mobile/bridge.go
 * for the delivery contract). This replaces the old hand-rolled JNI
 * `external fun` bridge — gomobile owns the FFI now.
 *
 * The app itself is Go code: the bound app package registers its root view in
 * an init step (mobile.Register), which runs when the AAR's native library
 * loads, so by the time these calls happen the app is installed.
 */
/**
 * @param dataDir the app's writable directory (Context.filesDir) — passed in
 * because only an Android Context can name it, and this class deliberately
 * holds no Context. Registered with Go before anything renders: Go-side
 * persistence (mobile.SetDataDir / DataDir; see examples/todoapp's bytdb
 * store) hydrates on the first render pass, so this must beat
 * GrMobRuntime.start(). Built once per process, by GrMobProcess.
 */
class GomobileBridge(dataDir: String) : GrMobBridge {
    init {
        Mobile.setDataDir(dataDir)
        // Go cannot find the device's zone on Android (no $TZ, no
        // /etc/localtime) and would run in UTC; see mobile/timezone.go.
        // Once per process: GrMobProcess builds one bridge, so a rotation no
        // longer rewrites the zone under a running app, which timezone.go
        // calls a data race and N-013's decision (set once at startup)
        // assumes never happens.
        val zone = java.util.TimeZone.getDefault()
        Mobile.setTimeZone(zone.id, (zone.getOffset(System.currentTimeMillis()) / 1000).toLong())
    }

    override fun renderInitial(): String = Mobile.renderInitial()

    override fun triggerCallback(id: String): String = Mobile.triggerCallback(id)

    override fun triggerTextCallback(id: String, value: String): String =
        Mobile.triggerTextCallback(id, value)

    override fun triggerTextEdit(id: String, value: String, seq: Long, epoch: Long): String =
        Mobile.triggerTextEdit(id, value, seq, epoch)

    override fun triggerBoolCallback(id: String, value: Boolean): String =
        Mobile.triggerBoolCallback(id, value)

    override fun triggerIntCallback(id: String, value: Long): String =
        Mobile.triggerIntCallback(id, value)

    override fun setListener(listener: (String) -> Unit) {
        Mobile.setListener(object : PatchListener {
            override fun applyPatches(patches: String) = listener(patches)
        })
    }

    // System events (toasts, external URLs) ride their own single-method
    // interface for the same reason patches do: gobind cannot bind a Go func
    // parameter, so a callback crosses the FFI as an interface or not at all.
    // See mobile/sysevents.go for the payload contract and SystemEvents.kt
    // for what this shell does with each event.
    // Host events are the reverse direction and need no interface: a plain
    // call into Go that returns patches, like the Trigger* functions.
    override fun reportHostEvent(name: String, payload: String): String =
        Mobile.reportHostEvent(name, payload)

    // Asked for by the TreeStore when its tree has drifted from Go's; see
    // mobile.Resync.
    override fun resync(): String = Mobile.resync()

    override fun setSystemEventListener(listener: (String, String) -> Unit) {
        Mobile.setSystemEventListener(object : SystemEventListener {
            override fun onSystemEvent(name: String, payload: String) =
                listener(name, payload)
        })
    }
}
