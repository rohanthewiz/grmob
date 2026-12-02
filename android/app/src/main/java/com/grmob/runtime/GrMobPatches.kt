package com.grmob.runtime

// Go's reconciler output, decoded and applied, with no Compose in it.
//
// # Why this is its own file
//
// TreeStore.kt used to do three things at once: parse a payload with org.json,
// build GrMobNodes (whose fields are Compose snapshot state), and walk
// positional paths to apply each patch. Only the last is the patch protocol,
// and it was the one thing in the Android runtime no test executed: the JVM
// harness in android/verify can only compile files that import nothing, and
// TreeStore imported Compose and android.util.Log (plan R9m). The iOS store had
// been replayed against Go's own transcript all along (ios/verify).
//
// So the protocol lives here, generic over the node and style types:
//
//                                GrMobPatches.kt (imports nothing)
//                       ┌────────────────────────────────────────────────┐
//   payload ──decode──▶ │ readTree / readBatch ──▶ GrMobPatch<N, S> list │
//   (decode thread)     │          │                       │             │
//                       │   GrMobNodeCodec<N, S>   GrMobPatchApplier<N,S>│ ──▶ main thread
//                       └──────────┼───────────────────────┼─────────────┘
//                 app: GrMobNode + GrMobStyle      app: TreeStore (Compose state)
//             harness: plain nodes + style maps    harness: a plain tree (android/verify)
//
// and both the app and the harness run this file's code; only the leaves (what
// a node and a style are, and where the root is stored) differ.
//
// # Decode and apply are separate steps on purpose
//
// Decoding reads nothing from the live tree, so it can run on any thread: the
// runtime does it on its decode thread (GrMobRuntime), off the main one (plan
// P5). Applying resolves positional paths against the live tree, so it runs
// where the tree is read, on the main thread. A payload that does not decode
// is therefore found before any of it lands: the tree stays as the previous
// pass left it, and the store asks Go for its own (N-133).

/**
 * What a decoder builds for one host: its node type [N] and style type [S].
 *
 * The app's is GrMobNode's companion (snapshot-state nodes, GrMobStyle);
 * android/verify's builds plain nodes and keeps each style as the map it
 * decoded to.
 */
interface GrMobNodeCodec<N, S> {
    /** One core.Node, from its decoded fields. Children are in order with null slots already dropped. */
    fun node(type: String, key: String, props: Map<String, Any?>, style: S?, children: List<N>): N

    /** Reads one core.Style value (an object or null) where [r] stands. */
    fun readStyle(r: GrMobJsonReader): S?
}

/**
 * One reconciler.Patch, decoded. Which of [node], [props], [style] and [slots]
 * is set follows [type]: a node for "add", "add-child" and "replace", props
 * for "update-props", a style for "update-style" (null being a style removed),
 * the new child list for "move-children", and none for the removals.
 */
class GrMobPatch<N, S>(
    val type: String,
    val path: String,
    val node: N? = null,
    val props: Map<String, Any?>? = null,
    val style: S? = null,
    val slots: List<GrMobSlot<N>>? = null,
)

/**
 * One entry of a move-children patch (reconcile.Slot): keep the child the
 * target has now at index [from], or, when [node] is set, put that new node
 * here. On the wire the first is a bare number and the second a node object.
 */
class GrMobSlot<N>(val from: Int, val node: N?)

/** Decodes Go's payloads. Any thread; throws GrMobJsonException on one that is not the expected shape. */
object GrMobPatches {
    /** A whole tree: the RenderInitial payload, or a node a patch carries. */
    fun <N, S> readTree(json: String, codec: GrMobNodeCodec<N, S>): N {
        val r = GrMobJsonReader(json)
        val node = readNode(r, codec)
        r.end()
        return node
    }

    /** One patch batch: a RenderAgain, push or Trigger* payload. */
    fun <N, S> readBatch(json: String, codec: GrMobNodeCodec<N, S>): List<GrMobPatch<N, S>> {
        val r = GrMobJsonReader(json)
        val out = ArrayList<GrMobPatch<N, S>>()
        r.readArray { out.add(readPatch(r, codec)) }
        r.end()
        return out
    }

    /**
     * One reconciler.Patch object.
     *
     * Changes is read by Type, which therefore has to come first. It does:
     * reconciler.Patch has no JSON tags, and encoding/json writes a struct's
     * fields in declaration order, Type then TargetID then Changes. A payload
     * that had them the other way round is not one Go wrote, and throws rather
     * than being guessed at.
     */
    private fun <N, S> readPatch(r: GrMobJsonReader, codec: GrMobNodeCodec<N, S>): GrMobPatch<N, S> {
        var type: String? = null
        var path: String? = null
        var node: N? = null
        var props: Map<String, Any?>? = null
        var style: S? = null
        var slots: List<GrMobSlot<N>>? = null
        r.readObject { name ->
            when (name) {
                "Type" -> type = r.readString()
                "TargetID" -> path = r.readString()
                "Changes" -> when (type ?: throw GrMobJsonException("a patch's Changes came before its Type", 0)) {
                    "update-props" -> props = readProps(r)
                    "update-style" -> style = codec.readStyle(r)
                    // A node-carrying patch with no node is dropped by the
                    // applier, as it always was (`changes as? JSONObject ?:
                    // return`); Go never sends one.
                    "add", "add-child", "replace" ->
                        if (r.peek() == '{') node = readNode(r, codec) else r.skipValue()
                    "move-children" -> slots = readSlots(r, codec)
                    else -> r.skipValue()
                }
                else -> r.skipValue()
            }
        }
        // org.json's getString threw on either key missing; so does this.
        return GrMobPatch(
            type = type ?: throw GrMobJsonException("a patch with no Type", 0),
            path = path ?: throw GrMobJsonException("a patch with no TargetID", 0),
            node = node,
            props = props,
            style = style,
            slots = slots,
        )
    }

    /**
     * A move-children patch's Changes: an array whose entries are each an
     * index (a child to keep) or a node object (a child to build). Anything
     * else in it is not something Go writes, and throws, so the batch is
     * refused whole and the tree is resynced rather than rearranged by a
     * guess. A Changes that is not an array at all decodes as no slots, which
     * the applier reports as drift.
     */
    private fun <N, S> readSlots(r: GrMobJsonReader, codec: GrMobNodeCodec<N, S>): List<GrMobSlot<N>>? {
        if (r.peek() != '[') {
            r.skipValue()
            return null
        }
        val out = ArrayList<GrMobSlot<N>>()
        r.readArray {
            if (r.peek() == '{') {
                out.add(GrMobSlot(-1, readNode(r, codec)))
            } else {
                val from = r.readValue() as? Int
                    ?: throw GrMobJsonException("a move-children slot that is neither an index nor a node", 0)
                out.add(GrMobSlot(from, null))
            }
        }
        return out
    }

    /**
     * One core.Node object (keys are the Go field names). Every field but Type
     * is `omitzero`, so an absent one is its zero: "", no props, no style, no
     * children.
     */
    fun <N, S> readNode(r: GrMobJsonReader, codec: GrMobNodeCodec<N, S>): N {
        var type = ""
        var key = ""
        var props: Map<String, Any?> = emptyMap()
        var style: S? = null
        var children: List<N> = emptyList()
        r.readObject { name ->
            when (name) {
                "Type" -> type = text(r.readValue())
                "Key" -> key = text(r.readValue())
                "Props" -> props = readProps(r)
                "Style" -> style = codec.readStyle(r)
                "Children" -> children = readChildren(r, codec)
                else -> r.skipValue()
            }
        }
        return codec.node(type, key, props, style, children)
    }

    /**
     * A Children array. Go's child slots can hold JSON null (a nil *Node);
     * they are skipped, as the reconciler's Diff treats nil slots as absent.
     * Anything else that is not an object is skipped too, which is what
     * optJSONObject did.
     */
    private fun <N, S> readChildren(r: GrMobJsonReader, codec: GrMobNodeCodec<N, S>): List<N> {
        if (r.peek() != '[') {
            r.skipValue()
            return emptyList()
        }
        val out = ArrayList<N>()
        r.readArray {
            if (r.peek() == '{') out.add(readNode(r, codec)) else r.skipValue()
        }
        return out
    }

    /** A props object as plain Kotlin maps, lists and scalars; anything not an object is no props. */
    @Suppress("UNCHECKED_CAST")
    fun readProps(r: GrMobJsonReader): Map<String, Any?> =
        r.readValue() as? Map<String, Any?> ?: emptyMap()

    /** org.json's optString on an already-read value: a String as is, null as "", anything else as its text. */
    private fun text(v: Any?): String = when (v) {
        null -> ""
        is String -> v
        else -> v.toString()
    }
}

/**
 * Applies decoded patch batches to a tree of [N].
 *
 * Patches are resolved against the *current* tree at apply time by walking the
 * positional path, so there is no stale path→node cache to drift after a
 * structural change. The ordering Go documents (patches applied in emitted
 * order; sibling removals arrive highest-index-first; a move-children comes
 * before every patch inside the children it rearranges, which address them
 * by their new index) is what makes the walk safe within a batch.
 *
 * Subclasses say where the root lives and how a node is edited; for the app
 * that is TreeStore, whose root and node fields are Compose snapshot state.
 * Threading is theirs to state; TreeStore's is the main thread.
 */
abstract class GrMobPatchApplier<N, S> {
    /** The mounted tree, or null before the first mount. */
    abstract val root: N?

    protected abstract fun replaceRoot(node: N)
    protected abstract fun childrenOf(node: N): MutableList<N>
    protected abstract fun setProps(node: N, props: Map<String, Any?>)
    protected abstract fun setStyle(node: N, style: S?)

    /** A warning, or with [error] an error; the app's goes to logcat. */
    protected abstract fun log(message: String, error: Throwable? = null)

    /**
     * Called when this tree is found to have drifted from Go's: a patch whose
     * path resolves to nothing, a payload that did not decode, or a patch that
     * threw. GrMobRuntime answers it with mobile.Resync, whose replace of
     * "root" puts Go's tree back (N-133). Patches are positional and
     * incremental, so a tree that is wrong once stays wrong; the log line that
     * used to say "the next full replace re-synchronizes" was true, but
     * nothing ever asked for one.
     */
    var onDrift: (() -> Unit)? = null

    /**
     * Once per drift, not once per symptom: the stale patches already queued
     * behind the one that dangled will dangle too, and each asking again
     * would only fetch the same tree again. Cleared by a replace of "root",
     * which is the answer (or a navigation, which resets it too).
     */
    private var resyncPending = false

    protected fun drifted() {
        if (resyncPending) return
        resyncPending = true
        onDrift?.invoke()
    }

    /** Mounts a whole tree: the initial render's. */
    fun mount(tree: N) {
        replaceRoot(tree)
    }

    /**
     * Applies one decoded batch. Null is a payload that did not decode, which
     * means a pass never arrived: nothing is applied and the tree has drifted.
     *
     * A patch that throws used to take the main-thread handler, and the app,
     * with it. The patches before it have landed, so the tree is part one pass
     * and part another: logged, and Go is asked for its own.
     */
    fun applyBatch(batch: List<GrMobPatch<N, S>>?) {
        if (batch == null) {
            drifted()
            return
        }
        try {
            for (p in batch) apply(p)
        } catch (e: Exception) {
            log("a patch threw; asking Go for its tree", e)
            drifted()
        }
    }

    private fun apply(p: GrMobPatch<N, S>) {
        val type = p.type
        val path = p.path
        when (type) {
            // A miss used to be silent here (a safe call), and an update is
            // the commonest patch, so most drift went unseen.
            "update-props" -> setProps(resolve(path) ?: return warn(type, path), p.props ?: emptyMap())

            "update-style" -> setStyle(resolve(path) ?: return warn(type, path), p.style)

            "replace" -> {
                val node = p.node ?: return
                val (parent, index) = parentOf(path) ?: run {
                    // Path is "root" itself: swap the whole tree. That is a
                    // resync's answer, so whatever had drifted is gone now.
                    if (path == ROOT) {
                        replaceRoot(node)
                        resyncPending = false
                    } else {
                        warn(type, path)
                    }
                    return
                }
                val children = childrenOf(parent)
                if (index in children.indices) children[index] = node
                else warn(type, path)
            }

            // "add" targets the slot the node should occupy; "add-child"
            // targets the parent and always appends. Both reduce to an insert
            // clamped to the current child count.
            "add" -> {
                val node = p.node ?: return
                val (parent, index) = parentOf(path) ?: return warn(type, path)
                val children = childrenOf(parent)
                children.add(index.coerceIn(0, children.size), node)
            }
            "add-child" -> {
                val node = p.node ?: return
                val parent = resolve(path) ?: return warn(type, path)
                childrenOf(parent).add(node)
            }

            "remove", "remove-child" -> {
                val (parent, index) = parentOf(path) ?: return warn(type, path)
                val children = childrenOf(parent)
                if (index in children.indices) children.removeAt(index)
                else warn(type, path)
            }

            // The target's new child list, whole: each slot keeps a child
            // it has now (by index into the list as it stands) or brings a
            // new node, and a child no slot keeps is gone. Every patch after
            // this one that reaches into these children is addressed by the
            // new list, which is why it is assigned in one step.
            //
            // A kept child is the same N instance, so its Compose state (the
            // snapshot fields, and the composition under key(child.key))
            // moves with it rather than being rebuilt as a replace would.
            //
            // The slots are checked before the list changes: an index out of
            // range, or one kept twice, means the trees disagree, and the
            // list is left as it was for the resync to replace.
            "move-children" -> {
                val slots = p.slots ?: return warn(type, path)
                val parent = resolve(path) ?: return warn(type, path)
                val children = childrenOf(parent)
                val kept = BooleanArray(children.size)
                val next = ArrayList<N>(slots.size)
                for (s in slots) {
                    val built = s.node
                    if (built != null) {
                        next.add(built)
                        continue
                    }
                    if (s.from !in children.indices || kept[s.from]) return warn(type, path)
                    kept[s.from] = true
                    next.add(children[s.from])
                }
                children.clear()
                children.addAll(next)
            }

            else -> warn(type, path)
        }
    }

    /** Walks a positional path ("root/0/2") to its node, or null if it dangles. */
    private fun resolve(path: String): N? {
        var node = root ?: return null
        if (path == ROOT) return node
        for (seg in path.removePrefix("$ROOT/").split('/')) {
            val idx = seg.toIntOrNull() ?: return null
            node = childrenOf(node).getOrNull(idx) ?: return null
        }
        return node
    }

    /** Resolves a path to (parent node, child index); null for "root" or a dangling path. */
    private fun parentOf(path: String): Pair<N, Int>? {
        val cut = path.lastIndexOf('/')
        if (cut < 0) return null
        val index = path.substring(cut + 1).toIntOrNull() ?: return null
        val parent = resolve(path.substring(0, cut)) ?: return null
        return parent to index
    }

    private fun warn(type: String, path: String) {
        // A dangling patch means the Go and host trees disagree: log loudly
        // rather than crash, and ask Go for its tree (drifted).
        log("patch $type could not resolve $path")
        drifted()
    }

    private companion object {
        const val ROOT = "root"
    }
}
