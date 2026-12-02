package com.grmob.runtime

// Android's patch applier, replayed against Go (plan R9m).
//
// Until GrMobPatches.kt existed, nothing executed TreeStore.kt's patch walk:
// it imported Compose and android.util.Log, so this harness could not compile
// it, and the Android build only proved it parsed. ios/verify had replayed the
// Swift store against Go's own transcript all along. The walk now lives in a
// file that imports nothing, generic over the node type, and TreeStore is the
// Compose leaf of it. This file is the other leaf: nodes that are plain
// classes, styles kept as the maps they decode to.
//
// Three things are checked, all through the runtime's own code:
//
//   checkJson     GrMobJsonReader against Go's json.Decoder (replay.go's
//                 table), and GrMobJsonFields against org.json's coercions
//   checkReplay   the transcript: mount Initial, apply every step, arrive at
//                 Final, and never report drift on the way; then the same for
//                 the structural transcript, whose steps add, remove and
//                 replace nodes (the recording only updates them)
//   checkResync   N-133's drift handling, which before this compiled, linted,
//                 and ran nowhere: a node-sized hole asks for a resync once,
//                 and Go's answer puts the tree back (ios/verify's checkResync
//                 is the model)
//
// What is not reached is the Compose leaf itself: that a node's fields are
// snapshot state, and GrMobStyle.read's decode of a style. Those are
// TreeStore's four one-line overrides and GrMobStyle's field table, which
// sources.sh compiles; the protocol they plug into is what runs here.

/** One case from replay.go: a document and what Go reads from it, or a document Go refuses. */
data class JsonCase(val name: String, val json: String, val want: Any?, val fails: Boolean = false)

/** A node as the harness builds it: the same five fields GrMobNode has, without the snapshot state. */
class PlainNode(
    val type: String,
    val key: String,
    var props: Map<String, Any?>,
    var style: Map<String, Any?>?,
    val children: MutableList<PlainNode>,
)

/** The harness's codec: plain nodes, and each style kept as the map it decoded to. */
object PlainCodec : GrMobNodeCodec<PlainNode, Map<String, Any?>> {
    override fun node(
        type: String,
        key: String,
        props: Map<String, Any?>,
        style: Map<String, Any?>?,
        children: List<PlainNode>,
    ) = PlainNode(type, key, props, style, children.toMutableList())

    /**
     * The style as its map, with an empty one read as none. reconcile's
     * wireStyle sends {} for a style a node has lost, which every host reads
     * as every property unset, the state a node with no Style is in; the
     * final tree simply omits it. Without this the two would differ only in
     * spelling. (TreeStore's GrMobStyle.read makes a default GrMobStyle of
     * {}, which the renderer reads as it reads none.)
     */
    @Suppress("UNCHECKED_CAST")
    override fun readStyle(r: GrMobJsonReader): Map<String, Any?>? =
        (r.readValue() as? Map<String, Any?>)?.takeIf { it.isNotEmpty() }
}

/**
 * The harness's applier: [GrMobPatchApplier]'s whole protocol over plain
 * nodes. It counts the resyncs it asks for, and keeps what it logged, so a
 * faithful replay can be held to saying nothing at all.
 */
class PlainTree : GrMobPatchApplier<PlainNode, Map<String, Any?>>() {
    override var root: PlainNode? = null
        private set
    var asked = 0
    val logged = mutableListOf<String>()

    init {
        onDrift = { asked++ }
    }

    override fun replaceRoot(node: PlainNode) {
        root = node
    }

    override fun childrenOf(node: PlainNode): MutableList<PlainNode> = node.children

    override fun setProps(node: PlainNode, props: Map<String, Any?>) {
        node.props = props
    }

    override fun setStyle(node: PlainNode, style: Map<String, Any?>?) {
        node.style = style
    }

    override fun log(message: String, error: Throwable?) {
        logged.add(if (error != null) "$message: $error" else message)
    }

    fun mount(json: String) = mount(GrMobPatches.readTree(json, PlainCodec))

    fun apply(json: String) = applyBatch(GrMobPatches.readBatch(json, PlainCodec))
}

/**
 * Structural equality, reported as per-path differences so a failure names the
 * node that diverged instead of dumping two trees. Props and styles compare by
 * Map equality, which is deep and, for numbers, typed: an Int 3 is not a
 * Double 3.0, which is the distinction the reader is held to keeping.
 */
fun diffTrees(got: PlainNode?, want: PlainNode?, path: String, into: MutableList<String>) {
    if (got == null || want == null) {
        if ((got == null) != (want == null)) {
            into.add("$path: one side is missing (got ${if (got == null) "nil" else "node"}, want ${if (want == null) "nil" else "node"})")
        }
        return
    }
    if (got.type != want.type) into.add("$path: type ${got.type} != ${want.type}")
    if (got.key != want.key) into.add("$path: key ${got.key} != ${want.key}")
    if (got.props != want.props) into.add("$path: props ${got.props} != ${want.props}")
    if (got.style != want.style) into.add("$path: style ${got.style} != ${want.style}")
    if (got.children.size != want.children.size) {
        into.add("$path: child count ${got.children.size} != ${want.children.size}")
        return
    }
    for (i in got.children.indices) diffTrees(got.children[i], want.children[i], "$path/$i", into)
}

/** Reads a whole document as a value, or names the exception it threw. */
private fun readDocument(json: String): Result<Any?> = runCatching {
    val r = GrMobJsonReader(json)
    val v = r.readValue()
    r.end()
    v
}

/**
 * GrMobJsonReader against Go's reading of each document, then the decoder's
 * refusals, then GrMobJsonFields against org.json's coercions.
 *
 * A refusal must be a GrMobJsonException and nothing else: an index out of
 * bounds would be a refusal too, but an accidental one, which is the reader
 * walking off the end of its input.
 */
fun checkJson(cases: List<JsonCase>): List<String> {
    val problems = mutableListOf<String>()
    for (c in cases) {
        val got = readDocument(c.json)
        if (c.fails) {
            val e = got.exceptionOrNull()
            when {
                e == null -> problems.add("${c.name}: read ${got.getOrNull()}, but Go refuses it")
                e !is GrMobJsonException -> problems.add("${c.name}: refused with $e, not a GrMobJsonException")
            }
            continue
        }
        got.fold(
            onSuccess = { v ->
                if (v != c.want) {
                    problems.add("${c.name}: read $v (${v?.javaClass?.simpleName}), Go ${c.want} (${c.want?.javaClass?.simpleName})")
                }
            },
            onFailure = { e -> problems.add("${c.name}: threw $e") },
        )
    }

    // The decoder's own refusals: the payloads a store must not apply. Each is
    // a GrMobJsonException, which TreeStore turns into "did not decode", a
    // drift, and a resync; never a crash out of the decode thread.
    val refusals = listOf(
        // What render.renderJSON used to send when a pass would not encode.
        "an error report where a batch belongs" to """{"error":"failed to encode JSON"}""",
        // reconciler.Patch writes Type first; Changes cannot be read without it.
        "Changes before Type" to """[{"TargetID":"root","Changes":null,"Type":"remove"}]""",
        "a patch with no Type" to """[{"TargetID":"root/0","Changes":null}]""",
        "a patch with no TargetID" to """[{"Type":"remove","Changes":null}]""",
        "a batch cut short" to """[{"Type":"remove","TargetID":"root/0","Changes":null}""",
    )
    for ((name, json) in refusals) {
        val e = runCatching { GrMobPatches.readBatch(json, PlainCodec) }.exceptionOrNull()
        if (e !is GrMobJsonException) problems.add("readBatch of $name: ${e ?: "decoded"}, want a GrMobJsonException")
    }

    // Child slots: Go's nil *Node arrives as null and is no child at all, as
    // in the reconciler's Diff; so is anything else that is not an object.
    val node = GrMobPatches.readTree(
        """{"Type":"Column","Children":[null,{"Type":"Text","Key":"a"},7,{"Type":"Text","Key":"b"}]}""",
        PlainCodec,
    )
    if (node.children.map { it.key } != listOf("a", "b")) {
        problems.add("null and non-object child slots: kept ${node.children.map { it.key }}, want [a, b]")
    }
    // Every omitzero field absent is every field at its zero.
    val bare = GrMobPatches.readTree("""{"Type":"Spacer"}""", PlainCodec)
    if (bare.key != "" || bare.props.isNotEmpty() || bare.style != null || bare.children.isNotEmpty()) {
        problems.add("a node with only a Type did not decode to zeros")
    }

    // GrMobJsonFields, held to org.json's rules (JSONObject.opt* via its JSON
    // helper): these are what GrMobStyle's decoder has always been read with.
    val f = GrMobJsonFields(
        mapOf(
            "int" to 3, "double" to 2.9, "negative" to -2.9, "long" to 5_000_000_000L,
            "numeric" to "7.9", "word" to "seven", "yes" to "TRUE", "no" to "False",
            "bool" to true, "obj" to mapOf("a" to 1), "list" to listOf(1), "nil" to null,
        ),
    )
    fun expect(what: String, got: Any?, want: Any?) {
        if (got != want) problems.add("GrMobJsonFields.$what gave $got, org.json $want")
    }
    expect("optInt(double)", f.optInt("double", -1), 2)
    expect("optInt(negative)", f.optInt("negative", -1), -2)
    expect("optInt(long)", f.optInt("long", -1), 5_000_000_000L.toInt())
    expect("optInt(numeric string)", f.optInt("numeric", -1), 7)
    expect("optInt(word)", f.optInt("word", -1), -1)
    expect("optInt(missing)", f.optInt("missing", -1), -1)
    expect("optDouble(int)", f.optDouble("int", -1.0), 3.0)
    expect("optDouble(numeric string)", f.optDouble("numeric", -1.0), 7.9)
    expect("optDouble(bool)", f.optDouble("bool", -1.0), -1.0)
    expect("optString(int)", f.optString("int"), "3")
    expect("optString(double)", f.optString("double"), "2.9")
    expect("optString(bool)", f.optString("bool"), "true")
    expect("optString(missing)", f.optString("missing"), "")
    expect("optString(null)", f.optString("nil"), "")
    expect("optBoolean(TRUE)", f.optBoolean("yes", false), true)
    expect("optBoolean(False)", f.optBoolean("no", true), false)
    expect("optBoolean(word)", f.optBoolean("word", true), true)
    expect("optBoolean(int)", f.optBoolean("int", false), false)
    expect("optJSONObject(obj) is an object", f.optJSONObject("obj")?.optInt("a", -1), 1)
    expect("optJSONObject(list)", f.optJSONObject("list"), null)
    return problems
}

/**
 * The transcript: mount, apply every step, compare with Go's final tree. A
 * faithful replay must also say nothing: no resync asked for, nothing logged.
 * A drift reported on a transcript Go recorded is a false alarm the store
 * would act on in every app.
 *
 * With [after] (Go's tree after each step, where the fixture knows it) the
 * tree is compared at every step too. The final comparison alone can be
 * blind: a later replace of a subtree, or of the root, overwrites an earlier
 * step's mistake before anything looks at it.
 */
fun checkReplay(initial: String, steps: List<String>, final: String, after: List<String> = emptyList()): List<String> {
    val problems = mutableListOf<String>()
    if (after.isNotEmpty() && after.size != steps.size) {
        return listOf("${after.size} trees for ${steps.size} steps; the fixture must give one per step")
    }
    val tree = PlainTree()
    tree.mount(initial)
    if (tree.root == null) return listOf("the initial tree did not mount")
    for ((i, step) in steps.withIndex()) {
        try {
            tree.apply(step)
        } catch (e: GrMobJsonException) {
            problems.add("step $i did not decode: ${e.message}")
            return problems
        }
        if (after.isNotEmpty()) {
            diffTrees(tree.root, GrMobPatches.readTree(after[i], PlainCodec), "after step $i: root", problems)
            if (problems.isNotEmpty()) return problems
        }
    }
    diffTrees(tree.root, GrMobPatches.readTree(final, PlainCodec), "root", problems)
    if (tree.asked > 0) problems.add("a faithful replay asked for a resync ${tree.asked} time(s)")
    tree.logged.forEach { problems.add("a faithful replay logged: $it") }
    return problems
}

/**
 * "add", which no rendered tree produces any more: the diff emits it only for
 * a nil child slot, and core.renderAll drops nils (plan R9c). It is still
 * Go's patch type and the applier still answers it, so the rule is held here
 * by hand: insert at the slot, clamped to the child count.
 */
fun checkAdd(): List<String> {
    val problems = mutableListOf<String>()
    val tree = PlainTree()
    tree.mount("""{"Type":"Column","Children":[{"Type":"Text","Key":"a"},{"Type":"Text","Key":"c"}]}""")
    tree.apply("""[{"Type":"add","TargetID":"root/1","Changes":{"Type":"Text","Key":"b"}}]""")
    tree.apply("""[{"Type":"add","TargetID":"root/9","Changes":{"Type":"Text","Key":"z"}}]""")
    val keys = tree.root?.children?.map { it.key }
    if (keys != listOf("a", "b", "c", "z")) problems.add("add at root/1 then root/9 gave $keys, want [a, b, c, z]")
    if (tree.asked != 0) problems.add("an add that resolves was reported as drift")
    return problems
}

/**
 * The store's half of a resync (N-133, the plan's R4), as ios/verify's
 * checkResync holds the Swift store to it.
 *
 * A shell whose tree has drifted, then the rest of the transcript: the store
 * must notice (a later patch dangles), ask once however many patches dangle,
 * and come back to Go's final tree when the answer, one replace of "root"
 * carrying that tree, is applied. After that a new drift must ask again.
 *
 * The drift is one node missing from the mounted tree, as a misapplied patch
 * would leave it, tried node by node in tree order until a later patch reaches
 * into the gap. (A skipped batch or patch was tried on the iOS side first and
 * left nothing dangling: every later patch still resolved, onto the wrong
 * node. That is the mechanism's stated limit, and why the drift is a hole.)
 *
 * Returns the problems and, when there are none, the hole that was used.
 */
fun checkResync(initial: String, steps: List<String>, final: String): Pair<List<String>, String?> {
    val want = GrMobPatches.readTree(final, PlainCodec)
    val answer = """[{"Type":"replace","TargetID":"root","Changes":$final}]"""

    // A payload that did not decode (TreeStore hands the applier null) is a
    // drift by itself, asked about once however many follow, and the
    // resync's replace clears it.
    val undecoded = PlainTree()
    undecoded.mount(initial)
    undecoded.applyBatch(null)
    undecoded.applyBatch(null)
    if (undecoded.asked != 1) {
        return listOf("two batches that did not decode asked for ${undecoded.asked} resyncs; once per drift") to null
    }
    undecoded.apply(answer)
    undecoded.applyBatch(null)
    if (undecoded.asked != 2) return listOf("after the resync's replace, a batch that did not decode did not ask again") to null

    // Every node path in the initial tree but the root, in tree order.
    val paths = mutableListOf<String>()
    fun collect(node: PlainNode, path: String) {
        for ((i, child) in node.children.withIndex()) {
            val p = "$path/$i"
            paths.add(p)
            collect(child, p)
        }
    }
    collect(GrMobPatches.readTree(initial, PlainCodec), "root")

    for (hole in paths) {
        val tree = PlainTree()
        tree.mount(initial)
        tree.apply("""[{"Type":"remove","TargetID":"$hole","Changes":null}]""")
        if (tree.asked != 0) return listOf("removing $hole, which exists, was reported as drift") to null
        for (step in steps) tree.apply(step)
        if (tree.asked == 0) continue
        if (tree.asked != 1) {
            return listOf("without the node at $hole the store asked for a resync ${tree.asked} times; once per drift") to null
        }
        tree.apply(answer)
        val problems = mutableListOf<String>()
        diffTrees(tree.root, want, "root", problems)
        if (problems.isNotEmpty()) {
            return (listOf("without the node at $hole, ${problems.size} difference(s) after the resync") + problems) to null
        }
        // The replace cleared the flag: a later drift asks again.
        tree.apply("""[{"Type":"remove","TargetID":"root/99","Changes":null}]""")
        if (tree.asked != 2) return listOf("after the resync's replace a new drift did not ask again") to null
        return emptyList<String>() to hole
    }
    return listOf("no node's absence left a later patch dangling, so nothing exercised a resync") to null
}

/** The three checks, reported as Harness.kt reports the rest; exits on the first failure. */
fun runReplayChecks() {
    // Guards on the generated tables, as every table here has: one that
    // arrives empty passes every assertion.
    if (jsonCases.size < 40) fail("only ${jsonCases.size} JSON cases were generated")
    if (transcriptSteps.size < 5) fail("only ${transcriptSteps.size} transcript steps were generated")

    val jsonProblems = checkJson(jsonCases)
    if (jsonProblems.isNotEmpty()) fail("the Kotlin JSON reader disagrees with Go:", jsonProblems)
    println("OK: ${jsonCases.size} JSON documents read as Go reads them, or are refused as Go refuses them")

    val replayProblems = checkReplay(transcriptInitial, transcriptSteps, transcriptFinal)
    if (replayProblems.isNotEmpty()) fail("the Kotlin patch applier disagrees with Go's transcript:", replayProblems)
    println("OK: ${transcriptSteps.size} patch batches applied; the tree matches Go's final render")

    // The bridge transcript only updates props and styles (the demo app
    // switches tabs by props), so the shape-changing patches come from the
    // fixture's structural transcript: reconcile.Diff between built trees.
    if (structuralSteps.size < 5) fail("only ${structuralSteps.size} structural steps were generated")
    val structuralProblems = checkReplay(structuralInitial, structuralSteps, structuralFinal, structuralAfter) + checkAdd()
    if (structuralProblems.isNotEmpty()) fail("the Kotlin patch applier disagrees with Go's diffs:", structuralProblems)
    println("OK: ${structuralSteps.size} reconciler diffs that add, remove, replace and move nodes, the root included, arrive at Go's tree")

    val (resyncProblems, hole) = checkResync(transcriptInitial, transcriptSteps, transcriptFinal)
    if (resyncProblems.isNotEmpty()) fail("the Kotlin store's resync is wrong:", resyncProblems)
    println("OK: a replay without the node at $hole asks for a resync once and matches Go's tree after it; a faithful one never asks")
}

private fun fail(headline: String, problems: List<String> = emptyList()): Nothing {
    System.err.println("FAIL: $headline")
    problems.forEach { System.err.println("  $it") }
    kotlin.system.exitProcess(1)
}
