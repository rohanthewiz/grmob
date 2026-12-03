// Checks for GrMobMinContent — the CSS min-content widths that floor the
// shrink arm (GrMobMinContent.swift).
//
// # Why this can run here at all
//
// The floor is a measurement of text, and a measurement of text normally needs
// the platform that draws it. This one does not: GrMobMinContent measures with
// CoreText, which macOS has, precisely so the walk and the numbers it produces
// can be checked without a simulator — the same bargain GrMobFlexSolver makes
// by being arithmetic.
//
// # What is asserted, and what cannot be
//
// Exact point widths are not. The system font differs between macOS and iOS
// and between releases, so pinning "4.12 is 21.0 points" would pin the harness
// to a font version. What is pinned is every RELATION the floor's correctness
// rests on — a string with no break opportunity measures as wide as itself, a
// phrase measures as its longest word, bold is wider than regular, a container
// sums or maxes its children — each of which is false in exactly the ways this
// could be got wrong.
import CoreGraphics
import Foundation

private func node(_ type: String, style: GrMobStyle? = nil,
                  props: [String: Any] = [:], children: [GrMobNode] = []) -> GrMobNode {
    GrMobNode(type: type, key: "", props: props, style: style, children: children)
}

private func text(_ s: String, style: GrMobStyle? = nil) -> GrMobNode {
    node("Text", style: style, props: ["content": s])
}

func checkMinContent() -> [String] {
    var problems: [String] = []

    // --- the runs a line breaker may not split -----------------------------
    let runCases: [(String, [String])] = [
        // The string that started this. No break opportunity anywhere in it,
        // so the whole thing is one run and a row number is its own minimum —
        // which is why it was the child that exposed the missing floor.
        ("4.12", ["4.12"]),
        ("Rows, Columns & spacing", ["Rows,", "Columns", "&", "spacing"]),
        // CSS breaks AFTER a hyphen and keeps it on the first line.
        ("one-off", ["one-", "off"]),
        ("and/or", ["and/", "or"]),
        // Runs of whitespace collapse to one opportunity; leading and
        // trailing whitespace produce no empty run to measure.
        ("  a   b  ", ["a", "b"]),
        ("", []),
        ("   ", []),
    ]
    for (input, want) in runCases {
        let got = GrMobMinContent.runs(of: input)
        if got != want {
            problems.append("runs(of: \(input.debugDescription)): got \(got), want \(want)")
        }
    }

    // --- what the measurement says -----------------------------------------
    //
    // A string with no break opportunity is its own minimum: min-content and
    // the ideal width are the same number for it.
    let whole = GrMobMinContent.textWidth("4.12", style: nil)
    let oneGlyph = GrMobMinContent.textWidth("4", style: nil)
    if !(whole > oneGlyph * 2) {
        problems.append("an unbreakable run should measure as its whole self: "
            + "\"4.12\" is \(whole), \"4\" is \(oneGlyph)")
    }

    // A phrase measures as its longest word and NOT as the whole phrase —
    // both halves, because a walk that returned the whole string would pass
    // the first test and floor every paragraph at its unwrapped width.
    let phrase = "Rows, Columns & spacing"
    let longest = GrMobMinContent.textWidth("Columns", style: nil)
    let got = GrMobMinContent.textWidth(phrase, style: nil)
    if abs(got - longest) > 0.01 {
        problems.append("a phrase should measure as its longest word: got \(got), want \(longest)")
    }
    if got >= GrMobMinContent.measure(phrase, style: nil) {
        problems.append("a phrase's min-content should be narrower than the phrase")
    }

    // The weight reaches the font. This is the assertion that would fail if
    // grMobFontWeightPair's second column were wrong or unread — a floor
    // measured at the regular face for text drawn bold is a floor that is
    // quietly too small, which is the failure mode nothing visible catches.
    var bold = GrMobStyle()
    bold.fontWeight = 700
    var regular = GrMobStyle()
    regular.fontWeight = 400
    let boldWidth = GrMobMinContent.textWidth("4.12", style: bold)
    let regularWidth = GrMobMinContent.textWidth("4.12", style: regular)
    if !(boldWidth > regularWidth) {
        problems.append("bold should measure wider than regular: \(boldWidth) vs \(regularWidth)")
    }
    // And the size, which is the other half of the font.
    var big = GrMobStyle()
    big.fontSize = 34
    if !(GrMobMinContent.textWidth("4.12", style: big) > whole) {
        problems.append("a larger font size should measure wider")
    }

    // --- how containers compose --------------------------------------------
    //
    // A row puts its children on one line, so its minimum is all of theirs
    // plus the gaps that do not shrink. A column stacks them, so it is the
    // widest one. Asserted against the parts rather than against numbers,
    // which is what makes this a check of the rule and not of a font.
    let a = text("Columns")
    let b = text("4.12")
    let wA = GrMobMinContent.width(of: a)
    let wB = GrMobMinContent.width(of: b)

    var gapped = GrMobStyle()
    gapped.gap = 8
    let row = node("Row", style: gapped, children: [a, b])
    if abs(GrMobMinContent.width(of: row) - (wA + wB + 8)) > 0.01 {
        problems.append("a row's minimum should be its children plus its gaps: "
            + "got \(GrMobMinContent.width(of: row)), want \(wA + wB + 8)")
    }

    // core.MaxLines: a capped Text truncates rather than overflowing, so it
    // floors at zero as a CSS box with overflow:hidden does — and a row
    // holding one keeps only its siblings' minimum. Without this a chart's
    // x label widens its slot however it is capped.
    var oneLine = GrMobStyle()
    oneLine.maxLines = 1
    let cappedText = text("Columns", style: oneLine)
    if GrMobMinContent.width(of: cappedText) != 0 {
        problems.append("a Text with MaxLines should floor at 0, got \(GrMobMinContent.width(of: cappedText))")
    }
    let cappedRow = node("Row", children: [cappedText, b])
    if abs(GrMobMinContent.width(of: cappedRow) - wB) > 0.01 {
        problems.append("a row's minimum should not count a capped Text")
    }

    // A Canvas with a px width is a replaced element on the web and floors at
    // min(width, 300), the <svg>'s natural width; a percentage, or any other
    // node with a declared width, still floors at 0.
    var fixed110 = GrMobStyle()
    fixed110.width = "110px"
    if GrMobMinContent.width(of: node("Canvas", style: fixed110)) != 110 {
        problems.append("a 110px Canvas should floor at 110, got \(GrMobMinContent.width(of: node("Canvas", style: fixed110)))")
    }
    var fixed500 = GrMobStyle()
    fixed500.width = "500px"
    if GrMobMinContent.width(of: node("Canvas", style: fixed500)) != 300 {
        problems.append("a 500px Canvas should floor at its natural 300")
    }
    var percent = GrMobStyle()
    percent.width = "50%"
    if GrMobMinContent.width(of: node("Canvas", style: percent)) != 0 {
        problems.append("a percentage-width Canvas should floor at 0")
    }
    if GrMobMinContent.width(of: node("Box", style: fixed110)) != 0 {
        problems.append("a 110px Box should still floor at 0")
    }

    // An Image with a src is an <img>, also replaced, and floors at its
    // declared px width (Chrome's answer while it loads, and for any image at
    // least as wide in proportion as its box). Without a src htmlout writes a
    // <div>, and a MapView is always one: both stay at 0.
    let photo = node("Image", style: fixed110, props: ["src": "https://example.com/a.png"])
    if GrMobMinContent.width(of: photo) != 110 {
        problems.append("a 110px Image with a src should floor at 110, got \(GrMobMinContent.width(of: photo))")
    }
    if GrMobMinContent.width(of: node("Image", style: fixed110)) != 0 {
        problems.append("a 110px Image with no src should floor at 0")
    }
    if GrMobMinContent.width(of: node("Image", style: percent, props: ["src": "a.png"])) != 0 {
        problems.append("a percentage-width Image should floor at 0")
    }
    if GrMobMinContent.width(of: node("MapView", style: fixed110)) != 0 {
        problems.append("a 110px MapView should floor at 0, as its <div> does")
    }

    // Once GrMobImage has decoded the bitmap, its natural size lowers the
    // floor to CSS's min(declared, content suggestion) (N-021). These are
    // headless Chrome's measurements for a 110 × 40 box: a 400×100 image
    // still floors at 110 (40 · 4 = 160, capped), a 50×50 one at 40 (its
    // aspect at the declared height). With no Height the natural width is
    // the suggestion. A size with a zero side is no size. The srcs are
    // invented for this check and never fetched; the store is the app's
    // singleton, so each gets a name no real tree would use.
    var box110x40 = fixed110
    box110x40.height = "40px"
    let imageCases: [(name: String, natural: CGSize, height: String, want: CGFloat)] = [
        ("wide", CGSize(width: 400, height: 100), "40px", 110),
        ("square", CGSize(width: 50, height: 50), "40px", 40),
        ("unsized height", CGSize(width: 50, height: 30), "", 50),
        ("percentage height", CGSize(width: 50, height: 30), "50%", 50),
        ("zero side", CGSize(width: 0, height: 30), "40px", 110),
    ]
    for c in imageCases {
        let src = "verify://mincontent/\(c.name).png"
        GrMobImageSizes.shared.record(c.natural, for: src)
        var st = fixed110
        st.height = c.height
        let got = GrMobMinContent.width(of: node("Image", style: st, props: ["src": src]))
        if abs(got - c.want) > 0.01 {
            problems.append("a 110px Image whose bitmap is \(c.natural) (Height \(c.height.debugDescription)) should floor at \(c.want), got \(got)")
        }
    }
    // Margins sit outside the floor, as they do for the declared width.
    var marginedImage = box110x40
    marginedImage.margin.left = 5
    marginedImage.margin.right = 7
    if GrMobMinContent.width(of: node("Image", style: marginedImage, props: ["src": "verify://mincontent/square.png"])) != 52 {
        problems.append("a squeezable Image's margins should sit outside its natural-size floor (40 + 12)")
    }
    // Still loading: the declared width, Chrome's answer until the bitmap is in.
    if GrMobMinContent.width(of: node("Image", style: box110x40, props: ["src": "verify://mincontent/never.png"])) != 110 {
        problems.append("an Image whose bitmap has not arrived should floor at its declared width")
    }

    let column = node("Column", children: [a, b])
    if abs(GrMobMinContent.width(of: column) - max(wA, wB)) > 0.01 {
        problems.append("a column's minimum should be its widest child")
    }

    // Nesting, which is the property that keeps the floor from silently
    // stopping one level down: the row's minimum has to see through the
    // column to the text inside it.
    let nested = node("Row", children: [node("Column", children: [a]), b])
    if abs(GrMobMinContent.width(of: nested) - (wA + wB)) > 0.01 {
        problems.append("a nested column should carry its child's minimum outwards")
    }

    // --- the box around the content ----------------------------------------
    //
    // The floor is compared against a flex base size, and that base is the
    // whole painted box: grMobBox applies the padding and then the margin
    // around the content. A badge is the case that showed it — a Text with 8
    // points of padding on each side, crushed by a row to TR / Y / IT while a
    // floor that counted only the glyphs said it had room.
    var padded = GrMobStyle()
    padded.padding = GrMobStyle.Edges(top: 2, right: 8, bottom: 2, left: 8)
    let bare = GrMobMinContent.width(of: text("TRY IT"))
    if abs(GrMobMinContent.width(of: text("TRY IT", style: padded)) - (bare + 16)) > 0.01 {
        problems.append("horizontal padding should be added to the floor")
    }
    var margined = GrMobStyle()
    margined.margin = GrMobStyle.Edges(top: 0, right: 4, bottom: 0, left: 6)
    if abs(GrMobMinContent.width(of: text("TRY IT", style: margined)) - (bare + 10)) > 0.01 {
        problems.append("horizontal margin should be added to the floor")
    }
    // A drawn border insets the content as well (GrMobStyle.contentInsets,
    // CSS's border-box), so it is added on both sides; a width with no colour
    // draws nothing and adds nothing.
    var bordered = GrMobStyle()
    bordered.borderWidth = 2
    bordered.borderColor = .gray
    if abs(GrMobMinContent.width(of: text("TRY IT", style: bordered)) - (bare + 4)) > 0.01 {
        problems.append("a drawn border's width should be added to the floor on both sides")
    }
    var uncoloured = GrMobStyle()
    uncoloured.borderWidth = 2
    if abs(GrMobMinContent.width(of: text("TRY IT", style: uncoloured)) - bare) > 0.01 {
        problems.append("a border width with no colour draws nothing and should add nothing")
    }
    // The vertical insets are not: this is one axis.
    var tall = GrMobStyle()
    tall.padding = GrMobStyle.Edges(top: 40, right: 0, bottom: 40, left: 0)
    if abs(GrMobMinContent.width(of: text("TRY IT", style: tall)) - bare) > 0.01 {
        problems.append("vertical padding should not reach a width")
    }
    // A container with nothing measurable inside it has no floor, and its own
    // padding does not become one — an empty Box is not floored at its insets.
    if GrMobMinContent.width(of: node("Box", style: padded)) != 0 {
        problems.append("an empty box should have no floor at all")
    }

    // --- a cap clamps the floor --------------------------------------------
    //
    // CSS clamps the content size suggestion by a definite max-width, so a
    // capped box never holds a row open wider than it can ever be drawn. The
    // cap limits the padded box (border-box, as on the WASM page); the margin
    // stays outside it.
    let long = text("Supercalifragilistic")
    let longWidth = GrMobMinContent.width(of: long)
    var capped = GrMobStyle()
    capped.maxWidth = "40px"
    if abs(GrMobMinContent.width(of: text("Supercalifragilistic", style: capped)) - 40) > 0.01 {
        problems.append("a points MaxWidth should clamp the floor: got "
            + "\(GrMobMinContent.width(of: text("Supercalifragilistic", style: capped))), want 40")
    }
    var cappedBox = capped
    cappedBox.padding = GrMobStyle.Edges(top: 0, right: 8, bottom: 0, left: 8)
    cappedBox.margin = GrMobStyle.Edges(top: 0, right: 5, bottom: 0, left: 5)
    if abs(GrMobMinContent.width(of: text("Supercalifragilistic", style: cappedBox)) - 50) > 0.01 {
        problems.append("a MaxWidth caps the padded box and leaves the margin outside: got "
            + "\(GrMobMinContent.width(of: text("Supercalifragilistic", style: cappedBox))), want 50")
    }
    var roomy = GrMobStyle()
    roomy.maxWidth = "4000px"
    if abs(GrMobMinContent.width(of: text("Supercalifragilistic", style: roomy)) - longWidth) > 0.01 {
        problems.append("a MaxWidth wider than the content should not change the floor")
    }
    var pctCap = GrMobStyle()
    pctCap.maxWidth = "10%"
    if abs(GrMobMinContent.width(of: text("Supercalifragilistic", style: pctCap)) - longWidth) > 0.01 {
        problems.append("a percentage MaxWidth has no container here and should not clamp")
    }

    // --- everywhere it floors at zero on purpose ---------------------------
    //
    // Each of these is an UNDER-estimate rather than an omission, and the
    // direction matters: a floor that is too low leaves a child exactly as
    // crushable as it was before this existed, while one that is too high
    // overflows a line a browser would have fitted.
    var sized = GrMobStyle()
    sized.width = "60px"
    // A declared width CAPS the automatic minimum (CSS takes the smaller of
    // the specified and content suggestions), and this host cannot see the
    // content behind the frame that declaration becomes. Zero is what a
    // browser gives the empty sized boxes internal/pinfixture mounts.
    if GrMobMinContent.width(of: text("4.12", style: sized)) != 0 {
        problems.append("a declared width should cap the minimum at zero")
    }
    var pct = GrMobStyle()
    pct.width = "50%"
    if GrMobMinContent.width(of: text("4.12", style: pct)) != 0 {
        problems.append("a percentage width is a declaration too")
    }
    // The node types with a min-content size that is not a function of a
    // string. Each would need its own measurement; none has one. (A Button
    // is not among them: its label is a string. See below.)
    for type in ["Input", "Image", "MapView", "Spacer"] {
        if GrMobMinContent.width(of: node(type, props: ["content": "4.12"])) != 0 {
            problems.append("\(type) should floor at zero until something measures it")
        }
    }

    // --- a Button floors at its label, inside the padding it draws ---------
    //
    // Lesson 2.6's Save button, squeezed by a long caption beside it and
    // wrapped as "Sav / e" while it floored at zero.
    let save = GrMobMinContent.width(of: node("Button", props: ["label": "Save"]))
    let saveText = GrMobMinContent.textWidth("Save", style: nil)
    // GrMobButton's default padding is 16 a side when core gave it none.
    if abs(save - (saveText + 32)) > 0.01 {
        problems.append("a default Button should floor at its label plus 32 points of padding, got \(save) for a \(saveText)-point label")
    }
    // The widest word, not the whole label: a two-word button may wrap, as a
    // <button> in a browser may.
    let twoWords = GrMobMinContent.width(of: node("Button", props: ["label": "Save draft"]))
    let widestWord = max(GrMobMinContent.measure("Save", style: nil),
                         GrMobMinContent.measure("draft", style: nil))
    if abs(twoWords - (widestWord + 32)) > 0.01
        || twoWords >= GrMobMinContent.measure("Save draft", style: nil) + 32 {
        problems.append("a Button should floor at its widest word, got \(twoWords)")
    }
    var buttonBox = GrMobStyle()
    buttonBox.padding = GrMobStyle.Edges(top: 0, right: 4, bottom: 0, left: 4)
    buttonBox.margin = GrMobStyle.Edges(top: 0, right: 3, bottom: 0, left: 3)
    let tight = GrMobMinContent.width(of: node("Button", style: buttonBox, props: ["label": "Save"]))
    if abs(tight - (saveText + 8 + 6)) > 0.01 {
        problems.append("a Button's own padding replaces the default and its margin adds, got \(tight)")
    }
    var cappedButton = GrMobStyle()
    cappedButton.maxWidth = "20px"
    if GrMobMinContent.width(of: node("Button", style: cappedButton, props: ["label": "Save"])) > 20.01 {
        problems.append("a Button's MaxWidth should clamp its floor")
    }
    if GrMobMinContent.width(of: node("Button", props: ["label": ""])) != 0 {
        problems.append("a Button with no label has nothing to measure and should floor at zero")
    }
    if GrMobMinContent.width(of: node("Button", style: sized, props: ["label": "Save"])) != 0 {
        problems.append("a Button with a declared width should floor at zero like any other node")
    }

    // --- the row axis: a scroll container's floor is zero (N-163) ----------
    //
    // CSS gives a flex item whose overflow is not visible an automatic
    // minimum of zero, so the Row's floor for it is zero while its own
    // min-content, and that of a Row holding it, is still its content's.
    let unbreakable = text("Supercalifragilistic")
    var hiddenBox = GrMobStyle()
    hiddenBox.overflow = "hidden"
    let clippedBox = node("Box", style: hiddenBox, children: [unbreakable])
    if GrMobMinContent.flexItemWidth(of: clippedBox) != 0 {
        problems.append("an Overflow(hidden) child of a Row should floor at zero, as CSS's scroll containers do")
    }
    if GrMobMinContent.width(of: clippedBox) <= 0 {
        problems.append("Overflow(hidden) must not change a box's own min-content width, only its floor as an item")
    }
    for value in ["scroll", "auto"] {
        var s = GrMobStyle()
        s.overflow = value
        if GrMobMinContent.flexItemWidth(of: node("Box", style: s, children: [unbreakable])) != 0 {
            problems.append("Overflow(\(value)) is a scroll container too and should floor at zero")
        }
    }
    var shownBox = GrMobStyle()
    shownBox.overflow = "visible"
    let openBox = node("Box", style: shownBox, children: [unbreakable])
    if GrMobMinContent.flexItemWidth(of: openBox) != GrMobMinContent.width(of: openBox) {
        problems.append("Overflow(visible) is the initial value and should keep the content floor")
    }
    let rowHoldingIt = node("Row", children: [clippedBox])
    if GrMobMinContent.flexItemWidth(of: rowHoldingIt) <= 0 {
        problems.append("a Row holding a clipped box still floors at its content: the zero is the clipped item's own")
    }

    // --- the column axis: which children floor at their base height -------
    //
    // No number is pinned, because the layout measures the height. The
    // verdict is, and each case below is one where the wrong answer is
    // visible: a wrong "no" leaves lines overlapping in a squeezed column, a
    // wrong "yes" holds a scroller open at its whole content so it never
    // scrolls.
    let floors = GrMobMinContent.floorsHeightAtContent
    if !floors(text("4.12")) {
        problems.append("a Text should floor at its lines")
    }
    if !floors(node("Button")) {
        problems.append("a Button should floor at its label")
    }
    if !floors(node("Column", children: [text("a"), node("Row", children: [text("b"), node("Spacer")])])) {
        problems.append("a column of text rows should floor at its content")
    }
    for type in ["Scroll", "List", "TextArea", "CodeEditor", "TextGrid", "RichTextEditor"] {
        if floors(node(type)) {
            problems.append("\(type) is a scroll container and should floor at zero")
        }
    }
    // One scroller anywhere inside puts the container in doubt, which is what
    // keeps a Screen's nested List absorbing the squeeze.
    if floors(node("Column", children: [text("title"), node("Box", children: [node("List")])])) {
        problems.append("a column holding a List, however deep, should floor at zero")
    }
    var clipped = GrMobStyle()
    clipped.overflow = "hidden"
    if floors(node("Column", style: clipped, children: [text("a")])) {
        problems.append("Overflow(hidden) makes a scroll container, which floors at zero")
    }
    var visible = GrMobStyle()
    visible.overflow = "visible"
    if !floors(node("Column", style: visible, children: [text("a")])) {
        problems.append("Overflow(visible) is the initial value and should keep the floor")
    }
    var rigid = GrMobStyle()
    rigid.height = "48px"
    if !floors(node("Image", style: rigid)) {
        problems.append("a points Height is a rigid frame and should floor at it")
    }
    var bareNumber = GrMobStyle()
    bareNumber.height = "48"
    if !floors(node("Image", style: bareNumber)) {
        problems.append("a bare-number Height is points too")
    }
    var autoHeight = GrMobStyle()
    autoHeight.height = "auto"
    if !floors(text("a", style: autoHeight)) {
        problems.append("Height(auto) is the initial value and should keep the floor")
    }
    var relative = GrMobStyle()
    relative.height = "50%"
    if floors(text("a", style: relative)) {
        problems.append("a percentage Height resolves against the column and should floor at zero")
    }
    var rigidScroll = GrMobStyle()
    rigidScroll.height = "200px"
    if floors(node("Scroll", style: rigidScroll)) {
        problems.append("a scroller should floor at zero even with a points Height")
    }
    for type in ["Image", "Input", "MapView", "Checkbox"] {
        if floors(node(type)) {
            problems.append("\(type) with no Height should floor at zero")
        }
    }

    return problems
}

// GrMobTextMeasure: the memo behind measure and textWidth (N-139 P9a).
//
// What is pinned is the COUNT of typesets, because the memo's whole job is to
// make a repeat free, and a width that came out right from a fresh typeset
// every time would pass any check of the width alone. Each case below fails
// on its own mutation: no run memo (the repeat typesets), a key without the
// size or the weight (the new style is answered from the old), no whole-
// string memo's run reuse (a reordered phrase typesets again), no cliff (the
// count past capacity never refills), and a walk that bypasses the memo.
func checkTextMeasureMemo() -> [String] {
    var problems: [String] = []
    let memo = GrMobTextMeasure(capacity: 8)

    // A memoised width is the uncached typeset, to the bit.
    let uncached = GrMobMinContent.typeset(
        "Columns", font: GrMobMinContent.systemFont(size: 17, trait: 0))
    if memo.width(of: "Columns", size: 17, trait: 0) != uncached {
        problems.append("the memo's width of \"Columns\" is not the uncached typeset's \(uncached)")
    }
    _ = memo.width(of: "Columns", size: 17, trait: 0)
    if memo.typesets != 1 {
        problems.append("a repeated run typeset again: \(memo.typesets) typesets for one run")
    }
    _ = memo.width(of: "Columns", size: 34, trait: 0)
    _ = memo.width(of: "Columns", size: 17, trait: 0.4)
    if memo.typesets != 3 {
        problems.append("a new size and a new weight should each typeset once: \(memo.typesets), want 3")
    }

    // The whole-string memo answers min-content from the run memo: a phrase
    // costs its new words only, and is the widest of them.
    let before = memo.typesets
    let phrase = memo.widest(in: "Rows, Columns & spacing", size: 17, trait: 0)
    if memo.typesets - before != 3 {
        problems.append("\"Rows, Columns & spacing\" should typeset its 3 new runs, not \(memo.typesets - before)")
    }
    let runs = ["Rows,", "Columns", "&", "spacing"].map { memo.width(of: $0, size: 17, trait: 0) }
    if phrase != runs.max() {
        problems.append("widest should be the widest run: \(phrase) vs \(runs)")
    }
    let reordered = memo.typesets
    _ = memo.widest(in: "spacing & Columns", size: 17, trait: 0)
    if memo.typesets != reordered {
        problems.append("a phrase of known runs typeset \(memo.typesets - reordered) of them again")
    }

    // Past capacity the memo empties and refills: still right, and a run
    // forgotten in the clearing is typeset again.
    for i in 0..<12 { _ = memo.width(of: "w\(i)", size: 17, trait: 0) }
    let cleared = memo.typesets
    if memo.width(of: "Columns", size: 17, trait: 0) != uncached || memo.typesets != cleared + 1 {
        problems.append("past capacity a cleared run should typeset once more and measure the same")
    }

    // The walk goes through the shared memo: a second pass over the same
    // tree typesets nothing. The words are invented so no earlier check in
    // this process has typeset them.
    let tree = GrMobNode(type: "Row", key: "", props: [:], style: nil, children: [
        GrMobNode(type: "Text", key: "", props: ["content": "zqxmemo alphamemo"], style: nil, children: []),
        GrMobNode(type: "Button", key: "", props: ["label": "betamemo"], style: nil, children: []),
    ])
    let first = GrMobTextMeasure.shared.typesets
    let w1 = GrMobMinContent.width(of: tree)
    let second = GrMobTextMeasure.shared.typesets
    let w2 = GrMobMinContent.width(of: tree)
    if second == first {
        problems.append("the walk typeset nothing on its first pass: it is not reaching GrMobTextMeasure.shared")
    }
    if GrMobTextMeasure.shared.typesets != second || w1 != w2 {
        problems.append("a second pass over the same tree typeset \(GrMobTextMeasure.shared.typesets - second) runs; want 0")
    }
    return problems
}
