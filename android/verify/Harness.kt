package com.grmob.runtime

// The picker menu, checked as behaviour rather than as source text.
//
// A `DropdownMenu`'s content is a composable lambda. Nothing outside an
// Android device can open one and read back which rows are headings, which
// refuse a tap, or which value each one dispatches — so three facts about that
// menu rested entirely on mobile/verify reading Renderer.kt as text and
// finding the right substrings in it. That is the same position the iOS side
// was in before ios/verify, and the same answer applies: GrMobSelectMenu.kt
// imports nothing at all, so the decision the menu is a direct drawing of is a
// function from a list of maps to a list of data classes, and a plain JVM can
// run it.
//
// This is that runner. It was the last of the four renderers whose
// transliteration nothing executed.
//
// What it does *not* reach is the drawing: the lines that hand `item.label` to
// a Text, `item.isDisabled` to `enabled`, and `item.value` to `textChanged`.
// mobile/verify still reads those as text, and that is now the whole of what
// it reads — exactly the split ios/verify left behind.
//
// The expectations come from Go. gen.go computes them with
// core.SelectMenuSections over the shared case table (internal/menufixture),
// so what is compared here is the *transliteration*, which is the thing that
// can drift.

/** One case from gen.go: an option list and the menu Go says it becomes. */
data class MenuCase(
    val name: String,
    val options: List<Map<String, Any?>>,
    val want: List<WantSection>,
)

/**
 * core.SelectMenuSection, generated.
 *
 * [first] is carried explicitly so the Kotlin section's own computed property
 * is compared rather than assumed — it is the key that tells two runs sharing
 * a heading apart.
 */
data class WantSection(
    val heading: String,
    val first: Int,
    val disabled: Boolean,
    val items: List<WantItem>,
)

/** core.SelectMenuItem, generated. */
data class WantItem(
    val index: Int,
    val value: String,
    val label: String,
    val disabled: Boolean,
)

/**
 * Runs every case through [grMobMenuSections] and reports each difference as
 * its own line, naming the case and the position.
 *
 * One line per property rather than a dump of two structures: a failure here
 * should say which property broke, because the fix is a different one for each
 * of them.
 */
fun checkSelectMenu(cases: List<MenuCase>): List<String> {
    val problems = mutableListOf<String>()

    for (c in cases) {
        val got = grMobMenuSections(c.options)

        if (got.size != c.want.size) {
            problems.add("${c.name}: ${got.size} sections, Go says ${c.want.size}")
            continue
        }
        got.zip(c.want).forEachIndexed { i, (g, w) ->
            if (g.heading != w.heading) {
                problems.add("${c.name} section $i: heading \"${g.heading}\", Go says \"${w.heading}\"")
            }
            // The key a run is identified by. Two runs may share a heading, so
            // this is the only thing that can tell them apart.
            if (g.first != w.first) {
                problems.add("${c.name} section $i: first ${g.first}, Go says ${w.first}")
            }
            // core.SelectOption.GroupDisabled, resolved. The dangerous wrong
            // answer is reading the declaration when the run is *opened*,
            // which passes every case whose first option carries it — hence
            // the fixture case that puts it on the last one.
            if (g.isDisabled != w.disabled) {
                problems.add("${c.name} section $i: disabled ${g.isDisabled}, Go says ${w.disabled}")
            }
            if (g.items.size != w.items.size) {
                problems.add("${c.name} section $i: ${g.items.size} options, Go says ${w.items.size}")
                return@forEachIndexed
            }
            g.items.zip(w.items).forEachIndexed { j, (gi, wi) ->
                val where = "${c.name} section $i option $j"
                if (gi.index != wi.index) {
                    problems.add("$where: index ${gi.index}, Go says ${wi.index}")
                }
                // The value is what goes up to Go when the row is tapped. The
                // dangerous wrong answer is the label, which would work in
                // every test whose labels happen to equal its values.
                if (gi.value != wi.value) {
                    problems.add("$where: value \"${gi.value}\", Go says \"${wi.value}\"")
                }
                if (gi.label != wi.label) {
                    problems.add("$where: label \"${gi.label}\", Go says \"${wi.label}\"")
                }
                if (gi.isDisabled != wi.disabled) {
                    problems.add("$where: disabled ${gi.isDisabled}, Go says ${wi.disabled}")
                }
            }
        }
    }
    return problems
}

// --- The accessibility value range -----------------------------------------
//
// The second transliteration this harness runs, and it arrived the same way
// the first did. core.ValueRange.Progress decides what three wire strings
// amount to — a determinate bar, ARIA's indeterminate one, an empty range, or
// no numeric claim — and GrMobProgress.kt is that decision in Kotlin.
//
// It used to be a three-way branch inside `grMobValue`, an extension on
// SemanticsPropertyReceiver, so nothing off-device could reach it: what
// checked it was mobile/verify looking for the word `Indeterminate` somewhere
// in GrMobStyle.kt, which is a check that the word is present and not that the
// branch reaches it on the right condition.
//
// What this does not reach is the assignment — the two lines that hand the
// reading to ProgressBarRangeInfo. mobile/verify still reads those as text,
// which is the same split GrMobSelectMenu.kt's drawing is left in.

/** One case from gen.go: a wire range and the reading Go says it has. */
data class ProgressCase(
    val name: String,
    val now: String,
    val min: String,
    val max: String,
    val text: String,
    val want: WantProgress,
)

/** core.Progress, generated. */
data class WantProgress(
    val reading: String,
    val now: Float,
    val min: Float,
    val max: Float,
)

/**
 * Runs every case through [grMobProgressNumber] and [grMobProgressOf] — the
 * parse and the decision, in that order, because that is the order a renderer
 * applies them and the parse is half of what can go wrong.
 *
 * The numbers are compared exactly rather than within a tolerance. Both sides
 * are parsing the same decimal string and neither does arithmetic on it, so a
 * difference here is a different *rule*, not a different rounding — and Go
 * emits the literals with shortest round-tripping precision so a Float can
 * hold them.
 */
fun checkProgress(cases: List<ProgressCase>): List<String> {
    val problems = mutableListOf<String>()

    for (c in cases) {
        val got = grMobProgressOf(
            grMobProgressNumber(c.now),
            grMobProgressNumber(c.min),
            grMobProgressNumber(c.max),
        )
        val where = "${c.name} (now=\"${c.now}\" min=\"${c.min}\" max=\"${c.max}\")"

        if (got.reading != c.want.reading) {
            problems.add("$where: reading \"${got.reading}\", Go says \"${c.want.reading}\"")
            // The numbers only mean anything under an agreed reading, so a
            // disagreement here would report three more differences that are
            // all the same one.
            continue
        }
        if (got.now != c.want.now) {
            problems.add("$where: now ${got.now}, Go says ${c.want.now}")
        }
        if (got.min != c.want.min) {
            problems.add("$where: min ${got.min}, Go says ${c.want.min}")
        }
        if (got.max != c.want.max) {
            problems.add("$where: max ${got.max}, Go says ${c.want.max}")
        }
    }
    return problems
}

fun main() {
    // A guard on the fixture itself. The table is generated by another
    // program, and an empty one would make every assertion above vacuous while
    // reporting success.
    if (menuCases.size < 6) {
        System.err.println("FAIL: only ${menuCases.size} menu cases were generated")
        kotlin.system.exitProcess(1)
    }

    val problems = checkSelectMenu(menuCases)
    if (problems.isNotEmpty()) {
        System.err.println("FAIL: the Kotlin picker menu disagrees with Go:")
        problems.forEach { System.err.println("  $it") }
        kotlin.system.exitProcess(1)
    }
    println("OK: ${menuCases.size} picker menus match Go's decomposition")

    // The same guard, for the same reason: a table generated by another
    // program can arrive empty, and an empty one passes every assertion.
    if (progressCases.size < 12) {
        System.err.println("FAIL: only ${progressCases.size} value ranges were generated")
        kotlin.system.exitProcess(1)
    }

    val valueProblems = checkProgress(progressCases)
    if (valueProblems.isNotEmpty()) {
        System.err.println("FAIL: the Kotlin value range disagrees with Go:")
        valueProblems.forEach { System.err.println("  $it") }
        kotlin.system.exitProcess(1)
    }
    println("OK: ${progressCases.size} value ranges match Go's reading")

    // And again for the canvas table.
    if (canvasCases.size < 6) {
        System.err.println("FAIL: only ${canvasCases.size} canvas cases were generated")
        kotlin.system.exitProcess(1)
    }

    val canvasProblems = checkCanvas(canvasCases)
    if (canvasProblems.isNotEmpty()) {
        System.err.println("FAIL: the Kotlin canvas geometry disagrees with Go:")
        canvasProblems.forEach { System.err.println("  $it") }
        kotlin.system.exitProcess(1)
    }
    println("OK: ${canvasCases.size} canvas drawings map and decode as Go's do")

    // And for the canvas text placements.
    if (canvasTextCases.size < 8) {
        System.err.println("FAIL: only ${canvasTextCases.size} canvas text cases were generated")
        kotlin.system.exitProcess(1)
    }

    val textProblems = checkCanvasText(canvasTextCases)
    if (textProblems.isNotEmpty()) {
        System.err.println("FAIL: the Kotlin canvas text placement disagrees with Go:")
        textProblems.forEach { System.err.println("  $it") }
        kotlin.system.exitProcess(1)
    }
    println("OK: ${canvasTextCases.size} canvas texts are placed as Go places them")

    // And for the text-edit rebase.
    if (rebaseCases.size < 10) {
        System.err.println("FAIL: only ${rebaseCases.size} rebase cases were generated")
        kotlin.system.exitProcess(1)
    }

    val rebaseProblems = checkRebase(rebaseCases)
    if (rebaseProblems.isNotEmpty()) {
        System.err.println("FAIL: the Kotlin text-edit rebase disagrees with Go:")
        rebaseProblems.forEach { System.err.println("  $it") }
        kotlin.system.exitProcess(1)
    }
    println("OK: ${rebaseCases.size} rewrites replay the typing and place the caret as Go's reference does")

    // And for the caret a plain field keeps across a write.
    if (carryCases.size < 8) {
        System.err.println("FAIL: only ${carryCases.size} caret-carry cases were generated")
        kotlin.system.exitProcess(1)
    }
    val carryProblems = carryCases.mapNotNull { c ->
        val got = carryCaret(c.before, c.after, c.caret)
        if (got == c.want) null else "${c.name}: carryCaret gave $got, Go ${c.want}"
    }
    if (carryProblems.isNotEmpty()) {
        System.err.println("FAIL: the Kotlin caret carry disagrees with Go:")
        carryProblems.forEach { System.err.println("  $it") }
        kotlin.system.exitProcess(1)
    }
    println("OK: ${carryCases.size} writes into a focused field carry the caret as Go's reference does")

    // And for the data: URIs core.Image hands Coil.
    if (dataUriCases.size < 20) {
        System.err.println("FAIL: only ${dataUriCases.size} data: URI cases were generated")
        kotlin.system.exitProcess(1)
    }
    val dataUriProblems = checkDataUri(dataUriCases)
    if (dataUriProblems.isNotEmpty()) {
        System.err.println("FAIL: the Kotlin data: URI decoder disagrees with Go:")
        dataUriProblems.forEach { System.err.println("  $it") }
        kotlin.system.exitProcess(1)
    }
    println("OK: ${dataUriCases.size} data: image srcs decode to the bytes Go's base64 and url give")

    // And for a core.List's lazy keys (N-137 d). Hand-written rather than
    // generated: the rule has no Go counterpart, since only the host flattens
    // For groups into one list.
    val lazyKeyProblems = checkLazyKeys()
    if (lazyKeyProblems.isNotEmpty()) {
        System.err.println("FAIL: a core.List's lazy keys are not what LazyColumn needs:")
        lazyKeyProblems.forEach { System.err.println("  $it") }
        kotlin.system.exitProcess(1)
    }
    println("OK: a core.List's lazy keys are unique across its For groups and unchanged without a repeat")

    // And the patch applier, against Go's own transcript (plan R9m): the JSON
    // reader, the replay, and the resync. See Replay.kt.
    runReplayChecks()
}

/**
 * Holds [grMobLazyKeys] to its contract: every key distinct (LazyColumn throws
 * on a repeat), a list with no repeat keyed exactly as before, and a repeat
 * told apart by its occurrence.
 */
fun checkLazyKeys(): List<String> {
    val problems = mutableListOf<String>()
    val cases = listOf(
        // Two For groups keyed by the same message IDs, flattened: the shape
        // that made LazyColumn throw.
        listOf("m1", "m2", "m1", "m2") to listOf<Any>("m1", "m2", Pair("m1", 1), Pair("m2", 1)),
        // No repeat: the keys GrMobList always gave.
        listOf("a", "b", "c") to listOf<Any>("a", "b", "c"),
        // Unkeyed rows stay positional, and an Int never meets a String.
        listOf("", "0", "") to listOf<Any>(0, "0", 2),
        // A third copy, and a real key spelled like a repeat's would be.
        listOf("k", "k", "k", "k~1") to listOf<Any>("k", Pair("k", 1), Pair("k", 2), "k~1"),
        listOf<String>() to listOf<Any>(),
    )
    for ((keys, want) in cases) {
        val got = grMobLazyKeys(keys)
        if (got != want) problems.add("keys $keys gave $got, want $want")
        if (got.toSet().size != got.size) problems.add("keys $keys gave a repeated key: $got")
    }
    return problems
}

/** One case from datauri.go: a core.Image src and Go's bytes for it, null when it must not decode. */
data class DataUriCase(
    val name: String,
    val src: String,
    val want: List<Int>?,
)

/**
 * Runs each case through [grMobDataUriBytes], and through [grMobImageModel]
 * for the half of the contract the bytes alone do not show: a src that is not
 * a data: URI goes to Coil unchanged, and one that is goes as the same bytes.
 */
fun checkDataUri(cases: List<DataUriCase>): List<String> {
    val problems = mutableListOf<String>()
    for (c in cases) {
        val got = grMobDataUriBytes(c.src)?.map { it.toInt() and 0xFF }
        if (got != c.want) {
            problems += "${c.name}: decoded ${got?.size ?: "null"} bytes ${got?.take(8)}, Go ${c.want?.size ?: "null"} bytes ${c.want?.take(8)}"
        }
        val model = grMobImageModel(c.src)
        val data = isDataUri(c.src)
        when {
            !data && model != c.src -> problems += "${c.name}: a non-data src was not passed through"
            data && c.want == null && model != null -> problems += "${c.name}: an undecodable data: src gave a model"
            data && c.want != null && (model as? ByteArray)?.map { it.toInt() and 0xFF } != c.want ->
                problems += "${c.name}: the model is not the decoded bytes"
        }
    }
    return problems
}

/**
 * One case from internal/rebasefixture: a rewrite arriving at a focused field,
 * and the text and caret Go's reference gives. The rule runs on the host
 * alone, which is why its only executable statement outside the two hosts is
 * that Go package.
 */
data class RebaseCase(
    val name: String,
    val basis: String,
    val local: String,
    val rewrite: String,
    val caret: Int,
    val want: String,
    val wantCaret: Int,
)

/** One case from rebasefixture.CarryCases: a write into a focused plain field. */
data class CarryCase(
    val name: String,
    val before: String,
    val after: String,
    val caret: Int,
    val want: Int,
)

/** Runs each case through [rebaseEdit] and [rebaseCaret]. */
fun checkRebase(cases: List<RebaseCase>): List<String> {
    val problems = ArrayList<String>()
    for (c in cases) {
        val got = rebaseEdit(c.basis, c.local, c.rewrite)
        if (got != c.want) problems.add("${c.name}: rebaseEdit gave \"$got\", Go \"${c.want}\"")
        val caret = rebaseCaret(c.basis, c.local, c.rewrite, c.caret)
        if (caret != c.wantCaret) problems.add("${c.name}: rebaseCaret gave $caret, Go ${c.wantCaret}")
    }
    return problems
}

/** One case from internal/canvasfixture: inputs, then Go's mapping and calls. */
data class CanvasCase(
    val name: String,
    val vw: Double,
    val vh: Double,
    val boxW: Double,
    val boxH: Double,
    val stretch: Boolean,
    val mirror: Boolean,
    val ops: List<Double>,
    val sx: Double,
    val sy: Double,
    val ox: Double,
    val oy: Double,
    val calls: List<CanvasCall>,
)

/** One drawing call in box pixels: "M", "L", "C" or "Z" and its operands. */
data class CanvasCall(val op: String, val args: List<Double>)

/**
 * Runs each case through [canvasViewport] and [decodeCanvasPath], recording the
 * calls the sink receives, and reports every difference. Values are compared
 * within 1e-9: both sides do the same multiplications in the same order, so
 * anything wider than rounding noise is a real disagreement.
 */
fun checkCanvas(cases: List<CanvasCase>): List<String> {
    val problems = mutableListOf<String>()
    fun close(a: Double, b: Double) = kotlin.math.abs(a - b) <= 1e-9
    for (c in cases) {
        val base = canvasViewport(c.vw, c.vh, c.boxW, c.boxH, c.stretch)
        val vp = if (c.mirror) base.mirrored(c.boxW) else base
        if (!close(vp.scaleX, c.sx) || !close(vp.scaleY, c.sy) ||
            !close(vp.offsetX, c.ox) || !close(vp.offsetY, c.oy)
        ) {
            problems.add("${c.name}: viewport $vp, want (${c.sx}, ${c.sy}, ${c.ox}, ${c.oy})")
            continue
        }
        val got = mutableListOf<CanvasCall>()
        decodeCanvasPath(c.ops, vp, object : CanvasPathSink {
            override fun moveTo(x: Double, y: Double) { got.add(CanvasCall("M", listOf(x, y))) }
            override fun lineTo(x: Double, y: Double) { got.add(CanvasCall("L", listOf(x, y))) }
            override fun cubicTo(x1: Double, y1: Double, x2: Double, y2: Double, x: Double, y: Double) {
                got.add(CanvasCall("C", listOf(x1, y1, x2, y2, x, y)))
            }
            override fun close() { got.add(CanvasCall("Z", emptyList())) }
        })
        if (got.size != c.calls.size) {
            problems.add("${c.name}: ${got.size} calls, want ${c.calls.size}")
            continue
        }
        got.zip(c.calls).forEachIndexed { i, (g, w) ->
            if (g.op != w.op || g.args.size != w.args.size ||
                g.args.zip(w.args).any { (a, b) -> !close(a, b) }
            ) {
                problems.add("${c.name}: call $i is $g, want $w")
            }
        }
    }
    return problems
}

/** One text case from internal/canvasfixture: a canvas, a text's wire props, its measured width, and Go's answer. */
data class CanvasTextCase(
    val name: String,
    val vw: Double,
    val vh: Double,
    val boxW: Double,
    val boxH: Double,
    val stretch: Boolean,
    val mirror: Boolean,
    val props: Map<String, Any?>,
    val width: Double,
    val left: Double,
    val fallback: Boolean,
)

/**
 * Runs each case through [canvasTextPlace] with the viewport the drawing
 * uses (mirrored when the case is) and reports every difference from Go's
 * left edge and verdict, within 1e-9 for the same reason as [checkCanvas].
 */
fun checkCanvasText(cases: List<CanvasTextCase>): List<String> {
    val problems = mutableListOf<String>()
    for (c in cases) {
        val base = canvasViewport(c.vw, c.vh, c.boxW, c.boxH, c.stretch)
        val vp = if (c.mirror) base.mirrored(c.boxW) else base
        val got = canvasTextPlace(c.props, c.width, c.boxW, vp, c.mirror)
        if (got.fallback != c.fallback || kotlin.math.abs(got.left - c.left) > 1e-9) {
            problems.add("${c.name}: $got, want (left=${c.left}, fallback=${c.fallback})")
        }
    }
    return problems
}
