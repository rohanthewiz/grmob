// Data-layer conformance harness (see run.sh). Reads the transcript gen.go
// produced, replays it through the real runtime files — GrMobNode parsing,
// GrMobStyle decoding, TreeStore patch application — and deep-compares the
// resulting tree against the Go side's final full render. Runs as a plain
// macOS executable: the data layer is UI-free, so no Xcode or simulator is
// needed to prove the Swift store agrees with the Go reconciler.
//
// Two replays go through the store:
//
//   the recording    the demo app driven through the bridge; only updates
//                    props and styles, since the app switches tabs by props
//   the structural   reconcile.Diff between hand-built trees: add-child,
//   transcript       remove-child and replace, the root included, compared
//                    with Go's tree after every step (checkStructural)
//
// android/verify's Replay.kt replays the same two through GrMobPatches.kt.
import CoreGraphics
import Foundation

struct Transcript: Decodable {
    let initial: String
    let steps: [String]
    let final: String
    /// The shape-changing patches the recording above never produces. See
    /// StructuralTranscript and checkStructural.
    let structural: StructuralTranscript
    /// The picker-menu cases, which have nothing to do with the replay and
    /// ride along in the same file because this harness is one executable.
    /// See selectmenu.swift.
    let menuCases: [MenuCase]
    /// The text-edit rebase cases: typing replayed onto a rewrite from Go,
    /// with internal/rebasefixture's answers. See rebase.swift.
    let rebaseCases: [RebaseCase]
    /// The caret-carry cases: Go's text written into a focused plain field,
    /// with rebasefixture.Carry's answers. See rebase.swift.
    let carryCases: [CarryCase]
    /// The band-inset cases, which have even less to do with the replay: they
    /// are pure geometry solved through GrMobFlexSolver. See band.swift.
    let bandCases: [BandCase]
    /// The pinned-Row cases: one overflowing Row with core.FlexShrink(0) in
    /// three positions, plus the control with none, each carrying the answer a
    /// Compose Row gives it. See pin.swift and internal/pinfixture.
    let pinCases: [PinCase]
    /// The canvas geometry cases: viewBox mapping and path decoding, with Go's
    /// answers. See canvas.swift and internal/canvasfixture.
    let canvasCases: [CanvasCase]
    /// The canvas text placements: a text's wire props and measured width,
    /// with the place core.CanvasTextPlacement gives. See canvas.swift.
    let canvasTextCases: [CanvasTextCase]
    /// Bundled widgets rendered by Go, with the VoiceOver shape Go lists for
    /// each labelled container in them. See childmode.swift.
    let childModeCases: [ChildModeCase]
}

/// internal/transcriptfixture.Structural: a sequence of trees Go built by hand,
/// each diffed against the one before by reconcile.Diff, so every patch is the
/// reconciler's own. `after[i]` is the tree Go holds once `steps[i]` is
/// applied; gen.go refuses to write a transcript without one per step.
struct StructuralTranscript: Decodable {
    let initial: String
    let steps: [String]
    let after: [String]
    let final: String
}

/// One unweighted child of a pinned Row. `pinned` is core.FlexShrink(0),
/// which reaches this solver as a shrink factor of 0 and reaches Compose as
/// Modifier.pinMainAxis — one declaration, two spellings.
struct PinChild: Decodable {
    let name: String
    let base: CGFloat
    let pinned: Bool
}

/// What internal/pinfixture's transcription of foundation-layout's measure
/// policy produces for the Row. Not measured on this machine and not claimed
/// to be androidx's own code — see internal/pinfixture for the chain that
/// holds it up.
struct PinCompose: Decodable {
    let offered: [CGFloat]
    let mains: [CGFloat]
    /// The spacing the Row actually inserted after each child. Not a
    /// restatement of the Row's own gap: spaceAfterLastNoWeight is
    /// min(spacing, what is left), so an overflowing Row inserts none after
    /// the child that spent the axis and a CSS flex line inserts it anyway.
    let gaps: [CGFloat]
    let rowMain: CGFloat
}

/// One Row, both targets. See internal/pinfixture.
struct PinCase: Decodable {
    let what: String
    let offer: CGFloat
    let gap: CGFloat
    let children: [PinChild]
    let compose: PinCompose
    /// The main-axis extent a CSS flex line gives each child, as
    /// internal/pinfixture states it.
    ///
    /// Stated rather than computed there, on purpose: this solver and a real
    /// browser are the two things that produce the number, and a third spelling
    /// in Go would make every comparison a question about whether two
    /// transcriptions agree. So the fixture carries the CLAIM and this is one
    /// of the two things held to it — which is what the census's CSS column
    /// rests on, the control row's 24/80/16 above all, since that is the one
    /// row no other assertion determines.
    let css: [CGFloat]
    /// Whether the two targets land on the same extents for this Row. Asserted
    /// in both directions by checkPinnedRow, for the reason BandCase states
    /// sharesADeficit.
    let mainsAgreeWithCSS: Bool
    /// And whether they insert the same spacing, which is a separate
    /// divergence: the fixture's last case has the same extents on both targets
    /// and different gaps. Asserted in both directions for the same reason.
    let gapsAgreeWithCSS: Bool
    /// The smallest distance apart any two of this case's numbers are, and so
    /// the finest distinction a harness checking it has to be able to make.
    ///
    /// Derived by the fixture and read by both harnesses, because both carry a
    /// tolerance and the two are four hundred apart — see pinEpsilon, and
    /// PIN_EPSILON over in wasm/verify/browser.mjs. They are not supposed to be
    /// equal (each bounds a different machine's arithmetic) and neither was
    /// held to anything at all until this field.
    let resolution: CGFloat
}

/// One band arrangement: which node carries the chrome.
struct BandArrangement: Decodable {
    let what: String
    let row: BandInsets
    let gap: CGFloat
    let control: BandInsets
    let grow: CGFloat
    let align: String
}

struct BandInsets: Decodable {
    let top: CGFloat
    let right: CGFloat
    let bottom: CGFloat
    let left: CGFloat
}

struct BandSize: Decodable {
    let w: CGFloat
    let h: CGFloat
}

/// One band, both ways. See internal/bandfixture.
struct BandCase: Decodable {
    let what: String
    let now: BandArrangement
    let before: BandArrangement
    let label: BandSize
    let badge: BandSize
    let badgeInsets: BandInsets
    let offers: [Double]
    let sameHeight: Bool
    let sharesADeficit: Bool
}

/// Structural equality, reported as per-path differences so a failure names
/// the exact node that diverged instead of dumping two whole trees.
@MainActor
func diff(_ got: GrMobNode?, _ want: GrMobNode?, path: String, into problems: inout [String]) {
    guard let got, let want else {
        if (got == nil) != (want == nil) {
            problems.append("\(path): one side is missing (got \(got == nil ? "nil" : "node"), want \(want == nil ? "nil" : "node"))")
        }
        return
    }
    if got.type != want.type { problems.append("\(path): type \(got.type) != \(want.type)") }
    if got.key != want.key { problems.append("\(path): key \(got.key) != \(want.key)") }
    // NSDictionary equality gives deep, type-bridged comparison of the
    // JSONSerialization-produced prop values.
    if !(got.props as NSDictionary).isEqual(to: want.props) {
        problems.append("\(path): props \(got.props) != \(want.props)")
    }
    // An empty style is no style. reconcile's wireStyle sends {} for a style
    // a node has lost, which TreeStore parses into a GrMobStyle with every
    // property at its zero, while Go's tree simply omits the Style and parses
    // to nil. The renderer reads the two alike (every read is
    // `node.style?.x ?? zero`, and an omitted field parses to that same zero),
    // so they differ only in spelling, and the comparison is made after
    // spelling both the same way. android/verify's PlainCodec makes the same
    // equation on its side. Without it the structural replay's style removal
    // (step 3) would be reported as a difference that no screen can show.
    let unset = GrMobStyle.parse([:])
    if (got.style ?? unset) != (want.style ?? unset) {
        problems.append("\(path): style \(String(describing: got.style)) != \(String(describing: want.style))")
    }
    if got.children.count != want.children.count {
        problems.append("\(path): child count \(got.children.count) != \(want.children.count)")
        return
    }
    for (i, pair) in zip(got.children, want.children).enumerated() {
        diff(pair.0, pair.1, path: "\(path)/\(i)", into: &problems)
    }
}

@MainActor
func run() -> Int32 {
    // The flex arithmetic is independent of the transcript, so it is checked
    // first: a layout regression should be reported even if the bridge
    // transcript cannot be read at all.
    // checkFixedSizeContainer is part of the same sum because it is the same
    // solver: it is not a new rule, it is the fixed-size census's SwiftUI
    // main-axis row being measured here instead of reasoned about in a comment.
    // checkMinContent is in the same sum for the same reason: the floors it
    // produces are half of what the shrink arm does now, and a floor measured
    // wrong is a layout bug that the solver's own arithmetic cannot see.
    // checkTextMeasureMemo is the memo those floors are measured through
    // (N-139 P9a): a floor right but typeset on every pass is the cost it
    // removed, which no width check can see.
    let flexProblems = checkFlexSolver() + checkWrapSolver() + checkFixedSizeContainer()
        + checkMinContent() + checkTextMeasureMemo() + checkMaxWidth() + checkMinSize()
    if flexProblems.isEmpty {
        print("OK: flex solver matches the CSS rules, including the fixed-size "
            + "census and the min-content floors, typeset once each")
    } else {
        print("FAIL: \(flexProblems.count) flex solver difference(s)")
        for p in flexProblems { print("  " + p) }
        return 1
    }

    // The image path below GrMobImage (N-139 P9b): the pixels a box draws,
    // the ImageIO decode at that size, the cache and the shared loads. Real
    // image bytes through data: URLs, so URLSession runs with no network.
    let imageProblems = checkImages()
    if imageProblems.isEmpty {
        print("OK: an image box decodes the pixels it draws, once, and a failure answers nil")
    } else {
        print("FAIL: \(imageProblems.count) image loading difference(s)")
        for p in imageProblems { print("  " + p) }
        return 1
    }

    // The overlay arithmetic, on the same footing and for the same reason.
    // This is the pass that pins what a ZStack sizes to, which was the one
    // documented cross-target divergence with nothing measuring it — plus the
    // three proposal decisions the Layout itself makes, which reach the solver
    // through GrMobStackLayer and are run here against a recording fake — and
    // the adapter between SwiftUI's size vocabulary and the solver's, which
    // was three unexecuted expressions in Renderer.swift until it moved into
    // GrMobStackBridge.swift.
    let stackProblems = checkStackSolver()
    if stackProblems.isEmpty {
        print("OK: stack solver sizes, places every anchor, proposes as the Layout "
            + "does, and converts both ways")
    } else {
        print("FAIL: \(stackProblems.count) stack solver difference(s)")
        for p in stackProblems { print("  " + p) }
        return 1
    }

    guard CommandLine.arguments.count == 2,
          let data = FileManager.default.contents(atPath: CommandLine.arguments[1]),
          let transcript = try? JSONDecoder().decode(Transcript.self, from: data)
    else {
        FileHandle.standardError.write(Data("usage: harness <transcript.json>\n".utf8))
        return 2
    }

    // The picker menu, before the replay: it is a pure function of the
    // transcript's own table, so a decomposition regression should be named
    // on its own rather than buried under whatever the tree diff says next.
    let menuProblems = checkSelectMenu(transcript.menuCases)
    if menuProblems.isEmpty {
        print("OK: \(transcript.menuCases.count) picker menus match Go's decomposition")
    } else {
        print("FAIL: \(menuProblems.count) picker menu difference(s)")
        for p in menuProblems { print("  " + p) }
        return 1
    }

    // The text-edit rebase, before the replay for the reason the picker menu
    // is: a pure function over the transcript's own table.
    let rebaseProblems = checkRebase(transcript.rebaseCases)
    if rebaseProblems.isEmpty {
        print("OK: \(transcript.rebaseCases.count) rewrites replay the typing and place "
            + "the caret as internal/rebasefixture does")
    } else {
        print("FAIL: \(rebaseProblems.count) text-edit rebase difference(s)")
        for p in rebaseProblems { print("  " + p) }
        return 1
    }
    let carryProblems = checkCarry(transcript.carryCases)
    if carryProblems.isEmpty {
        print("OK: \(transcript.carryCases.count) writes into a focused field carry the caret "
            + "as rebasefixture.Carry does")
    } else {
        print("FAIL: \(carryProblems.count) caret-carry difference(s)")
        for p in carryProblems { print("  " + p) }
        return 1
    }

    // The band insets, before the replay and for the same reason the picker
    // menus are: pure arithmetic over the transcript's own table, so a
    // divergence should be named on its own rather than buried under a tree
    // diff. This is the pass that asks *this* renderer whether moving a band's
    // padding from its Row onto the control inside it is the same band, which
    // was verified on the web by the pixels it did not move and assumed
    // everywhere else.
    let bandProblems = checkBandInsets(transcript.bandCases)
    if bandProblems.isEmpty {
        print("OK: \(transcript.bandCases.count) band arrangements place the same "
            + "pixels with the insets on the Row and on the control, and differ only "
            + "where they are recorded to (a shared deficit, a taller badge)")
    } else {
        print("FAIL: \(bandProblems.count) band inset difference(s)")
        for p in bandProblems { print("  " + p) }
        return 1
    }

    // The pinned Row, before the replay and for the reason the two above are:
    // pure arithmetic over the transcript's own table. This is the pass that
    // asks whether core.FlexShrink(0) means the same thing on this target as
    // on Compose, and where the answers part company.
    let pinProblems = checkPinnedRow(transcript.pinCases)
    if pinProblems.isEmpty {
        print("OK: \(transcript.pinCases.count) pinned Rows keep the pinned child at "
            + "its own size on both targets, lay their siblings out at the extents the "
            + "census prints for CSS, divide what is left the two different ways they "
            + "are recorded to, and charge their spacing where a flex line charges it "
            + "and a Compose Row does not")
    } else {
        print("FAIL: \(pinProblems.count) pinned Row difference(s)")
        for p in pinProblems { print("  " + p) }
        return 1
    }

    // The canvas geometry, before the replay for the same reason again: pure
    // arithmetic over the transcript's own table.
    let canvasProblems = checkCanvas(transcript.canvasCases)
    if canvasProblems.isEmpty {
        print("OK: \(transcript.canvasCases.count) canvas drawings map and decode as Go's do")
    } else {
        print("FAIL: \(canvasProblems.count) canvas geometry difference(s)")
        for p in canvasProblems { print("  " + p) }
        return 1
    }

    // core.Scale and core.RotateY: GrMobTurn's matrix against CSS's formula,
    // and the effect rendered in both directions (turn.swift). Independent of
    // the transcript; before the replay so a wrong turn is reported first.
    let turnProblems = checkTurn()
    if turnProblems.isEmpty {
        print("OK: GrMobTurn projects as CSS's perspective(1000px) rotateY() scale() does, "
            + "turns leading-relative under RTL, and draws nothing for a hidden back or a zero scale")
    } else {
        print("FAIL: \(turnProblems.count) turn difference(s)")
        for p in turnProblems { print("  " + p) }
        return 1
    }

    // And where a canvas text goes, from the same table's text half.
    let textProblems = checkCanvasText(transcript.canvasTextCases)
    if textProblems.isEmpty {
        print("OK: \(transcript.canvasTextCases.count) canvas texts are placed as Go places them")
    } else {
        print("FAIL: \(textProblems.count) canvas text placement difference(s)")
        for p in textProblems { print("  " + p) }
        return 1
    }

    // The labelled containers' VoiceOver shapes, before the replay for the
    // same reason again: a pure function of the transcript's own table.
    let childProblems = checkChildModes(transcript.childModeCases)
    if childProblems.isEmpty {
        print("OK: \(transcript.childModeCases.count) bundled widgets give each labelled "
            + "container the VoiceOver shape Go lists for it")
    } else {
        print("FAIL: \(childProblems.count) labelled-container shape difference(s)")
        for p in childProblems { print("  " + p) }
        return 1
    }

    let store = TreeStore()
    store.mount(transcript.initial)
    guard store.root != nil else {
        print("FAIL: initial payload did not mount")
        return 1
    }
    for step in transcript.steps {
        store.applyPatches(step)
    }

    guard let finalData = transcript.final.data(using: .utf8),
          let finalObj = (try? JSONSerialization.jsonObject(with: finalData)) as? [String: Any]
    else {
        print("FAIL: final tree is not valid JSON")
        return 1
    }
    let want = GrMobNode.parse(finalObj)

    var problems: [String] = []
    diff(store.root, want, path: "root", into: &problems)
    if !problems.isEmpty {
        print("FAIL: \(problems.count) difference(s) after replay")
        for p in problems { print("  " + p) }
        return 1
    }
    print("OK: \(transcript.steps.count) patch batches applied; tree matches Go's final render")

    // The structural transcript, after the recording: the recording proves the
    // update arms and the parse, so a failure here is about the arms that
    // move sibling indices, and is named as that.
    let structuralProblems = checkStructural(transcript.structural) + checkAdd()
    if structuralProblems.isEmpty {
        print("OK: \(transcript.structural.steps.count) reconciler diffs that add, remove, replace "
            + "and move nodes, the root included, match Go's tree after every step")
    } else {
        print("FAIL: TreeStore disagrees with Go's structural diffs")
        for p in structuralProblems { print("  " + p) }
        return 1
    }

    return checkResync(transcript, want: want)
}

/// Parses one of Go's full trees, or nil if it is not a JSON object.
@MainActor
func parseTree(_ json: String) -> GrMobNode? {
    guard let data = json.data(using: .utf8),
          let obj = (try? JSONSerialization.jsonObject(with: data)) as? [String: Any]
    else { return nil }
    return GrMobNode.parse(obj)
}

// checkStructural replays transcriptfixture.Structural through TreeStore
// (N-159), the iOS half of what android/verify's checkReplay does with it.
//
// # Why a second transcript
//
// The recording above produces update-props and update-style and nothing
// else, so TreeStore's add-child, remove-child and replace arms, the ones
// that move sibling indices and so the ones a positional walk gets wrong,
// had never run against anything Go emitted. On Android, before the
// structural transcript existed, an applier that inserted every added node
// one slot late passed the replay.
//
// # Why every step is compared
//
// The sequence ends by replacing the root, and then edits the new root. A
// comparison made only at the end would see the replaced tree, which is
// right no matter what the steps before it did. This is not hypothetical: a
// remove-child that deleted one slot early passed a final-only comparison,
// and checkResync too, because no remove happens after the root is replaced
// (tried when this landed, on a copy of TreeStore.swift). Comparing against
// Go's tree after each step fails it at step 1, names the first step that
// went wrong, and stops there: every later step starts from a tree that is
// already wrong, so its differences would only restate the first.
//
// # Why it must also be silent
//
// Every patch here is Go's own diff of two trees it holds, so each one
// resolves. A drift reported on the way is a false alarm the store would
// answer with a resync in every app (see checkResync), and is a failure even
// when the trees match.
@MainActor
func checkStructural(_ st: StructuralTranscript) -> [String] {
    // Guards on the generated table, as Replay.kt has: one that arrives
    // empty, or with no trees to compare at, passes every step vacuously.
    if st.steps.count < 5 { return ["only \(st.steps.count) structural steps were generated"] }
    if st.after.count != st.steps.count {
        return ["\(st.after.count) trees for \(st.steps.count) steps; the fixture must give one per step"]
    }

    let store = TreeStore()
    var asked = 0
    store.onDrift = { asked += 1 }
    store.mount(st.initial)
    if store.root == nil { return ["the structural initial tree did not mount"] }

    var problems: [String] = []
    for (i, step) in st.steps.enumerated() {
        store.applyPatches(step)
        if asked > 0 {
            return ["step \(i) was reported as drift; Go's own diff must apply without one: \(step)"]
        }
        guard let want = parseTree(st.after[i]) else { return ["Go's tree after step \(i) is not valid JSON"] }
        diff(store.root, want, path: "after step \(i): root", into: &problems)
        if !problems.isEmpty {
            // The patches that produced it, so the failure says what was
            // applied as well as what came out.
            return problems + ["step \(i)'s patches: \(step)"]
        }
    }

    // And the final tree, which the last step's After already is; checked
    // anyway so the two fields cannot disagree with the replay unnoticed.
    guard let final = parseTree(st.final) else { return ["the structural final tree is not valid JSON"] }
    diff(store.root, final, path: "root", into: &problems)
    return problems
}

// checkAdd holds TreeStore's "add" arm, which no rendered tree produces any
// more: reconcile.Diff emits it only for a nil child slot, and core.renderAll
// drops nils (plan R9c), so neither transcript can carry one. It is still
// Go's patch type and the store still answers it, so the rule is held here by
// hand, with the same two patches android/verify's checkAdd applies: insert
// at the slot, clamped to the child count.
@MainActor
func checkAdd() -> [String] {
    let store = TreeStore()
    var asked = 0
    store.onDrift = { asked += 1 }
    store.mount(#"{"Type":"Column","Children":[{"Type":"Text","Key":"a"},{"Type":"Text","Key":"c"}]}"#)
    store.applyPatches(#"[{"Type":"add","TargetID":"root/1","Changes":{"Type":"Text","Key":"b"}}]"#)
    store.applyPatches(#"[{"Type":"add","TargetID":"root/9","Changes":{"Type":"Text","Key":"z"}}]"#)
    var problems: [String] = []
    let keys = store.root?.children.map(\.key) ?? []
    if keys != ["a", "b", "c", "z"] {
        problems.append("add at root/1 then root/9 gave \(keys), want [a, b, c, z]")
    }
    if asked != 0 { problems.append("an add that resolves was reported as drift") }
    return problems
}

// checkResync holds the TreeStore's half of a resync (N-133, the plan's R4).
//
// A faithful replay must not ask for one: a drift the store reports on a
// transcript Go recorded is a false alarm it would act on in every app. Then
// the claim itself: a shell whose tree has drifted, then the rest of the
// transcript, and the store must notice (a later patch dangles), ask once
// however many patches dangle, and come back to Go's final tree when the
// answer, one replace of "root" carrying that tree, is applied.
//
// The drift is one node missing from the mounted tree, as a misapplied patch
// would leave it, tried node by node in tree order until a later patch reaches
// into the gap. Losing a whole batch, or a single patch, was tried first and
// left nothing dangling on this transcript: every later patch still resolved,
// onto the wrong node. That is the mechanism's stated limit (a drift that
// leaves every path resolvable is one no shell can see), and why the drift
// here is a hole and not a skipped step.
@MainActor
func checkResync(_ transcript: Transcript, want: GrMobNode) -> Int32 {
    let faithful = TreeStore()
    var falseAlarms = 0
    faithful.onDrift = { falseAlarms += 1 }
    faithful.mount(transcript.initial)
    for step in transcript.steps { faithful.applyPatches(step) }
    if falseAlarms > 0 {
        print("FAIL: a faithful replay reported drift \(falseAlarms) time(s)")
        return 1
    }

    let answer = "[{\"Type\":\"replace\",\"TargetID\":\"root\",\"Changes\":\(transcript.final)}]"
    // Every node path in the initial tree but the root, in tree order.
    var paths: [String] = []
    func collect(_ node: GrMobNode, _ path: String) {
        for (i, child) in node.children.enumerated() {
            let p = "\(path)/\(i)"
            paths.append(p)
            collect(child, p)
        }
    }
    let initialStore = TreeStore()
    initialStore.mount(transcript.initial)
    if let root = initialStore.root { collect(root, "root") }

    for hole in paths {
        let lost = "the node at \(hole)"
        let store = TreeStore()
        var asked = 0
        store.onDrift = { asked += 1 }
        store.mount(transcript.initial)
        store.applyPatches("[{\"Type\":\"remove\",\"TargetID\":\"\(hole)\"}]")
        if asked != 0 {
            print("FAIL: removing \(hole), which exists, was reported as drift")
            return 1
        }
        for step in transcript.steps { store.applyPatches(step) }
        if asked == 0 { continue }
        if asked != 1 {
            print("FAIL: without \(lost) the store asked for a resync \(asked) times; once per drift")
            return 1
        }
        store.applyPatches(answer)
        var problems: [String] = []
        diff(store.root, want, path: "root", into: &problems)
        if !problems.isEmpty {
            print("FAIL: without \(lost), \(problems.count) difference(s) after the resync")
            for p in problems { print("  " + p) }
            return 1
        }
        // The replace cleared the flag: a later drift asks again.
        store.applyPatches("[{\"Type\":\"remove\",\"TargetID\":\"root/99\"}]")
        if asked != 2 {
            print("FAIL: after the resync's replace a new drift did not ask again")
            return 1
        }
        print("OK: a replay without \(lost) asks for a resync once and matches Go's tree after it; a faithful one never asks")
        return 0
    }
    print("FAIL: no node's absence left a later patch dangling, so nothing exercised a resync")
    return 1
}

exit(MainActor.assumeIsolated { run() })
