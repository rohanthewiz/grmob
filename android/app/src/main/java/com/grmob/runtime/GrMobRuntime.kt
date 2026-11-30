package com.grmob.runtime

import android.os.Handler
import android.os.Looper
import android.view.KeyEvent
import java.util.concurrent.Executors

/**
 * The surface the Go side exposes, as seen from Kotlin.
 *
 * This mirrors the gomobile-generated `mobile.Mobile` class one-to-one (see
 * mobile/bridge.go); it exists as an interface so the runtime and any JVM
 * tests compile without the generated AAR on the classpath. The app module
 * provides the real implementation (GomobileBridge).
 */
interface GrMobBridge {
    fun renderInitial(): String
    fun triggerCallback(id: String): String
    fun triggerTextCallback(id: String, value: String): String

    /**
     * A text field's keystroke: [triggerTextCallback] plus the edit's sequence
     * number and the rewrite epoch the field has adopted. See
     * core/text_edit.go.
     */
    fun triggerTextEdit(id: String, value: String, seq: Long, epoch: Long): String
    fun triggerBoolCallback(id: String, value: Boolean): String
    fun triggerIntCallback(id: String, value: Long): String

    /** Registers the Go→native push target; called from a Go goroutine. */
    fun setListener(listener: (String) -> Unit)

    /**
     * Registers the sink for app→host system events: the transient chrome and
     * OS hand-offs that are deliberately not part of the view tree —
     * `core.ShowToast` and `core.OpenURL` today. See mobile/sysevents.go;
     * `name` is the event kind and `payload` its data as a JSON object.
     *
     * The callback arrives on whichever Go goroutine emitted the event — a
     * tap handler, a timer, a network response — never reliably the Android
     * main thread, so an implementation must post to it before touching UI.
     * The same contract [setListener] carries.
     */
    fun setSystemEventListener(listener: (String, String) -> Unit)

    /**
     * Reports a host→app event that answers no registered callback — the
     * audio player's status ticks today (see mobile/hostevents.go) — and
     * returns the patches of the render it caused, exactly like the
     * Trigger* calls. `name` is the event kind, `payload` its data as a
     * JSON object.
     */
    fun reportHostEvent(name: String, payload: String): String

    /**
     * Asks for the whole tree Go believes this shell holds, as one replace of
     * "root" (mobile.Resync). Called when the [TreeStore] finds its tree has
     * drifted from Go's; delivered like a Trigger* call's patches.
     */
    fun resync(): String
}

/**
 * Wires the bridge to a TreeStore and owns the threading model.
 *
 * Patches reach Kotlin on two paths — the synchronous return value of a
 * Trigger* call, and asynchronous pushes from Go goroutines (timers, network,
 * State.Set off-thread). The Go side guarantees each render's diff is
 * delivered on exactly one path, in order; our side of the contract is to
 * apply payloads in arrival order on one thread. Both paths therefore funnel
 * into one serial decode stage, and from it into `main.post { applyBatch }`.
 * Each stage runs its work in FIFO order, so the order payloads entered the
 * decode stage is the order they are applied, which *is* the ordering
 * guarantee.
 *
 * Once the listener is attached (end of [start]), Go hands a Trigger* call's
 * patches to the listener inside the call and returns "[]", which is
 * dropped before the decode stage. A returned payload could be posted after
 * Go had released its render lock, behind a pass the pump pushed in that gap
 * (render.Manager's deliverLocked, N-132). The listener is called on the
 * events thread then, under Go's lock, which is why it must stay a hand-off
 * (an executor submit) and never wait on another thread.
 *
 *   UI event ─▶ events executor ─▶ Mobile.trigger*() ─┐  (sync return)
 *                                                     ├─▶ decode executor ─▶ main.post ─▶ TreeStore ─▶ recompose
 *   Go goroutine (timer/State.Set) ── push listener ──┘  (async push)    (JSON → nodes)  (apply by path)
 *
 * Trigger* calls run on a dedicated single-thread executor, not the main
 * thread: a bridge call spans a full Go render pass and may briefly block on
 * the render mutex, and the single thread keeps events themselves ordered.
 *
 * # Why decoding has a thread of its own
 *
 * Turning a payload into nodes used to happen inside the main-thread post,
 * twice over (org.json, then a copy into nodes; plan P5), and a navigation's
 * "replace" carries a whole screen: the main thread stalled for the decode
 * before it could draw anything. Decoding needs nothing from the live tree,
 * so it moved off the main thread. It is not done on the events thread
 * because a push arrives on a Go goroutine, and the two paths must meet in
 * one FIFO before anything is decoded; the decode stage is that meeting point.
 * Applying stays on the main thread, because it resolves paths against the
 * tree Compose is reading.
 *
 * # One per process
 *
 * A runtime is built once per process (com.grmob.app.GrMobProcess) and
 * outlives every Activity: a rotation, a dark-mode switch or a fold recreates
 * the Activity, which then only composes this runtime's tree again. Building
 * one per Activity (plan R5) lost pushes in the remount window, restarted
 * [lastEditSeq] under Go's ledger, and paid a full render and decode per
 * rotation, along with one leaked events thread.
 */
class GrMobRuntime(private val bridge: GrMobBridge) {
    val store = TreeStore()

    init {
        // A drifted tree asks Go for its own, on the events executor like any
        // other call: Resync takes Go's render lock, which the main thread
        // must never wait on, and its replace comes back through the same
        // FIFO as every pass. The store calls this once per drift.
        store.onDrift = { dispatch { bridge.resync() } }
    }

    private val main = Handler(Looper.getMainLooper())
    private val events = Executors.newSingleThreadExecutor { r ->
        Thread(r, "grmob-events").apply { isDaemon = true }
    }

    /**
     * The decode stage: one thread, so payloads leave it in the order they
     * entered. See the class doc's diagram.
     */
    private val decoder = Executors.newSingleThreadExecutor { r ->
        Thread(r, "grmob-decode").apply { isDaemon = true }
    }

    /**
     * Whether the initial tree's mount has run, successfully or not. Read and
     * written on the main thread only. MainActivity holds its first frame
     * until this is true, so a cold launch shows the starting window and then
     * the tree, never an empty frame between them; a failed mount sets it too,
     * so a Go-side error is not hidden behind the starting window forever.
     */
    var mounted = false
        private set

    /**
     * What the initial mount cost, plus the bridge call that fed it, or null
     * until [start] has run.
     *
     * Kept rather than only logged because the numbers answer a question that
     * outlives one logcat session — how much of a cold launch is the tree — and
     * a caller that wants to put them on screen or into an instrumented test
     * should not have to scrape a log line for them. [Startup] is what prints
     * them; this is where they live.
     */
    var startupStats: MountStats? = null
        private set

    /**
     * The highest core.ScrollIntoView epoch this app has acted on. App-wide
     * rather than per node, for the reason core/scroll_to.go gives: the target
     * keeps its stamp, and a node composed again later (a list re-keyed, a
     * screen come back) must not scroll the screen to it a second time. Read
     * and written on the main thread only, by Renderer.kt's scrollCommand.
     */
    var scrollEpochApplied = 0

    /** Time spent inside `bridge.renderInitial()` on the [start] call, in nanoseconds. */
    var startupBridgeNanos: Long = 0
        private set

    /**
     * Renders and mounts the initial tree and opens the push channel. Call
     * once per process, on the main thread; it returns at once; the mount
     * lands on the main thread later, and [mounted] says when.
     *
     *   main:    start() ─┐                                   ┌▶ mount, [mounted] = true
     *   events:           └▶ renderInitial ─┬▶ setListener    │
     *   decode:                             └▶ decode tree ───┘
     *
     * The render runs on the events executor like every other bridge call, so
     * the main thread never waits on Go's render lock, and every event queued
     * after start() (a lifecycle report, the window's size, a deep link) runs
     * after the initial render, in the order it was sent.
     */
    fun start() {
        events.execute {
            // Clock reads around the two stages that scale with the screen's
            // node count. They cost nothing here (this path runs once per
            // process) and they are the only place the split between "Go
            // produced and handed over the payload" and "we turned it into a
            // tree" is visible. See Startup for what the split is for.
            val t0 = System.nanoTime()
            val json = bridge.renderInitial()
            val bridgeNanos = System.nanoTime() - t0
            // The tree enters the decode stage before the listener exists, so
            // every push decodes and applies after it: a pre-mount push can
            // never race tree construction. Go re-flushes pending changes on
            // attach, so nothing that happened in between is lost.
            decoder.execute {
                val t1 = System.nanoTime()
                val tree = store.decodeTree(json)
                val decodeNanos = System.nanoTime() - t1
                main.post {
                    if (tree != null) store.mount(tree)
                    val stats = tree?.let { MountStats(chars = json.length, decodeNanos = decodeNanos) }
                    startupBridgeNanos = bridgeNanos
                    startupStats = stats
                    mounted = true
                    Startup.report(bridgeNanos = bridgeNanos, stats = stats)
                }
            }
            bridge.setListener { patches -> deliver(patches) }
        }
    }

    /**
     * Runs [block] on the main thread after every payload already handed to
     * the decode stage has been applied. For Go's other output, the system
     * events, so that the main thread sees everything Go sent in the order
     * Go sent it: a toast emitted after a navigation's patches still shows
     * after the navigation, as it did when both were plain main-thread posts.
     * Safe from any thread.
     */
    fun inOrder(block: () -> Unit) {
        decoder.execute { main.post(block) }
    }

    fun click(callbackId: String) =
        dispatch { bridge.triggerCallback(callbackId) }

    /**
     * core.AccessibilityKeyShortcuts from a hardware keyboard: a page-global
     * chord clicks the first node, in tree order, that declares it and has an
     * onClick. Called from the Activity's dispatchKeyEvent, before focus
     * handling, and answers whether the event was taken.
     *
     * # Why the Activity and not a Compose key modifier
     *
     * Compose delivers key events to the focused node and its ancestors, and
     * with nothing focused (the usual state of a touch UI with a keyboard
     * attached) there is no node to hear them. The Activity sees every key
     * the window receives.
     *
     * # What is not a candidate
     *
     * A subtree under display none or AccessibilityHidden (a screen behind a
     * modal, a shut panel), as on the web. A disabled match takes the key and
     * clicks nothing. Only the key-down of a press is read, and not its
     * auto-repeats, so a held chord is one click.
     */
    fun handleKeyEvent(event: KeyEvent): Boolean {
        if (event.action != KeyEvent.ACTION_DOWN || event.repeatCount != 0) return false
        val name = keyName(event.keyCode) ?: return false
        val root = store.root ?: return false
        // core.OnEscape: a bare Escape closes the innermost layer that claims
        // it, the last claimant in tree order, which is the web's rule. Checked
        // before the chords because Escape is never one (a chord needs a
        // modifier or an F-key). A Modal needs nothing here: Compose's Dialog
        // is its own window, takes the key itself and closes on it as on back.
        if (event.keyCode == KeyEvent.KEYCODE_ESCAPE && event.hasNoModifiers()) {
            val claim = lastEscapeClaim(root)
            if (claim != null) {
                click(claim)
                return true
            }
        }
        val target = findKeyShortcut(
            root, false, name, event.isCtrlPressed, event.isAltPressed, event.isMetaPressed, event.isShiftPressed,
        ) ?: return false
        if (!target.disabled) click(target.node.stringProp("onClick"))
        return true
    }

    /**
     * The onEscape callback of the last node in tree order that carries one
     * and is on screen: not display "none" and not hidden, nor under a node
     * that is. A shut Drawer panel is both, so it claims nothing even if a
     * stale prop were left on it.
     */
    private fun lastEscapeClaim(node: GrMobNode): String? {
        val style = node.style
        if (style?.display == "none" || style?.accessibilityHidden == true) return null
        var found = node.stringProp("onEscape").ifEmpty { null }
        for (child in node.children) {
            lastEscapeClaim(child)?.let { found = it }
        }
        return found
    }

    /** A node answering a chord, and whether it or an ancestor is disabled. */
    private class KeyShortcutTarget(val node: GrMobNode, val disabled: Boolean)

    /**
     * The first node in tree order declaring a page-global chord this key
     * press is.
     *
     * Disabled state is carried down the walk rather than read with
     * isDisabled(): that helper reads LocalGrMobDisabled, a composition local,
     * and this runs from the Activity, outside any composition. Carrying the
     * ancestor flag is the same rule the local encodes (Renderer provides it
     * true below a disabled node).
     */
    private fun findKeyShortcut(
        node: GrMobNode, ancestorDisabled: Boolean,
        key: String, control: Boolean, alt: Boolean, meta: Boolean, shift: Boolean,
    ): KeyShortcutTarget? {
        val style = node.style
        if (style?.display == "none" || style?.accessibilityHidden == true) return null
        val disabled = ancestorDisabled || style?.disabled == true
        val spec = style?.accessibilityKeyShortcuts.orEmpty()
        if (spec.isNotEmpty() && node.stringProp("onClick").isNotEmpty() &&
            GrMobKeyChord.parseAll(spec).any { it.pageGlobal && it.matches(key, control, alt, meta, shift) }
        ) {
            return KeyShortcutTarget(node, disabled)
        }
        for (child in node.children) {
            findKeyShortcut(child, disabled, key, control, alt, meta, shift)?.let { return it }
        }
        return null
    }

    /**
     * A key code as KeyboardEvent.key would name it, for the keys a chord can
     * sensibly use; null for the rest. Letters are lower case: case is Shift's
     * business, and GrMobKeyChord.matches compares one-character keys
     * case-insensitively.
     */
    private fun keyName(code: Int): String? = when (code) {
        in KeyEvent.KEYCODE_A..KeyEvent.KEYCODE_Z -> ('a' + (code - KeyEvent.KEYCODE_A)).toString()
        in KeyEvent.KEYCODE_0..KeyEvent.KEYCODE_9 -> ('0' + (code - KeyEvent.KEYCODE_0)).toString()
        in KeyEvent.KEYCODE_F1..KeyEvent.KEYCODE_F12 -> "F${code - KeyEvent.KEYCODE_F1 + 1}"
        KeyEvent.KEYCODE_ENTER -> "Enter"
        KeyEvent.KEYCODE_ESCAPE -> "Escape"
        KeyEvent.KEYCODE_TAB -> "Tab"
        KeyEvent.KEYCODE_DEL -> "Backspace"
        KeyEvent.KEYCODE_FORWARD_DEL -> "Delete"
        KeyEvent.KEYCODE_DPAD_UP -> "ArrowUp"
        KeyEvent.KEYCODE_DPAD_DOWN -> "ArrowDown"
        KeyEvent.KEYCODE_DPAD_LEFT -> "ArrowLeft"
        KeyEvent.KEYCODE_DPAD_RIGHT -> "ArrowRight"
        KeyEvent.KEYCODE_MOVE_HOME -> "Home"
        KeyEvent.KEYCODE_MOVE_END -> "End"
        KeyEvent.KEYCODE_PAGE_UP -> "PageUp"
        KeyEvent.KEYCODE_PAGE_DOWN -> "PageDown"
        else -> null
    }

    fun textChanged(callbackId: String, value: String) =
        dispatch { bridge.triggerTextCallback(callbackId, value) }

    /**
     * The last sequence number handed to a text edit. Touched only on the
     * main thread, where every edit starts, so it needs no lock; the events
     * executor then carries the edits to Go in the order they were numbered.
     * One counter for every field: Go keeps its ledger per field, and all it
     * asks of the numbers is that each field's rise. Which is why the runtime
     * is one per process: a runtime per Activity restarted this at 0 on every
     * rotation, under the high-water mark Go's ledger kept
     * (core/text_edit.go), so a rewrite could rebase from an edit Go had not
     * applied.
     */
    private var lastEditSeq = 0

    /**
     * Sends a text field's edit and returns the sequence number it went
     * under, for the field's TextEditLedger. Call on the main thread.
     */
    fun textEdited(callbackId: String, value: String, epoch: Int): Int {
        val seq = ++lastEditSeq
        dispatch { bridge.triggerTextEdit(callbackId, value, seq.toLong(), epoch.toLong()) }
        return seq
    }

    fun toggled(callbackId: String, value: Boolean) =
        dispatch { bridge.triggerBoolCallback(callbackId, value) }

    fun intChanged(callbackId: String, value: Int) =
        dispatch { bridge.triggerIntCallback(callbackId, value.toLong()) }

    /**
     * Delivers a host event (a player status tick, say) to Go on the same
     * serial executor as UI events, so it can never interleave with one, and
     * applies the patches it produced the same way. Safe to call from any
     * thread — the executor is the serialization point.
     */
    fun hostEvent(name: String, payload: String) =
        dispatch { bridge.reportHostEvent(name, payload) }

    private fun dispatch(call: () -> String) {
        events.execute { deliver(call()) }
    }

    /**
     * Hands one payload to the decode stage, and its batch from there to the
     * main thread. Called on the events thread (a returned payload, and the
     * listener while a Trigger* call is inside Go) and on Go goroutines (a
     * push), never on the main thread; it only submits, so it never waits.
     *
     * "[]" is dropped here rather than decoded: it is what every Trigger* call
     * returns once the listener is attached, so it is most of the traffic,
     * and an empty batch applies as nothing wherever it goes, so skipping it
     * cannot reorder anything.
     */
    private fun deliver(patches: String) {
        if (patches == "[]") return
        decoder.execute {
            val batch = store.decodeBatch(patches)
            main.post { store.applyBatch(batch) }
        }
    }
}
