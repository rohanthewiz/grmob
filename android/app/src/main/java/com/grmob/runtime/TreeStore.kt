package com.grmob.runtime

import android.util.Log
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue

/**
 * What decoding one tree cost.
 *
 * Measured because it scales with the payload, and the open question on
 * Android was how much of a cold launch a smaller initial tree would buy back.
 * See [Startup] for the diagram and for how to get these printed.
 *
 * @param chars the payload's length in UTF-16 code units, which is what a
 *   Kotlin String can report without re-encoding 400KB on the launch path.
 *   Equal to Go's byte count for ASCII and smaller wherever the payload is
 *   not — a "—" is one unit here and three bytes there — so read it as the
 *   same number to within the prose's punctuation, not as the byte count.
 * @param decodeNanos the one streaming pass that turns the string into the
 *   snapshot-state tree Compose reads (GrMobJsonReader into GrMobNode and
 *   GrMobStyle), on the runtime's decode thread. It used to be two stages on
 *   the main thread, org.json's parse and then a build from its DOM, and was
 *   reported as two; see Startup's history.
 */
data class MountStats(val chars: Int, val decodeNanos: Long)

/**
 * Holds the live node tree and applies Go's reconciler patches to it.
 *
 * The protocol itself (path resolution, each patch type, drift and resync) is
 * [GrMobPatchApplier] in GrMobPatches.kt, which imports nothing so that
 * android/verify can replay Go's transcript through it. This class supplies the
 * Compose half: [root] and every node field are snapshot state, so a patch
 * write invalidates exactly the composables that read it (see [GrMobNode]).
 *
 * Threading: the decode functions ([decodeTree], [decodeBatch]) run on any
 * thread and touch nothing shared, which is what lets GrMobRuntime run them on
 * its decode thread. Everything else, [mount], [applyBatch] and the
 * convenience pair [mount]`(String)`/[applyPatches], must be called on the main
 * thread: GrMobRuntime funnels both delivery paths (synchronous event returns
 * and async pushes) through one main-thread handler, which also preserves the
 * bridge's arrival-order contract.
 */
class TreeStore : GrMobPatchApplier<GrMobNode, GrMobStyle>() {
    override var root by mutableStateOf<GrMobNode?>(null)
        private set

    override fun replaceRoot(node: GrMobNode) {
        root = node
    }

    override fun childrenOf(node: GrMobNode): MutableList<GrMobNode> = node.children

    override fun setProps(node: GrMobNode, props: Map<String, Any?>) {
        node.props = props
    }

    override fun setStyle(node: GrMobNode, style: GrMobStyle?) {
        node.style = style
    }

    override fun log(message: String, error: Throwable?) {
        if (error != null) Log.e("GrMob", message, error) else Log.w("GrMob", message)
    }

    /**
     * Decodes the initial full tree (the RenderInitial payload). Any thread.
     *
     * Null if the payload was not a tree, which has been logged in full.
     */
    fun decodeTree(json: String): GrMobNode? {
        if (!json.trimStart().startsWith("{")) {
            // Not a tree — most likely a Go-side error report. Surface it in
            // full (logcat truncates single lines) instead of crashing on the
            // JSON parse and burying the real failure.
            json.chunked(3000).forEach { Log.e("GrMob", it) }
            return null
        }
        return try {
            GrMobPatches.readTree(json, GrMobNode)
        } catch (e: Exception) {
            Log.e("GrMob", "the initial tree did not decode", e)
            null
        }
    }

    /**
     * Decodes one patch batch (the RenderAgain / push payload). Any thread.
     *
     * Null if the payload was not a patch list, which [applyBatch] takes as
     * drift.
     */
    fun decodeBatch(json: String): List<GrMobPatch<GrMobNode, GrMobStyle>>? {
        if (!json.trimStart().startsWith("[")) {
            // Same guard, and the same reason, as decodeTree above:
            // render.renderJSON returned {"error":"failed to encode JSON"}
            // when a payload would not marshal (a NaN in Props is enough), and
            // parsing that as a list threw out of the main-thread handler and
            // took the app down — burying the encode failure that actually
            // caused it. Swift's TreeStore has always logged and returned
            // here; this matches it. (Go stopped sending that string with
            // N-133, which drops such a pass in Go; the guard stays for any
            // payload this cannot parse.) Either way the pass never arrived,
            // so the tree has drifted, which the null says.
            json.chunked(3000).forEach { Log.e("GrMob", it) }
            return null
        }
        return try {
            GrMobPatches.readBatch(json, GrMobNode)
        } catch (e: Exception) {
            // A malformed payload, or a Changes of the wrong shape. Found
            // before anything was applied, so the tree is still the previous
            // pass's, whole.
            Log.e("GrMob", "a patch batch did not decode; asking Go for its tree", e)
            null
        }
    }

    /**
     * Decodes and mounts the initial tree in one call, on the main thread.
     *
     * GrMobRuntime no longer calls this: it decodes on its own thread and
     * mounts the result (see [GrMobRuntime.start]). Kept for a caller that
     * holds a payload on the main thread and wants it on screen now.
     */
    fun mount(json: String): MountStats? {
        val t0 = System.nanoTime()
        val tree = decodeTree(json) ?: return null
        val t1 = System.nanoTime()
        mount(tree)
        return MountStats(chars = json.length, decodeNanos = t1 - t0)
    }

    /** Decodes and applies one patch batch in one call, on the main thread; see [mount]. */
    fun applyPatches(json: String) {
        applyBatch(decodeBatch(json))
    }
}
