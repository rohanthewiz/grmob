import Accessibility
import SwiftUI

/// Swift mirror of Go's core.Style, decoded from the tree/patch JSON.
///
/// Field names in the JSON are the Go struct's exported names verbatim
/// ("FontSize", "TextColor", ...) because core.Style's json tags set no names
/// — every tag on it is `,omitzero`, which changes what is *present* and never
/// what a present field is called. Every read below defaults a missing key to
/// the zero value, so an omitted field and a field written as zero decode
/// alike; that equivalence is the contract those tags rely on, and it predates
/// them.
/// Only the subset the Go DSL can actually produce today is mapped; the
/// web-oriented fields (Position, ZIndex, Animation, pseudo states) have no
/// SwiftUI analog at this layer and are intentionally ignored rather than
/// half-implemented. Transition IS mapped: Go declares it, SwiftUI drives
/// the frames (see swiftUIAnimation and grMobTransition below).
///
/// This is a value type swapped wholesale by `update-style` patches — the
/// exact analog of the Kotlin data class held in a `mutableStateOf`.
struct GrMobStyle: Equatable {
    struct Edges: Equatable {
        var top = 0, right = 0, bottom = 0, left = 0
        static let zero = Edges()
        var insets: EdgeInsets {
            EdgeInsets(top: CGFloat(top), leading: CGFloat(left),
                       bottom: CGFloat(bottom), trailing: CGFloat(right))
        }
    }

    /// Go's core.ValueRange: where a valued control sits inside its range.
    ///
    /// The three numbers are carried as the strings they arrive as, unparsed,
    /// and that is the shape of what this platform can do with them rather
    /// than laziness — see grMobValueText for the whole argument. `text` is
    /// the member with somewhere to go.
    struct ValueRange: Equatable {
        var now = "", min = "", max = "", text = ""
    }

    var fontSize: CGFloat = 0
    var fontWeight: Int = 0
    var textColor: Color?
    var background: Color?
    var padding: Edges = .zero

    /// How far a box's content starts inside its painted edge: the padding,
    /// plus the border's width on every side when a border is drawn.
    ///
    /// CSS's border-box. On the web a 2px border pushes a box's children 2px
    /// in; the border only paints (GrMobBorderUnder), so without the extra
    /// inset a child at the top edge sat in the stroke's ring (it was drawn
    /// under the stroke while the border was an overlay). comps.Spinner
    /// showed it: the orbiting dot overlapped the ring's rim instead of
    /// sitting just inside it (and on Compose, whose Modifier.border also
    /// reserves nothing, a round clip cut it in half — the same fix is in
    /// GrMobStyle.kt's boxModifier).
    ///
    /// The same two-part guard GrMobBorderUnder uses, so a width with no colour,
    /// which paints nothing, moves nothing either.
    var contentInsets: EdgeInsets {
        let b = borderInset
        return EdgeInsets(top: CGFloat(padding.top) + b, leading: CGFloat(padding.left) + b,
                          bottom: CGFloat(padding.bottom) + b, trailing: CGFloat(padding.right) + b)
    }

    /// The border's width when one is drawn, else zero. See contentInsets.
    var borderInset: CGFloat {
        borderColor != nil && borderWidth > 0 ? borderWidth : 0
    }
    var margin: Edges = .zero
    var borderRadius: CGFloat = 0
    /// Go's core.Corners: a radius per corner, or nil when the node named
    /// none and borderRadius is the shape. Read through grMobShape, never
    /// directly, so the precedence lives in one place.
    var corners: GrMobCorners? = nil
    var shadow: CGFloat = 0
    /// core.Rotate: clockwise degrees about the node's own centre. A paint
    /// transform, not a layout one — `.rotationEffect` turns the rendered view
    /// and leaves the frame it reported to its parent alone, matching CSS
    /// `transform` and Compose's `Modifier.rotate`. Carried unnormalised; see
    /// core.Style.Rotate for why the winding is the caller's to choose.
    var rotate: CGFloat = 0
    /// core.Spin: milliseconds per revolution, negative for anticlockwise, 0
    /// for still. Applied by GrMobLoop beside `rotate`.
    var spin: Int = 0

    /// core.Glide: milliseconds per pass of the box's own width toward the
    /// leading edge, negative for the other way, 0 for still. Applied by
    /// GrMobLoop in the translation's place; while it is non-zero the two
    /// translate fields below are not applied (core.Glide, "It replaces
    /// Translate on its node").
    var glide: Int = 0
    /// core.Opacity, as written on the wire, which is NOT the alpha. Zero means
    /// "unset" (opaque), and an alpha of zero arrives as core.OpacityClear
    /// (-1). `alpha` below is the reading; this stays a decode of the JSON,
    /// the arrangement flexShrink and shrinkFactor have.
    var opacity: CGFloat = 0

    /// The alpha this style asks for: 1 when nothing was set (the CSS initial
    /// value), 0 for core.OpacityClear, and the number otherwise, clamped to
    /// [0, 1] as CSS clamps it.
    ///
    /// The mirror of core.Style.OpacityFactor, and the only place in this
    /// runtime that knows what an Opacity of -1 means.
    var alpha: CGFloat {
        if opacity == 0 { return 1 }
        if opacity == -1 { return 0 }
        return min(max(opacity, 0), 1)
    }

    /// core.Translate, one axis each, as GrMobShift.parse resolves it. Applied
    /// by GrMobTranslate just outside the two rotations.
    var translateX: GrMobShift = .zero
    var translateY: GrMobShift = .zero
    /// core.MirrorsRTL: reflect the painted box about its own vertical centre
    /// line under a right-to-left layout. Applied in grMobBox as
    /// `.flipsForRightToLeftLayoutDirection`, between the fixed rotation and
    /// the spin; see core.MirrorsRTL for the order.
    var mirrorRTL: Bool = false
    /// core.Scale, as written on the wire, which is NOT the factor: zero means
    /// "unset" (1), and a scale of zero arrives as core.ScaleNone (-1).
    /// `scaleFactor` below is the reading, the arrangement opacity and alpha
    /// have.
    var scale: CGFloat = 0

    /// The factor this style asks for: 1 when nothing was set, 0 for
    /// core.ScaleNone or any other negative, the number otherwise, and 1 for
    /// a non-finite one. The mirror of core.Style.ScaleFactor and of
    /// GrMobStyle.kt's scaleOf; wasm/verify's scale_test.go pins both arms.
    var scaleFactor: CGFloat {
        if scale == 0 || !scale.isFinite { return 1 }
        if scale < 0 { return 0 }
        return scale
    }

    /// core.RotateY: degrees about the node's own vertical centre line, in
    /// perspective, leading-relative. Applied by GrMobTurn inside GrMobMotion,
    /// outside the reflection and inside the spin; see core.RotateY.
    var rotateY: CGFloat = 0
    /// core.BackfaceHidden: GrMobTurn collapses the node while its own
    /// rotateY has turned it away (core.Style.TurnedAway).
    var backfaceHidden: Bool = false
    /// core.Overflow. Only "hidden" is read, as a clip to the box (see
    /// grMobShape): it keeps a child translated out of its parent
    /// (a Drawer's shut panel) from drawing over what sits beside the parent.
    var overflow: String = ""
    var align: String = ""
    var display: String = ""
    var width: String = ""
    /// core.MaxWidth: CSS `max-width`, in the forms GrMobMaxWidth.limit reads.
    /// Applied by GrMobMaxWidthLayout at the outside of grMobBox's chain, and
    /// folded into grMobDimension when a rigid Width would otherwise ignore it.
    var maxWidth: String = ""
    /// core.MinWidth: CSS `min-width`, in points. Applied by grMobMinimum as a
    /// flexible frame's minimum, just outside the declared dimensions.
    var minWidth: String = ""
    var height: String = ""
    /// core.MinHeight: CSS `min-height`, in points; see minWidth.
    var minHeight: String = ""
    var borderColor: Color?
    /// core.AccentColor: the tint of a platform-drawn control — Toggle,
    /// Slider — applied with `.tint` by the renderer. Nil leaves the system
    /// colour. See core.Style's AccentColor.
    var accentColor: Color?
    var borderWidth: CGFloat = 0
    var gap: CGFloat = 0
    /// core.RowGap / core.ColumnGap: the per-axis spacings. CSS `gap` IS
    /// `row-gap` plus `column-gap`, so these are not extra properties beside
    /// Gap but the two halves of it, and an axis value set explicitly wins
    /// over the isotropic one. Read through verticalGap/horizontalGap below
    /// rather than directly — a container knows its own axis and should ask
    /// for that axis's spacing, not pick between three fields itself.
    var rowGap: CGFloat = 0
    var columnGap: CGFloat = 0
    var justifyContent: String = ""
    var alignItems: String = ""
    /// core.Style.AlignSelf: this child's cross-axis placement inside its
    /// Row or Column, overriding the container's AlignItems for it alone
    /// (CSS `align-self`). "" defers to the container. Read by
    /// GrMobFlexLayout and GrMobWrapLayout through FlexChildren, which is
    /// where the cross axis has an identity (N-100).
    var alignSelf: String = ""
    var flexGrow: CGFloat = 0

    /// core.FlexBasis, as written. Only a zero basis is read (see zeroBasis):
    /// it is the one value core's widgets write, always beside a FlexGrow, to
    /// divide a row by weight regardless of what each box holds.
    var flexBasis: String = ""

    /// Whether this is a zero flex-basis ("0", "0px", "0%"): a flex item whose
    /// base size is nothing but its own padding, so the free space its
    /// container shares out by weight is the whole line rather than what is
    /// left after each item's content. See GrMobFlexZeroBasis in Renderer.swift.
    var zeroBasis: Bool {
        ["0", "0px", "0%"].contains(flexBasis.trimmingCharacters(in: .whitespaces))
    }

    /// core.Style.FlexShrink, as written — which is NOT the shrink factor.
    ///
    /// Zero means "unset" here, as it does for every other number in a
    /// core.Style, and flex-shrink is the one property whose CSS initial value
    /// is not zero. So the Go side spells a factor of zero as core.ShrinkNone
    /// (-1) and this field carries that verbatim; `shrinkFactor` is the
    /// reading. Storing the raw number rather than the reading keeps this
    /// struct a decode of the JSON and puts the one rule in one place.
    var flexShrink: CGFloat = 0

    /// The shrink factor this style asks for: 1 when nothing was set (the CSS
    /// initial value), 0 for core.ShrinkNone, and the number otherwise.
    ///
    /// The mirror of core.Style.ShrinkFactor, and the only place in this
    /// runtime that knows what -1 means.
    var shrinkFactor: CGFloat {
        if flexShrink == 0 { return 1 }
        if flexShrink == -1 { return 0 }
        return flexShrink
    }

    /// core.FlexWrap: "wrap" or "nowrap" (empty when unset). Read by GrMobRow only.
    var flexWrap: String = ""
    /// core.FlexDirection: "row" or "column" (empty when unset). Read by
    /// GrMobScroll only — every other container here has its axis fixed by
    /// construction (an HStack is an HStack), so the field would tell them
    /// nothing they do not already know. A Scroll is the one type with both
    /// spellings, and core.Horizontal() is how Go asks for the sideways one.
    var flexDirection: String = ""
    /// core.Style.Position, carried for its "sticky" value alone. The other
    /// three (relative/absolute/fixed) still have no analog at this layer;
    /// sticky does — a pinned Section header inside a LazyVStack is exactly
    /// what CSS sticky positioning means in a scrolling list. Read by
    /// GrMobList only; core.StickyHeader is the Go spelling.
    var position: String = ""
    /// Go's core.StackAlignment, verbatim: "top-start", "bottom", ... or ""
    /// for a layer that takes the stack's centre. Read by GrMobZStack alone,
    /// through grMobStackAnchor in GrMobStack.swift — it is a *layer*
    /// property, and a node that is not a layer of an overlay has no use for
    /// it. (The mapping used to live here and return a SwiftUI Alignment; it
    /// moved to the pure file when the stack stopped placing layers with a
    /// frame, so that ios/verify could measure it.)
    var stackAlign: String = ""
    var lineHeight: Int = 0
    /// core.MaxLines: the most lines a Text draws, truncated at the tail; 0
    /// for no limit. Read by GrMobText, and by GrMobMinContent, which floors
    /// a capped Text at zero as CSS's overflow:hidden does.
    var maxLines: Int = 0
    var accessibilityLabel: String = ""
    var accessibilityHint: String = ""
    var accessibilityHidden: Bool = false
    /// Set at render time, never parsed: this container's label is the whole
    /// of what it says, because every child it has is AccessibilityHidden (or
    /// it has none). See GrMobNode.containerStyle for why it is computed from
    /// the live children, and grMobAccessibility for what it changes.
    var labelOnly: Bool = false
    /// Set at render time, never parsed, like labelOnly: two or more operable
    /// members sit below this labelled container, so it keeps them as
    /// elements rather than merging them into itself. See
    /// GrMobNode.holdsControls.
    var holdsControls: Bool = false
    /// Go's core.Role, verbatim; mapped to traits by grMobTraitsFor below.
    var accessibilityRole: String = ""
    /// Go's core.Style.AccessibilityHeadingLevel: 1-6, or 0 for a heading that
    /// does not state its tier. Read only when the role is "heading"; see
    /// grMobHeadingLevel below.
    var accessibilityHeadingLevel: Int = 0
    /// Go's core.SelectedState, verbatim: "true", "false", or "" for a node
    /// that makes no claim. Mapped to a trait by grMobSelectedTrait below.
    var accessibilitySelected: String = ""
    /// Go's core.CurrentKind, verbatim: "page", "step", "true", or "" for a
    /// node that is not the current item of a set. Folded into .isSelected by
    /// grMobCurrentTrait below.
    var accessibilityCurrent: String = ""
    /// Go's core.Style.AccessibilityKeyShortcuts, verbatim (aria-keyshortcuts
    /// spelling). Read by GrMobButton through grMobKeyChord: its first
    /// page-global chord becomes the button's .keyboardShortcut.
    var accessibilityKeyShortcuts: String = ""
    /// Go's core.ValueRange, verbatim: where a valued control sits inside its
    /// range. Only `text` is read — see grMobValueText below and the note on
    /// the three numbers this platform cannot say.
    var accessibilityValue: ValueRange = ValueRange()
    /// Platform disabled state; see Go's core.Style.Disabled.
    var disabled: Bool = false
    /// Go's core.Style.Inert: the keyboard half only. RenderNode opens
    /// \.grMobInert at this node and the UIKit text controls under it refuse
    /// focus and the responder; see GrMobInert.swift.
    var inert: Bool = false
    var transition: String = ""

    /// The spacing between items stacked along one axis, resolving the CSS
    /// shorthand the way a browser does: the axis longhand when it is set,
    /// the isotropic Gap otherwise.
    ///
    ///     Column / List / Scroll  ── stack vertically ──▶ verticalGap   (RowGap)
    ///     Row                     ── stack horizontally ▶ horizontalGap (ColumnGap)
    ///     wrapping Row            ── both: items along horizontalGap,
    ///                                wrapped lines apart by verticalGap
    ///
    /// Named for the axis they space along rather than for the CSS property
    /// they come from, because `row-gap` spaces items *vertically* (it is the
    /// gap between rows) and reading the field name as the direction is the
    /// mistake this pair exists to make impossible.
    var verticalGap: CGFloat { rowGap != 0 ? rowGap : gap }

    var horizontalGap: CGFloat { columnGap != 0 ? columnGap : gap }

    /// The Go Transition declaration as a SwiftUI Animation, or nil when the
    /// node doesn't animate. Canonical Go form is "<ms>ms <easing>"
    /// (core.Transition); the CSS longhand ("all 0.3s ease") is tolerated —
    /// unknown tokens are skipped. The easing keywords map onto the CSS
    /// spec's cubic-bezier control points so one Go declaration animates
    /// with the same curve on every platform.
    var swiftUIAnimation: Animation? {
        var durationMs = 0
        var easing = "ease"
        for token in transition.split(separator: " ") {
            if token.hasSuffix("ms"), let v = Int(token.dropLast(2)) {
                durationMs = v
            } else if token.hasSuffix("s"), let v = Double(token.dropLast(1)) {
                durationMs = Int(v * 1000)
            } else if ["linear", "ease", "ease-in", "ease-out", "ease-in-out"].contains(String(token)) {
                easing = String(token)
            }
        }
        guard durationMs > 0 else { return nil }
        let d = Double(durationMs) / 1000
        switch easing {
        case "linear": return .linear(duration: d)
        case "ease-in": return .timingCurve(0.42, 0, 1, 1, duration: d)
        case "ease-out": return .timingCurve(0, 0, 0.58, 1, duration: d)
        case "ease-in-out": return .timingCurve(0.42, 0, 0.58, 1, duration: d)
        default: return .timingCurve(0.25, 0.1, 0.25, 1, duration: d) // "ease"
        }
    }

    static func parse(_ obj: [String: Any]?) -> GrMobStyle? {
        guard let obj else { return nil }
        func num(_ key: String) -> CGFloat { CGFloat((obj[key] as? NSNumber)?.doubleValue ?? 0) }
        func int(_ key: String) -> Int { (obj[key] as? NSNumber)?.intValue ?? 0 }
        func str(_ key: String) -> String { obj[key] as? String ?? "" }

        var s = GrMobStyle()
        s.fontSize = num("FontSize")
        s.fontWeight = int("FontWeight")
        s.textColor = parseColor(str("TextColor"))
        s.background = parseColor(str("Background"))
        s.padding = parseEdges(obj["Padding"] as? [String: Any])
        s.margin = parseEdges(obj["Margin"] as? [String: Any])
        s.borderRadius = num("BorderRadius")
        s.corners = GrMobCorners.parse(obj["Corners"] as? [String: Any])
        s.shadow = num("Shadow")
        s.rotate = num("Rotate")
        s.spin = int("Spin")
        s.glide = int("Glide")
        s.opacity = num("Opacity")
        s.translateX = GrMobShift.parse(str("TranslateX"))
        s.translateY = GrMobShift.parse(str("TranslateY"))
        s.mirrorRTL = obj["MirrorRTL"] as? Bool ?? false
        s.scale = num("Scale")
        s.rotateY = num("RotateY")
        s.backfaceHidden = obj["BackfaceHidden"] as? Bool ?? false
        s.overflow = str("Overflow")
        s.align = str("Align")
        s.display = str("Display")
        s.width = str("Width")
        s.maxWidth = str("MaxWidth")
        s.minWidth = str("MinWidth")
        s.height = str("Height")
        s.minHeight = str("MinHeight")
        s.borderColor = parseColor(str("BorderColor"))
        s.accentColor = parseColor(str("AccentColor"))
        s.borderWidth = num("BorderWidth")
        s.gap = num("Gap")
        s.rowGap = num("RowGap")
        s.columnGap = num("ColumnGap")
        s.justifyContent = str("JustifyContent")
        s.alignItems = str("AlignItems")
        s.alignSelf = str("AlignSelf")
        s.flexGrow = num("FlexGrow")
        s.flexBasis = str("FlexBasis")
        s.flexShrink = num("FlexShrink")
        s.flexWrap = str("FlexWrap")
        s.flexDirection = str("FlexDirection")
        s.position = str("Position")
        s.stackAlign = str("StackAlign")
        s.lineHeight = int("LineHeight")
        s.maxLines = max(int("MaxLines"), 0)
        s.accessibilityLabel = str("AccessibilityLabel")
        s.accessibilityHint = str("AccessibilityHint")
        s.accessibilityHidden = obj["AccessibilityHidden"] as? Bool ?? false
        s.accessibilityRole = str("AccessibilityRole")
        s.accessibilityHeadingLevel = int("AccessibilityHeadingLevel")
        s.accessibilitySelected = str("AccessibilitySelected")
        s.accessibilityCurrent = str("AccessibilityCurrent")
        s.accessibilityKeyShortcuts = str("AccessibilityKeyShortcuts")
        s.accessibilityValue = parseValueRange(obj["AccessibilityValue"] as? [String: Any])
        s.disabled = obj["Disabled"] as? Bool ?? false
        s.inert = obj["Inert"] as? Bool ?? false
        s.transition = str("Transition")
        return s
    }

    /// Go's core.ValueRange. Absent and all-empty both mean "not a valued
    /// control": the first is a Style that never set one, the second is one
    /// whose range went back to its zero value.
    private static func parseValueRange(_ obj: [String: Any]?) -> ValueRange {
        guard let obj else { return ValueRange() }
        func str(_ key: String) -> String { obj[key] as? String ?? "" }
        return ValueRange(now: str("Now"), min: str("Min"),
                          max: str("Max"), text: str("Text"))
    }

    /// Go's EdgeInsets carries per-side values plus Horizontal/Vertical
    /// shorthands; the shorthand fills any side not set explicitly, which
    /// matches how the DSL's PaddingHorizontal-style helpers are used.
    ///
    /// Every one of the six is `json:",omitzero"` on the Go side, so a key
    /// that is absent here is a field that was zero there. Nothing below needs
    /// to change for that, and the reason is the `explicit != 0` test: this
    /// function has always defined a zero side as "unset, take the axis", so
    /// "absent" and "present and zero" were already the same question. The
    /// `?? 0` is what makes them the same answer — do not replace it with an
    /// optional thinking it recovers a distinction, because Go no longer sends
    /// one.
    private static func parseEdges(_ obj: [String: Any]?) -> Edges {
        guard let obj else { return .zero }
        func int(_ key: String) -> Int { (obj[key] as? NSNumber)?.intValue ?? 0 }
        let h = int("Horizontal"), v = int("Vertical")
        func side(_ name: String, _ shorthand: Int) -> Int {
            let explicit = int(name)
            return explicit != 0 ? explicit : shorthand
        }
        return Edges(top: side("Top", v), right: side("Right", h),
                     bottom: side("Bottom", v), left: side("Left", h))
    }

    /// Accepts CSS-style #RGB, #RRGGBB, and #RRGGBBAA (Go emits the latter two).
    static func parseColor(_ hex: String?) -> Color? {
        guard let hex, hex.hasPrefix("#") else { return nil }
        let s = String(hex.dropFirst())
        guard let v = UInt64(s, radix: 16) else { return nil }
        let r, g, b, a: Double
        switch s.count {
        case 3:
            r = Double((v >> 8) & 0xF) * 17
            g = Double((v >> 4) & 0xF) * 17
            b = Double(v & 0xF) * 17
            a = 255
        case 6:
            r = Double((v >> 16) & 0xFF)
            g = Double((v >> 8) & 0xFF)
            b = Double(v & 0xFF)
            a = 255
        case 8: // CSS byte order: RRGGBBAA — alpha last
            r = Double((v >> 24) & 0xFF)
            g = Double((v >> 16) & 0xFF)
            b = Double((v >> 8) & 0xFF)
            a = Double(v & 0xFF)
        default:
            return nil
        }
        return Color(.sRGB, red: r / 255, green: g / 255, blue: b / 255, opacity: a / 255)
    }
}

/// Per-axis "fill the space you were given" flags, computed by a flex parent
/// for each child.
///
/// Two separate axes rather than one enum because the two reasons a child
/// fills are independent and can both apply at once: **main**-axis fill comes
/// from FlexGrow (the child was allotted a slice of the leftover space by
/// GrMobFlexStack), and **cross**-axis fill comes from the container's
/// `AlignItems: "stretch"`. A grown, stretched child in a Row fills both.
///
/// The layout arithmetic itself lives in GrMobFlexStack — it proposes each
/// child an exact size. This modifier is the other half of that handshake:
/// a proposal is only an offer, and a Text or a styled Box would take its
/// ideal size and leave the rest of the region empty (with its background
/// unpainted) without a flexible frame telling it to accept.
struct GrMobGrow: Equatable {
    var fillWidth = false
    var fillHeight = false
    /// A floor rather than a fill: the child is at least this tall and may
    /// be taller. Zero means no floor. It exists for one parent, Scroll,
    /// whose main axis is unbounded — there is no leftover space for
    /// FlexGrow to claim, so a grow child inside it is given the viewport
    /// height as a minimum instead (see GrMobScroll), the same thing the
    /// DOM does for `flex-grow` under `overflow: auto` and Compose does
    /// with heightIn(min = viewport).
    var minHeight: CGFloat = 0
    /// A Row's flex item whose points Width may be squeezed below the
    /// declared size, down to the floor GrMobMinContent gives it, as CSS
    /// flex-shrink squeezes a box with `width: 110px`. grMobDimension then
    /// draws that Width as a flexible frame (0, ideal w, max w) in place of a
    /// rigid one. A rigid frame reports the declared width whatever the Row
    /// proposes, so a slot the solver had narrowed was drawn over.
    ///
    /// Set only for an Image with a src (FlexChildren), the one node type
    /// whose floor can sit between zero and its declared width
    /// (GrMobMinContent.imageFloor). Every other declared Width floors at
    /// its own size (Canvas, and Image until its bitmap arrives) or at 0,
    /// and making those squeezable would move rows no check has looked at.
    var squeezesWidth = false
    /// A Column's child whose percentage Height the Column's layout resolves
    /// against its own extent, as a floor (GrMobFlexSolver.percentFloors), as
    /// CSS resolves a percentage height against the parent's definite height
    /// (N-170). grMobBox then draws that Height as a fill, which takes the
    /// slot the layout gives it, in place of containerRelativeFrame, which
    /// took a fraction of the nearest container (a ScrollView's viewport, or
    /// the window) rather than of the parent. "100%" has always been a fill,
    /// and since N-165 had the floor; this carries the same to "50%".
    var percentHeightResolved = false
    /// A Column's child whose percentage Width the Column resolves against
    /// its own cross extent (GrMobFlexPercentCross, N-170). grMobBox draws
    /// that Width as a fill, which takes the fraction the layout proposes, in
    /// place of containerRelativeFrame's fraction of the nearest container.
    var percentWidthResolved = false

    static let none = GrMobGrow()
    static let horizontal = GrMobGrow(fillWidth: true)
    static let vertical = GrMobGrow(fillHeight: true)

    /// Adds `other`'s axes to this one — how a container combines a child's
    /// main-axis growth with its own cross-axis stretch.
    func union(_ other: GrMobGrow) -> GrMobGrow {
        GrMobGrow(fillWidth: fillWidth || other.fillWidth,
                  fillHeight: fillHeight || other.fillHeight,
                  minHeight: max(minHeight, other.minHeight),
                  squeezesWidth: squeezesWidth || other.squeezesWidth,
                  percentHeightResolved: percentHeightResolved || other.percentHeightResolved,
                  percentWidthResolved: percentWidthResolved || other.percentWidthResolved)
    }
}

/// Event dispatch for gesture-bearing boxes, injected as a plain closure so
/// this file stays free of GrMobRuntime — the verify harness compiles the
/// style/node/store layer without Renderer.swift or the runtime, and an
/// EnvironmentKey referencing the runtime type would drag them in.
/// GrMobRoot fills it in from the live runtime.
private struct GrMobDispatchKey: EnvironmentKey {
    static let defaultValue: (@MainActor (String) -> Void)? = nil
}

extension EnvironmentValues {
    var grMobDispatch: (@MainActor (String) -> Void)? {
        get { self[GrMobDispatchKey.self] }
        set { self[GrMobDispatchKey.self] = newValue }
    }
}

/// Whether this view sits inside a core.AccessibilityHidden subtree.
///
/// # What it is for
///
/// `.accessibilityHidden(true)` prunes a subtree from VoiceOver and from
/// nothing else. A keyboard chord declared inside it is still live: a screen
/// behind a modal, or a shut Drawer panel, kept answering its shortcut on a
/// hardware keyboard while the reader could not reach anything in it. The web
/// and Compose both skip a hidden subtree when they route a chord, and so does
/// this runtime's own F-key walk (GrMobRuntime.functionKeyTarget) — SwiftUI's
/// keyboardShortcut was the one route left, because it is resolved by SwiftUI
/// rather than by a walk of ours.
///
/// # Why the environment and not the node
///
/// The fact is about ANCESTORS. A renderer building one node's view has the
/// node and not the path above it, and the hidden ancestor may be several
/// containers up. The environment is the one thing SwiftUI already propagates
/// down a view tree, and grMobAccessibility sets it at exactly the point it
/// calls accessibilityHidden — so the two cannot drift apart.
private struct GrMobAccessibilityHiddenKey: EnvironmentKey {
    static let defaultValue: Bool = false
}

extension EnvironmentValues {
    var grMobAccessibilityHidden: Bool {
        get { self[GrMobAccessibilityHiddenKey.self] }
        set { self[GrMobAccessibilityHiddenKey.self] = newValue }
    }
}

/// Tap/long-press wiring for nodes that don't draw their own control (Button
/// and the inputs handle their own interaction). Inserted into grMobBox
/// after the background layer, so the touch target is the visible box —
/// padding included, margin excluded — matching the Android renderer.
///
/// The accessibility half (the button trait and the actions that let a
/// VoiceOver user activate a row, and reach its long-press action by name,
/// without touch) is not here: see GrMobGestureAccessibility for why it sits
/// further out in the chain than the gestures do.
private struct GrMobGestures: ViewModifier {
    let onTap: String
    let onLongPress: String
    let disabled: Bool
    /// core.AccessibilityKeyShortcuts. A page-global chord presses the box's
    /// tap, as it presses any node with an onClick on the web and Compose.
    let keyShortcuts: String
    @Environment(\.grMobDispatch) private var dispatch

    func body(content: Content) -> some View {
        // A disabled node keeps its callback IDs — Go still has the handlers
        // registered (see core.Style.Disabled) — and simply stops recognizing
        // gestures, which also removes the accessibility actions below so
        // VoiceOver stops offering an activation that would do nothing.
        // `.disabled(true)` in grMobBox handles the controls; this handles
        // the plain boxes and rows, which draw no control of their own.
        if disabled || (onTap.isEmpty && onLongPress.isEmpty) {
            content
        } else {
            content
                // Transparent regions of the box must still hit-test.
                .contentShape(Rectangle())
                .grMobOnTap(onTap, dispatch)
                .grMobOnLongPress(onLongPress, dispatch)
                // Only a tap is pressed by a chord, as on the other targets,
                // whose key walks click a node's onClick. Inside this
                // modifier's body rather than as another step of
                // GrMobBoxModifier's chain, which SILGen does not survive
                // growing (see GrMobAccessibilityModifier). A disabled box
                // took the branch above, so its chords are gone with its tap.
                .grMobBoxKeyShortcuts(onTap.isEmpty ? "" : keyShortcuts) { dispatch?(onTap) }
        }
    }
}

extension View {
    @ViewBuilder fileprivate func grMobOnTap(
        _ id: String, _ dispatch: (@MainActor (String) -> Void)?
    ) -> some View {
        if id.isEmpty {
            self
        } else {
            onTapGesture { dispatch?(id) }
        }
    }

    @ViewBuilder fileprivate func grMobOnLongPress(
        _ id: String, _ dispatch: (@MainActor (String) -> Void)?
    ) -> some View {
        if id.isEmpty {
            self
        } else {
            onLongPressGesture { dispatch?(id) }
        }
    }
}

/// The accessibility half of GrMobGestures: a tappable box is a button to
/// VoiceOver, activated by the tap's callback, with the long press offered as
/// a named action.
///
/// # Why it is applied outside grMobAccessibility, not with the gestures
///
/// It used to ride on the gestures, inside the background. That put the trait
/// and the actions on the box's *content*, which grMobAccessibility then
/// combines when the node has a label. A trait or an action applied to a
/// container that is not yet an accessibility element is handed to each
/// element inside it, so every child became an interactive element of its
/// own, and `.combine` keeps interactive children as separate elements. On a
/// simulator, XCUITest read each of comps.Calendar's day cells as
///
///     Button  "Wednesday, March 11, 2026, today"     the combined cell
///       Button  "11"                                 the numeral, with the trait
///       Button  (no label, 0×0)                      the hidden dot row's slot
///
/// so VoiceOver could stop on a bare numeral, and an accessibilityValue on the
/// cell never reached the element that carried the label. Applied after the
/// combine, the trait and the actions describe the one combined element, and
/// the cell reads as a single button.
///
/// A node with no label is not combined, and for it this changes nothing a
/// reader hears: the modifiers still meet a container that is not an element
/// and still reach each child, which is what they reached before.
///
/// Disabled drops both, for GrMobGestures' reason: an activation that would do
/// nothing should not be offered.
/// grMobAccessibility followed by GrMobGestureAccessibility, as the one step
/// GrMobBoxModifier's chain takes for both. See the note at the call site.
///
/// `quiet` is a container with nothing to say (see grMobStatesNoSemantics):
/// GrMobHidden then states nothing at all, and the elements below it hide
/// themselves when it is hidden. The gestures' half is already the identity
/// for such a node, which has no tap.
struct GrMobAccessibilityModifier: ViewModifier {
    let style: GrMobStyle?
    let onTap: String
    let onLongPress: String
    var quiet: Bool = false

    func body(content: Content) -> some View {
        content
            .grMobAccessibility(style, quiet: quiet)
            .modifier(GrMobGestureAccessibility(onTap: onTap, onLongPress: onLongPress,
                                                disabled: style?.disabled ?? false,
                                                isLink: style?.accessibilityRole == "link"))
    }
}

/// core.AccessibilityHidden on this platform: hides the node and its subtree
/// when `hidden`, and states nothing at all when not.
///
/// # Why "nothing" and not `accessibilityHidden(false)`
///
/// SwiftUI settles accessibilityHidden by the OUTERMOST value stated, not by
/// "any ancestor hidden". A container that says `false` re-exposes every
/// hidden view inside it, however deep, and that is true whether the hidden
/// view is a leaf, a container or a labelled element. Measured with XCUITest
/// on the iOS 26.5 simulator, in a plain SwiftUI app with none of this
/// runtime in it:
///
///	inside                               outside                   found
///	───────────────────────────────────  ────────────────────────  ─────
///	Text.hidden(true)                    VStack (nothing stated)   no
///	Text.hidden(true)                    VStack.hidden(false)      yes
///	VStack.hidden(true) > Text           VStack.hidden(false)      yes
///	Text.hidden(true)                    .hidden(false), 2 levels  yes
///	Text.hidden(true).hidden(false)      (one view)                yes
///	Text.hidden(true)                    hidden(true, isEnabled:   no
///	                                       false)
///	VStack > Text                        hidden(true, isEnabled:   no
///	                                       true)
///
/// Every node used to take `accessibilityHidden(hidden)`, so every node that
/// was not hidden said `false`, the screen's root among them, and no
/// AccessibilityHidden anywhere below it hid anything. That was the state
/// from N-106 (2026-10-10, when hidden stopped being a branch) to N-171. A
/// shut comps.Drawer's destinations and Close button were in XCUITest's
/// tree. A walk of UIKit's accessibility containers (accessibilityElements,
/// isAccessibilityElement, accessibilityElementsHidden: what VoiceOver
/// navigates) read a flipped comps.Gallery card's back and then its front's
/// title, description and picture, the cards off the stage, and the hidden
/// tap zones as unlabelled buttons. A copy of this runtime rendering one
/// hidden Text still showed it with a second hidden(true) added at the
/// node's outermost layer: the `false` doing it was an ancestor's, not
/// something later in the node's own chain.
///
/// # A container with nothing to say states nothing at all (N-174)
///
/// Any accessibility modifier on a view that is not an element, even one with
/// no effect, makes SwiftUI fold that view into its one visible element when
/// it has exactly one. The folded element's frame, which is where VoiceOver
/// draws its focus ring, is then the union of everything in the view, hidden
/// Text and Images included. Measured in a plain SwiftUI app on the iOS 26.5
/// simulator, through UIKit's accessibilityFrame, with an 80pt labelled cell
/// beside a hidden Text in an HStack:
///
///	the HStack states                       cell's frame
///	──────────────────────────────────────  ──────────────────────────────
///	nothing                                 its own text, 31pt
///	accessibilityAddTraits([])              its text and the hidden one, 117pt
///	accessibilityHidden(true, isEnabled:    the same, 117pt
///	  false)
///	accessibilityAddTraits([]), with a      each cell its own, about 33pt
///	  second visible cell
///	accessibilityElement(children:          its own, 29pt (the HStack is
///	  .contain), then the traits              an element itself)
///
/// Nothing tried on the hidden side stopped it: `.accessibilityElement(children:
/// .ignore)` inside or outside the hidden (outside it is a new, empty, visible
/// element), an empty label, a representation of nothing, a drawingGroup, a
/// hidden `.contain` element.
///
/// Every GrMob node used to state this modifier (and grMobRole's empty traits)
/// whether or not it had anything to say, so every container with one visible
/// element and a hidden sibling was folded. comps.StockTicker's tape group
/// spanned both copies (2194pt for 1085pt of quotes) and the Gallery's current
/// card the off-stage cards (724pt on a 354pt stage). Only the ring was wrong;
/// what was read was right.
///
/// So a Row, Column, Card, Box or ZStack that has no label, hint, role,
/// selection, current state, accessibility value or tap is `quiet`, and
/// states neither this nor grMobRole. Its hiding still reaches everything
/// below it, through the environment: grMobAccessibility raises
/// \.grMobAccessibilityHidden for the subtree whether or not the node is
/// quiet, and every node that is not quiet (each leaf, and each labelled or
/// tappable container) hides itself when it or an ancestor is hidden. A
/// leaf is an element already, and a labelled container is made one by
/// grMobA11yNamed, so the modifier on those folds nothing. Hiding stays an
/// argument, never the branch: `quiet` reads none of AccessibilityHidden, so
/// a Drawer's layers keep their identity as they flip (N-106).
///
/// Leaving the hiding to the elements means a Button inside a quiet face is
/// itself hidden and shown as the face turns, and a SwiftUI Button that has
/// been hidden and shown exposes its label Text as an element of its own. So
/// the Button's label hides in step with it: see GrMobControlLabelHidden.
///
/// List, Scroll and the other node types keep stating it: they draw parts of
/// their own (a List's section bands) that no node below them would hide.
///
/// # Why not a branch
///
/// `if hidden { content.accessibilityHidden(true) } else { content }` states
/// nothing when visible, but the branch is part of the content's structural
/// identity, which is the N-106 bug grMobAccessibility describes (the Drawer
/// rebuilt in place on every open and close, so its panel never slid).
/// iOS 18's `accessibilityHidden(_:isEnabled:)` is the same modifier type in
/// both states, so a node whose AccessibilityHidden flips keeps its identity,
/// and `isEnabled: false` is SwiftUI's own "this modifier has no effect".
///
/// # iOS 17
///
/// The two-argument form does not exist there, and neither does any other
/// accessibility modifier with a true identity value. iOS 17 keeps the
/// one-argument form, and with it the behaviour since N-106: hidden subtrees
/// are reachable, and nodes keep their identity when Hidden flips. The
/// alternative was a branch on iOS 17 only, which would bring back N-106's
/// rebuild (a Drawer that does not slide, the screen behind it losing its
/// scroll position and focus on every open), and no iOS 17 simulator runtime
/// is installed to measure either. The `#available` arm is decided once per
/// process, so it is not a branch that flips. A quiet container states the
/// old form there too: on iOS 17 it is the node itself that hides, as before,
/// since leaving it to the elements below is unmeasured where no iOS 17
/// runtime is installed (N-175).
private struct GrMobHidden: ViewModifier {
    let hidden: Bool
    /// A container with nothing to say: states nothing (iOS 18 and later).
    var quiet: Bool = false
    /// Whether this node or an ancestor is hidden. grMobAccessibility raises
    /// it outside this modifier, so it already holds this node's own flag;
    /// `hidden` is ORed in all the same so the arm reads plainly.
    @Environment(\.grMobAccessibilityHidden) private var inherited

    func body(content: Content) -> some View {
        // macOS 15 only for ios/verify, which typechecks this file for macOS
        // 14; the app itself is iOS.
        if #available(iOS 18.0, macOS 15.0, *) {
            // `quiet` is the branch, never hidden: a node's quietness does not
            // change when it is hidden or shown, so the identity holds.
            if quiet {
                content
            } else {
                content.accessibilityHidden(true, isEnabled: hidden || inherited)
            }
        } else {
            content.accessibilityHidden(hidden)
        }
    }
}

/// The hiding of a control's own label, in step with the control: what a
/// SwiftUI Button's label Text needs for the Button to stay one element after
/// it has been hidden and shown again (N-174).
///
/// # What goes wrong without it
///
/// SwiftUI merges a Button's label into the Button: one element, named by the
/// label or by an accessibilityLabel. Once the Button's hiding has gone from
/// on to off, whether its own modifier or an ancestor's flipped, the label
/// Text comes back as an element of its own under the Button, and a hit test
/// at the Button answers with that Text. Measured in plain SwiftUI on the iOS
/// 26.5 simulator, through XCTest's own hit test (XCAXClient_iOS
/// hitTestElement:withPoint:error:, which asks the app's accessibility
/// runtime, as an assistive technology's query does, not SwiftUI's view hit
/// testing), a Button labelled "Show" around a Text "⟲", hidden and then
/// shown:
///
///	what toggled                              children   hit test at its centre
///	────────────────────────────────────────  ─────────  ──────────────────────
///	nothing (never hidden)                    none       the Button
///	the Button's accessibilityHidden(true,    "⟲"        the "⟲" Text
///	  isEnabled:), or the one-argument form
///	an HStack around it (the Button states    "⟲"        the "⟲" Text
///	  false), with or without combine, a
///	  label or empty traits on the Button
///	the Button, and its label Text with the   none       the Button
///	  same isEnabled
///
/// Before N-174 no Button met this in the Gallery: the back face, a Scroll,
/// hid itself, and the Turn flip test found Show picture hittable after every
/// flip. Why a toggle above a ScrollView spares the Button when one above an
/// HStack does not was not measured. Since then a quiet face leaves the hiding
/// to every element below it (GrMobHidden reads the inherited flag; bisected,
/// this is the trigger), so the back's ⟲ "Show picture" toggled with each
/// Turn flip, came back with a "⟲" child, and XCUITest found no hit point for
/// it.
///
/// # How
///
/// Inside the control's label, so the environment it reads already carries
/// the control's own flag and every ancestor's (grMobAccessibility raises
/// \.grMobAccessibilityHidden outside the control). The same two-argument
/// form as GrMobHidden, so a label that is shown states nothing and keeps its
/// identity as the flag flips (N-106). On iOS 17 it states nothing: the
/// two-argument form is iOS 18's, and there the control hides only by its own
/// flag, as before (N-175).
struct GrMobControlLabelHidden: ViewModifier {
    @Environment(\.grMobAccessibilityHidden) private var hidden

    func body(content: Content) -> some View {
        if #available(iOS 18.0, macOS 15.0, *) {
            content.accessibilityHidden(true, isEnabled: hidden)
        } else {
            content
        }
    }
}

/// Whether a node has nothing of its own to tell an assistive technology: no
/// label, hint, role, selection, current state or accessibility value, and no
/// tap or long press (which GrMobGestureAccessibility turns into a button
/// trait and actions). For such a container GrMobHidden and grMobRole state
/// nothing; see "A container with nothing to say" on GrMobHidden for why.
///
/// Presence, not values: a selectable node states "false" when it is not
/// selected, so a toggle does not change the answer and the node keeps its
/// identity. The heading level counts only under the heading role, which is
/// already here.
func grMobStatesNoSemantics(_ s: GrMobStyle?, onTap: String, onLongPress: String) -> Bool {
    guard onTap.isEmpty, onLongPress.isEmpty else { return false }
    guard let s else { return true }
    return s.accessibilityLabel.isEmpty && s.accessibilityHint.isEmpty
        && s.accessibilityRole.isEmpty && s.accessibilitySelected.isEmpty
        && s.accessibilityCurrent.isEmpty && s.accessibilityValue.text.isEmpty
}

/// core.AccessibilityChart on this platform: the chart's numbers as an
/// AXChartDescriptor on the chart's own accessibility element, which is what
/// VoiceOver's "Chart details" and Audio Graphs read (N-010).
///
/// The web writes the same data as a visually hidden table; this platform
/// has an API for exactly this, so no hidden view is made. What VoiceOver
/// does with a zero-size or transparent view is unmeasured, which is why
/// core carries data rather than a screen-reader-only node — see
/// core.ChartData's "Why per host".
///
/// Applied by the flex containers outside grMobBox, as one concrete
/// `.modifier` layer: the element it describes is the one grMobAccessibility
/// made from the node's label (`.accessibilityElement(children:)`), and
/// accessibility modifiers further out apply to that element. A node with
/// no chartData takes the identity branch, so every other container is
/// unchanged.
struct GrMobChartAccessibility: ViewModifier {
    let node: GrMobNode

    func body(content: Content) -> some View {
        if let chart = GrMobChartDescriptor(node: node) {
            content.accessibilityChartDescriptor(chart)
        } else {
            content
        }
    }
}

/// The chartData prop, parsed: the wire shape is core.ChartData's JSON (title,
/// x and y axes, series of points). nil when the node carries none or it is
/// not an object, which is the "no chart" case and draws nothing differently.
struct GrMobChartDescriptor: AXChartDescriptorRepresentable {
    struct Point { let x: String; let xv: Double; let y: Double; let text: String }
    struct Series { let name: String; let continuous: Bool; let points: [Point] }

    let title: String
    let summary: String
    let xTitle: String
    let categories: [String]
    let xRange: ClosedRange<Double>
    let yTitle: String
    let yRange: ClosedRange<Double>
    let series: [Series]

    init?(node: GrMobNode) {
        guard let data = node.props["chartData"] as? [String: Any] else { return nil }
        let x = data["x"] as? [String: Any] ?? [:]
        let y = data["y"] as? [String: Any] ?? [:]
        func num(_ o: [String: Any], _ k: String) -> Double { (o[k] as? NSNumber)?.doubleValue ?? 0 }
        // A ClosedRange needs lower ≤ upper, and a descriptor with a zero
        // span gives Audio Graphs nothing to play against, so a degenerate
        // axis (one value, or no data) is widened by one either side.
        func range(_ o: [String: Any]) -> ClosedRange<Double> {
            let lo = num(o, "min"), hi = num(o, "max")
            return lo < hi ? lo...hi : (min(lo, hi) - 1)...(max(lo, hi) + 1)
        }
        title = data["title"] as? String ?? ""
        // The summary sentence is the node's label, already spoken as the
        // element's name; the descriptor carries it too so "Chart details"
        // opens on it.
        summary = node.style?.accessibilityLabel ?? ""
        xTitle = x["title"] as? String ?? ""
        categories = x["categories"] as? [String] ?? []
        xRange = range(x)
        yTitle = y["title"] as? String ?? ""
        yRange = range(y)
        series = (data["series"] as? [[String: Any]] ?? []).map { s in
            Series(name: s["name"] as? String ?? "",
                   continuous: s["continuous"] as? Bool ?? false,
                   points: (s["points"] as? [[String: Any]] ?? []).map { p in
                       Point(x: p["x"] as? String ?? "", xv: num(p, "xv"),
                             y: num(p, "y"), text: p["text"] as? String ?? "")
                   })
        }
    }

    func makeChartDescriptor() -> AXChartDescriptor {
        // The number Go formatted (Point.text) is each point's label, which
        // is what VoiceOver reads for it; the axes' own descriptions only
        // ever see a bare Double, so they say it plainly.
        let plain: (Double) -> String = { v in
            v.formatted(.number.precision(.fractionLength(0...2)))
        }
        let xAxis: any AXDataAxisDescriptor = categories.isEmpty
            ? AXNumericDataAxisDescriptor(title: xTitle, range: xRange, gridlinePositions: [],
                                          valueDescriptionProvider: plain)
            : AXCategoricalDataAxisDescriptor(title: xTitle, categoryOrder: categories)
        let yAxis = AXNumericDataAxisDescriptor(title: yTitle, range: yRange, gridlinePositions: [],
                                                valueDescriptionProvider: plain)
        let categorical = !categories.isEmpty
        let described = series.map { s in
            AXDataSeriesDescriptor(name: s.name, isContinuous: s.continuous, dataPoints: s.points.map { p in
                let label = p.text.isEmpty ? nil : p.text
                return categorical
                    ? AXDataPoint(x: p.x, y: p.y, additionalValues: [], label: label)
                    : AXDataPoint(x: p.xv, y: p.y, additionalValues: [], label: label)
            })
        }
        return AXChartDescriptor(title: title.isEmpty ? nil : title,
                                 summary: summary.isEmpty ? nil : summary,
                                 xAxis: xAxis, yAxis: yAxis, additionalAxes: [], series: described)
    }
}

struct GrMobGestureAccessibility: ViewModifier {
    let onTap: String
    let onLongPress: String
    let disabled: Bool
    /// The node declares core.RoleLink. A tap on it still activates, but it
    /// is announced as the link it is: `.isButton` is the stronger trait, so
    /// adding it beside grMobRole's `.isLink` made comps.Link read as a
    /// button (XCUITest typed both of lesson 4.29's links as Button).
    var isLink: Bool = false
    @Environment(\.grMobDispatch) private var dispatch

    /// The trait a tap earns: a button, unless the node already says link.
    /// An empty set rather than a branch, so both arms keep one type.
    private var tapTrait: AccessibilityTraits { isLink ? [] : .isButton }

    func body(content: Content) -> some View {
        if disabled || (onTap.isEmpty && onLongPress.isEmpty) {
            content
        } else if onLongPress.isEmpty {
            content
                .accessibilityAddTraits(tapTrait)
                .accessibilityAction { dispatch?(onTap) }
        } else if onTap.isEmpty {
            content
                .accessibilityAction(named: Text("Long press")) { dispatch?(onLongPress) }
        } else {
            content
                .accessibilityAddTraits(tapTrait)
                .accessibilityAction { dispatch?(onTap) }
                .accessibilityAction(named: Text("Long press")) { dispatch?(onLongPress) }
        }
    }
}

/// core.Spin and core.Glide, the two looping transforms: the box turns one
/// revolution every `spinMs`, and slides its own width toward the leading
/// edge every `glideMs`, forever. One TimelineView drives both, because a
/// second one would be a second container layer on a chain whose height
/// already crashes the compiler (see GrMobMotion), and because a still
/// schedule is paused by one flag either way.
///
/// # Why TimelineView and not repeatForever
///
/// The textbook spinner — a @State angle flipped to 360 in onAppear under
/// `.linear.repeatForever(autoreverses: false)` — attaches the repeating
/// animation to a transaction, and every other change committed in that
/// transaction's scope rides it too: a patch that moves or resizes the node
/// would start repeating as well. It also restarts from wherever SwiftUI's
/// presentation value happens to be when the view is re-identified. A
/// TimelineView owns no animation at all: each frame the angle is recomputed
/// from the timeline's date, modulo the period, so it cannot leak into other
/// changes and cannot drift or accumulate. The same elapsed-time rule is what
/// the Compose and CSS mappings follow.
///
/// # Always applied, paused when still
///
/// Not a conditional wrapper, for the reason `grMobRotate` gives, and for one
/// more that is specific to this modifier: the TimelineView is a container,
/// and wrapping a node in one only while it spins would change the node's
/// structural identity the moment Spin flips — resetting @State in every view
/// beneath it (a focused text field would lose its text). A paused schedule
/// never ticks, so a still node evaluates the closure once and draws at 0°
/// and at rest, the identity transforms.
///
/// # The glide
///
/// The offset is the same GeometryEffect core.Translate uses, with a fraction
/// of the view's own width and no points: the distance a glide promises is
/// exactly one width (core.Glide, "Why the distance is the node's own
/// width"). SwiftUI mirrors a GeometryEffect's translation under RTL, which
/// is the leading-relative rule for free, as it is for GrMobTranslate. The
/// fraction is the time since the reference date modulo the period, as the
/// angle is, so the two copies a glide is laid out with are at the same point
/// of their pass whenever each appeared. A negative period plays the pass
/// backwards, from one width away back to rest: CSS's `reverse`.
///
/// # Reduced motion: the glide stops, the spin does not
///
/// Under Reduce Motion the fraction is held at 0 and the schedule is paused
/// if nothing spins, so the box stands at rest; the setting is read from the
/// environment, so toggling it applies live. The spin keeps turning under the
/// same setting, which core.Spin's "Reduced motion: it keeps turning" argues
/// and core.Glide's "Reduced motion: it stops" distinguishes: an in-place
/// turn of a glyph is not the sliding content the setting is for, and a
/// tape's movement is.
///
/// # What it costs
///
/// Measured on 2026-09-19 with a scratch macOS harness: a VStack of N Texts,
/// hosted in an NSHostingView, with and without a paused GrMobSpin (now
/// GrMobLoop, the same TimelineView) on each
/// row, timing the first layout-and-draw and then 20 updates that change
/// every row's text. Release build (-O), three rounds each, steady rounds
/// shown:
///
///	rows   first render (ms)       one update (ms)
///	       plain    paused spin    plain    paused spin
///	200    28       29             24.0     24.6
///	1000   143      155–162        124      126–129
///
/// So about 10–20 µs a node on first render (8–13%) and 1–3% on an update.
/// That's macOS SwiftUI on an M-series Mac, not a phone; the ratio is the
/// useful part. A paused schedule never ticks, so a still tree pays nothing
/// between updates. The alternative, a conditional wrapper, costs
/// correctness instead.
struct GrMobLoop: ViewModifier {
    let spinMs: Int
    let glideMs: Int

    /// The system's Reduce Motion setting; the glide consults it, the spin
    /// does not (see above).
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    func body(content: Content) -> some View {
        let glides = glideMs != 0 && !reduceMotion
        TimelineView(.animation(minimumInterval: nil, paused: spinMs == 0 && !glides)) { timeline in
            content.rotationEffect(.degrees(angle(at: timeline.date)), anchor: .center)
                // Outside the rotation, as GrMobTranslate is: the box slides
                // along the screen's axes, not its own.
                .modifier(GrMobTranslate(x: GrMobShift(points: 0, fraction: glideFraction(at: timeline.date)),
                                         y: .zero))
        }
    }

    /// Degrees at `date`: the fraction of the current period elapsed since
    /// the reference date, times 360, negated for an anticlockwise spin.
    /// Measured from a fixed epoch rather than from appearance, so two
    /// spinners on one screen turn in step.
    private func angle(at date: Date) -> Double {
        guard spinMs != 0 else { return 0 }
        return elapsedFraction(of: spinMs, at: date) * 360 * (spinMs < 0 ? -1 : 1)
    }

    /// The glide's offset at `date` as a fraction of the box's own width:
    /// 0 at rest, approaching -1 (one width toward the leading edge) as the
    /// pass ends; reversed for a negative period; 0 under Reduce Motion.
    private func glideFraction(at date: Date) -> CGFloat {
        guard glideMs != 0, !reduceMotion else { return 0 }
        let f = elapsedFraction(of: glideMs, at: date)
        return CGFloat(-(glideMs < 0 ? 1 - f : f))
    }

    /// How far into the current period of `periodMs` the reference-date clock
    /// is, 0 ≤ f < 1.
    private func elapsedFraction(of periodMs: Int, at date: Date) -> Double {
        let period = Double(abs(periodMs)) / 1000
        return date.timeIntervalSinceReferenceDate
            .truncatingRemainder(dividingBy: period) / period
    }
}

/// The box chain as a named modifier rather than as a chain of generic
/// `some View` extensions applied at each call site.
///
/// # Why this is a struct and not simply the chain
///
/// Every `.grMobXxx` below returns an opaque `some View`, and most of them
/// are `@ViewBuilder`s, so each one roughly doubles the size of the type it
/// produces. Written as a chain returning `some View`, that tower is
/// re-derived for every `Self` it is ever applied to — one instantiation per
/// view type in the renderer.
///
/// A Debug build never notices, because opaque types declared in another
/// file are left abstract when the module is compiled file-by-file. A
/// **Release** build enables whole-module optimisation, which substitutes
/// every opaque type with its underlying type — and the substitution of that
/// tower aborts the Swift compiler outright:
///
///     Abort: function substOpaqueTypesWithUnderlyingTypes
///            at SubstitutionMap.cpp:651
///     Possible non-terminating type substitution detected
///     While silgen emitFunction SIL function "$s8GrMobApp0aB7MapViewV4bodyQrvg"
///
/// (GrMobMapView is merely the first file SILGen reaches; every view in
/// Renderer.swift carries the same tower.)
///
/// A `ViewModifier` struct is not generic over the view it wraps, so the
/// tower is built exactly once — inside this one `body(content:)`, over the
/// single fixed type `_ViewModifier_Content<GrMobBoxModifier>` — and every
/// call site gets the shallow, concrete `ModifiedContent<Self,
/// GrMobBoxModifier>` instead. Nothing about the rendering changes: the
/// modifier order below is the chain verbatim.
struct GrMobBoxModifier: ViewModifier {
    let style: GrMobStyle?
    let grow: GrMobGrow
    let onTap: String
    let onLongPress: String
    let axis: Axis?
    /// The node type is one a browser cuts to its corners whatever its
    /// Overflow says: see grMobClipsToShape.
    let clipsContent: Bool
    /// The node is a Row, Column, Card, Box or ZStack, whose children are
    /// all nodes: when it also has nothing to say (grMobStatesNoSemantics) it
    /// states no accessibility modifier at all. See "A container with
    /// nothing to say" on GrMobHidden.
    var quietable: Bool = false
    /// Where the content sits in a frame larger than it, in place of
    /// grMobFrameAlignment's answer. nil for every box but a control whose
    /// platform counterparts centre their text on the cross axis: a Select
    /// stretched to its row (EditableGrid's choice cell, N-153), or given a
    /// Height, draws its label centred, as a <select> and Compose's
    /// GrMobSelect do. A box's own default is top-leading (see
    /// grMobFrameAlignment), which put that label at the top of the cell.
    var contentAlignment: Alignment? = nil

    /// Which side leading is, because core's corners are physical (left and
    /// right, as CSS's are) and SwiftUI's are leading and trailing. See
    /// grMobShape.
    @Environment(\.layoutDirection) private var layoutDirection

    /// The system's Reduce Motion setting. Read here, once per box, rather
    /// than folded into GrMobStyle.swiftUIAnimation, because the style is
    /// parsed from the wire and has no environment; reading it in the view
    /// also means toggling the setting re-evaluates the chain without a patch.
    /// Transition consults it here, and GrMobLoop reads it again for the
    /// glide; the spin keeps turning (see core.Spin, "Reduced motion: it
    /// keeps turning", and core.Glide, "Reduced motion: it stops").
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    func body(content: Content) -> some View {
        // Bound once so the chain below reads exactly as it did when it was
        // a chain of extensions on `self`.
        let s = style
        // Two shapes, because rounding and clipping are separate facts
        // (N-155). `shape` is the box's outline: the fill and the border are
        // drawn in it, so a rounded box always shows round corners. `clip` is
        // what the content is cut to, nil unless grMobClipsToShape says the
        // box clips: a square shape for a square box asking for
        // Overflow("hidden"), its outline for a rounded one.
        let shape = grMobShape(s, direction: layoutDirection)
        let clip = grMobClipsToShape(s, clipsContent: clipsContent)
            ? grMobShape(s, clips: s?.overflow == "hidden", direction: layoutDirection) : nil
        let alignment = contentAlignment ?? grMobFrameAlignment(s, axis: axis)
        // A container with nothing to say states no accessibility modifier,
        // which would fold it into its one visible element (N-174).
        let quiet = quietable && grMobStatesNoSemantics(s, onTap: onTap, onLongPress: onLongPress)
        return content
            // Padding plus the border's width: see GrMobStyle.contentInsets.
            .padding(s?.contentInsets ?? EdgeInsets())
            // The explicit Width and Height sit directly outside the padding
            // and INSIDE the background, clip, border, shadow and gestures —
            // CSS's border-box, and the order Compose's boxModifier already
            // has (dimension, then clip/background/border, then padding).
            //
            // They used to come after the shadow, and that was invisible for
            // any box whose content filled its frame. It was not for a box
            // that hugs smaller content: GrMobFlexLayout reports the size of
            // its children (zero for none), so the fill and the stroke were
            // drawn around that and the fixed frame around them held nothing
            // visible. comps.Spinner was the case that showed it — a 24pt
            // ring drawn as a hollow speck, and its childless 6pt dot drawn
            // not at all.
            //
            // The same move puts the touch target and the shadow on the
            // declared box rather than on its content, which is again what
            // the DOM and Compose do.
            //
            // The cap is passed in as well as applied outside (below): a Width
            // in points or a percentage is a rigid frame, which reports its
            // own size whatever it is proposed, so only folding the cap into
            // the frame itself gives CSS's min(width, max-width).
            // A percentage Width its Column resolves (grow.percentWidthResolved)
            // is drawn as "100%", a fill of the fraction the Column proposes
            // across, for the reason the Height below is (N-170).
            .grMobDimension(grow.percentWidthResolved ? "100%" : (s?.width ?? ""),
                            axis: .horizontal, alignment: alignment,
                            cap: GrMobMaxWidth.fixedLimit(s?.maxWidth ?? ""),
                            relativeCap: (s?.maxWidth ?? "").hasSuffix("%"),
                            squeezable: grow.squeezesWidth)
            // A percentage Height its Column resolves (grow.percentHeightResolved)
            // is drawn as "100%", a fill: the Column's layout has already
            // floored the slot at the fraction of its own extent, and the fill
            // takes that slot. Its own containerRelativeFrame would take the
            // fraction of the nearest container instead (N-170).
            .grMobDimension(grow.percentHeightResolved ? "100%" : (s?.height ?? ""),
                            axis: .vertical, alignment: alignment)
            // core.MinWidth and core.MinHeight, right outside the declared
            // size and inside the background, so the fill, the border and the
            // touch target cover the whole floored box, as CSS's border box
            // does.
            .grMobMinimum(width: s?.minWidth ?? "", height: s?.minHeight ?? "", alignment: alignment)
            // The fill a FlexGrow or stretched child is given, inside the
            // background, border and gestures for the reason the explicit size
            // above is: they describe the box, and the box is the slot. It
            // used to sit outside the margin, last of the sizing layers, and
            // for a child whose content fills its slot that was invisible. A
            // child that centres narrower content was not: each of
            // comps.Calendar's day cells (FlexGrow(1), a centred numeral)
            // painted its fill around the numeral alone, so a range band drew
            // as seven separate strips and a selected day as a thin pill (the
            // simulator, lesson 4.25), and a tap beside the numeral missed.
            // The margin is outside it now, which is also CSS's order: a
            // grower's margin is space around the box that fills, not part of
            // it. The cap stays outermost (GrMobMaxWidthModifier below).
            .grMobGrow(grow, alignment: alignment)
            // The border behind the content and over the fill, CSS's paint
            // order, and with it the clip at the border's inner edge for a
            // box that clips (N-164). Inside the fill, so the fill is drawn
            // under the border. See GrMobBorderUnder.
            .modifier(GrMobBorderUnder(shape: shape, color: s?.borderColor,
                                       width: s?.borderWidth ?? 0, clip: clip))
            // The fill in the outline rather than cut to it by the clip,
            // which a rounded box no longer always has. See GrMobFill.
            .modifier(GrMobFill(color: s?.background, shape: shape))
            .modifier(GrMobGestures(onTap: onTap, onLongPress: onLongPress,
                                    disabled: s?.disabled ?? false,
                                    keyShortcuts: s?.accessibilityKeyShortcuts ?? ""))
            .grMobClip(clip)
            .grMobShadow(s?.shadow ?? 0)
            // Rotation wraps the whole painted box — padding, the explicit
            // frame, background, gestures, corner clip, border and shadow —
            // and is applied before the margin, which is the CSS rule: a
            // transform turns the border box about its own centre and leaves
            // the space reserved around it axis-aligned. Rotating after the
            // margin would swing an asymmetrically-spaced node about a point
            // that is not its centre.
            //
            // SwiftUI hit-tests through a rotationEffect, so the gesture
            // modifier further in keeps a touch target that turns with the
            // pixels rather than staying square.
            .grMobRotate(s?.rotate ?? 0)
            // core.MirrorsRTL, directly outside the fixed angle and inside
            // the spin, and here the order is not free: a reflection does not
            // commute with a turn. Turned first and the turned node reflected,
            // so a chevron rotated to point down still points down under RTL;
            // reflected before the spin, so a spinner keeps the direction it
            // was asked for. The same order core.MirrorsRTL fixes for every
            // target.
            //
            // SwiftUI's own modifier, and the reason this target needs no
            // direction check: it reflects only when the environment's
            // layoutDirection is .rightToLeft and is the identity otherwise.
            // Always applied, for grMobRotate's reason: a false is the
            // identity, and a conditional would wrap every node that does not
            // mirror in a _ConditionalContent layer. Like rotationEffect it is
            // a geometry effect, so hit-testing follows the reflected pixels.
            .flipsForRightToLeftLayoutDirection(s?.mirrorRTL ?? false)
            // core.Spin, just outside the fixed angle and inside the margin,
            // for the same reasons. Rotations about one centre commute, so
            // the order against grMobRotate does not change the pixels.
            // core.Spin, core.Glide and then core.Translate, as one modifier
            // (see GrMobMotion for why one and not three).
            // core.Scale and core.RotateY ride the same modifier, innermost
            // in it (see GrMobTurn): outside the reflection and the fixed
            // angle above, inside the spin, as core's turn.go orders them.
            .modifier(GrMobMotion(spinMs: s?.spin ?? 0,
                                  glideMs: s?.glide ?? 0,
                                  translateX: s?.translateX ?? .zero,
                                  translateY: s?.translateY ?? .zero,
                                  scale: s?.scaleFactor ?? 1,
                                  rotateY: s?.rotateY ?? 0,
                                  backfaceHidden: s?.backfaceHidden ?? false))
            .padding((s?.margin ?? .zero).insets)
            // core.MaxWidth, outermost of the sizing layers and after
            // grMobGrow on purpose. A stretched or FlexGrow child carries a
            // flexible frame from grMobGrow that accepts whatever it is
            // proposed; capping the proposal OUTSIDE that frame is what makes
            // a stretched child fill min(extent, cap) — CSS's stretch clamped
            // by max-width — rather than fill the extent and draw its capped
            // content somewhere inside it. The margin is inside this layer,
            // so it is added back to the cap: CSS's max-width limits the
            // border box, and the space reserved around it is extra.
            .modifier(GrMobMaxWidthModifier(value: s?.maxWidth ?? "",
                                            margin: grMobHorizontalMargin(s)))
            // "hidden" keeps the node's space but not its pixels ("none" is
            // handled earlier by not rendering the node at all — see RenderNode).
            //
            // core.Opacity rides the same modifier, not one of its own: the
            // two are one question ("how opaque is this box drawn") with
            // hidden taking precedence, and a second .opacity would be one
            // more layer on a chain whose height already crashes the compiler
            // (see grMobTransition). It sits outside the painted box, the
            // rotation and the margin, so the whole box fades as one picture
            // (CSS's group opacity; a margin paints nothing, so being inside
            // the fade changes no pixel). grMobTransition is further out
            // still, which is what eases a changed alpha under a Transition.
            .opacity(s?.display == "hidden" ? 0 : (s?.alpha ?? 1))
            // The platform disabled state. SwiftUI's `.disabled` propagates
            // down the subtree, which is deliberate and is what the Android
            // renderer's LocalGrMobDisabled and the web target's
            // pointer-events:none reproduce: one Go flag on a container means
            // the same thing on all three. It also carries the accessibility
            // half — VoiceOver announces the control as dimmed — which no
            // amount of styling can fake. Applied unconditionally because
            // `.disabled(false)` is the identity case, and a @ViewBuilder
            // branch here would add another _ConditionalContent layer to this
            // chain (see grMobTransition for what that costs).
            .disabled(s?.disabled ?? false)
            // Label, hint and hidden, then the gestures' button trait and
            // actions on the element that makes; see GrMobGestureAccessibility.
            // One modifier for both, not two steps: a further layer on this
            // chain aborted SILGen in this body (the substOpaqueTypes crash
            // described on GrMobBoxModifier), and a concrete ModifiedContent
            // in place of grMobAccessibility's opaque @ViewBuilder result
            // makes the tower no taller than it was.
            .modifier(GrMobAccessibilityModifier(style: s, onTap: onTap, onLongPress: onLongPress,
                                                 quiet: quiet))
            // The role, as one concrete modifier for the same reason; a quiet
            // container states none (see GrMobRoleModifier).
            .modifier(GrMobRoleModifier(style: s, quiet: quiet))
            .grMobValueText(s)
            .grMobTransition(s, reduceMotion: reduceMotion)
    }
}

extension View {
    /// Applies this node's box styling in CSS box-model order. CSS lists the
    /// layers outermost-first (margin → size → shadow → clip → background →
    /// border → padding) while SwiftUI modifier chains read innermost-first,
    /// so the chain below is that list reversed — and the order is
    /// load-bearing: padding after background would paint outside the box,
    /// a clip inside the padding would cut the content at the padding's edge
    /// rather than the box's, etc. The clip is there only when the box clips
    /// (grMobClipsToShape); the fill and the border are drawn in the box's
    /// shape themselves, so a rounded box that does not clip still paints
    /// round corners.
    ///
    /// `clipsContent` is for the node types a browser cuts to their corners
    /// whatever their Overflow says; see grMobClipsToShape for which.
    ///
    /// `onTap`/`onLongPress` are the node's gesture callback IDs (empty when
    /// absent); see GrMobGestures for where they sit in the layer order.
    ///
    /// `axis` is set by the flex containers (Row: horizontal, Column and
    /// List: vertical) and nil for everything else; it only decides how the
    /// node's alignment styles map onto its fill frames (grMobFrameAlignment).
    ///
    /// Returns a concrete `ModifiedContent` rather than `some View`: see
    /// GrMobBoxModifier for the Release-build compiler crash that an opaque
    /// return type here reintroduces.
    func grMobBox(
        _ s: GrMobStyle?, grow: GrMobGrow = .none,
        onTap: String = "", onLongPress: String = "", axis: Axis? = nil,
        clipsContent: Bool = false, quietable: Bool = false,
        contentAlignment: Alignment? = nil
    ) -> ModifiedContent<Self, GrMobBoxModifier> {
        modifier(GrMobBoxModifier(style: s, grow: grow, onTap: onTap,
                                  onLongPress: onLongPress, axis: axis,
                                  clipsContent: clipsContent, quietable: quietable,
                                  contentAlignment: contentAlignment))
    }

    /// The property-change half of Transition support: when the style
    /// declares one, any style change on this node (an update-style patch —
    /// background, text color, padding, opacity, explicit size) animates
    /// with the declared curve instead of snapping. Outermost in the chain
    /// so every animatable modifier below it is covered; scoped by
    /// `value: s` so unrelated tree changes never trigger it. A `replace`
    /// patch swaps the node instance, so replaced nodes snap — matching the
    /// Go reconciler's intent (replace = a different thing, not a changed
    /// one).
    ///
    /// Deliberately NOT a @ViewBuilder conditional: `.animation(nil, ...)`
    /// is already the no-animation case, and one more _ConditionalContent
    /// layer on top of grMobBox's opaque-type tower crashes the Swift
    /// compiler ("non-terminating conformance substitution" in
    /// substOpaqueTypesWithUnderlyingTypes).
    ///
    /// Under Reduce Motion the Animation is nil, so every change snaps, which
    /// is core.Transition's "Reduced motion" rule on this target. Still the
    /// same single `.animation` modifier either way, for the reason above.
    fileprivate func grMobTransition(_ s: GrMobStyle?, reduceMotion: Bool) -> some View {
        animation(reduceMotion ? nil : s?.swiftUIAnimation, value: s)
    }

    /// Accessibility semantics from the Go style. Hidden wins and prunes the
    /// whole subtree. A label on a container collapses its children into one
    /// accessibility element (the feed-row pattern: one swipe stop per row,
    /// announced by the label) — leaves are single elements already, so the
    /// combine is a no-op for them.
    /// Hidden is an argument here, not a branch (N-106). It used to be the
    /// first arm of the if/else below, and a @ViewBuilder branch is part of a
    /// view's structural identity: a node whose AccessibilityHidden flipped
    /// moved between arms, and SwiftUI built its whole subtree again as a new
    /// view instead of updating it. comps.Drawer flips it on both its layers
    /// every time it opens or shuts, so on iOS the panel did not slide. It was
    /// rebuilt already in place: a screen recording of the iOS 26.5 simulator
    /// went from shut to open within one 60fps frame, and the 250ms
    /// Transition never ran. The screen behind it, which is hidden while the
    /// drawer is open, was rebuilt the same way on every open and close, so
    /// any state SwiftUI held in it (a field's focus, a scroll position) went
    /// with it.
    ///
    /// Applied around the labelled branch rather than instead of it: a
    /// hidden node with a label still takes its accessibilityElement and
    /// label, and accessibilityHidden(true) outside them prunes the element
    /// and its subtree all the same. The environment is only ever raised
    /// here, never lowered, so a visible node under a hidden ancestor stays
    /// hidden.
    ///
    /// A node that is not hidden must say nothing about hiding, and that is
    /// what GrMobHidden is for: `accessibilityHidden(false)` is NOT the
    /// identity (N-171). See GrMobHidden.
    ///
    /// `quiet` is a container with nothing to say, which states no hiding of
    /// its own on iOS 18 and later: the environment raised here carries it to
    /// the elements below, which hide themselves. See GrMobHidden.
    fileprivate func grMobAccessibility(_ s: GrMobStyle?, quiet: Bool = false) -> some View {
        let hidden = s?.accessibilityHidden == true
        return grMobA11yNamed(s)
            // The environment as well as the modifier: see
            // GrMobAccessibilityHiddenKey. accessibilityHidden hides the
            // subtree from VoiceOver, and this is what stops a keyboard chord
            // inside it from still firing. Since N-174 it is also how a quiet
            // container's hiding reaches the elements below it.
            .modifier(GrMobHidden(hidden: hidden, quiet: quiet))
            .transformEnvironment(\.grMobAccessibilityHidden) { inherited in
                if hidden { inherited = true }
            }
    }

    /// The label and hint half of grMobAccessibility. Its arms depend on
    /// whether there is a label or a hint, which do not flip when a node is
    /// hidden or shown.
    @ViewBuilder fileprivate func grMobA11yNamed(_ s: GrMobStyle?) -> some View {
        if let s, !s.accessibilityLabel.isEmpty {
            // `.combine` merges the children's traits, values and actions into
            // the one element, which is what a row holding a Switch needs.
            // But a combine over children that are all hidden has nothing to
            // merge, and SwiftUI then makes no element at all: the label, the
            // role and the tap's accessibility action go with it. That was
            // comps.Link (a RoleLink Box around its own hidden Text): absent
            // from VoiceOver and from XCUITest, app.links.count == 0, on the
            // simulator in lesson 4.29. `.ignore` always makes the element, and
            // with nothing to merge it loses nothing.
            //
            // It is the number of children that decides, not the role, the
            // fill or the alignment. Measured on the iOS 26.5 simulator with
            // `.combine` forced back on, over labelled containers whose
            // children were all hidden: every one with a single child made no
            // element (a Box or Column, with or without RoleGroup, a
            // background, a border, a radius, padding, MaxWidth, an end-aligned
            // or bold Text), and every one with two or more made one (a plain
            // Column of two Texts, and comps.MessageBubble with a sender, a
            // time or both). With one child, SwiftUI folds the container into
            // that child, and a hidden child takes the element with it. That
            // is why MessageBubble kept its element before this fix and
            // Link, one Text, did not. Chosen by argument, not
            // by a branch, so no _ConditionalContent layer is added to
            // grMobBox's opaque-type tower (see grMobTransition).
            //
            // `.contain` for a container of two or more operable members
            // (N-078): see GrMobNode.holdsControls, and grMobChildBehavior for
            // the precedence.
            accessibilityElement(children: grMobChildBehavior(s))
                .accessibilityLabel(grMobCurrentLabel(s.accessibilityLabel, kind: s.accessibilityCurrent))
                .grMobA11yHint(s.accessibilityHint)
        } else if let s, !s.accessibilityHint.isEmpty {
            grMobA11yHint(s.accessibilityHint)
        } else {
            self
        }
    }

    /// Which of SwiftUI's three child behaviours a labelled container takes.
    /// Nothing to merge wins over members to keep: a container whose children
    /// are all hidden has no members either, and `.ignore` is the one that
    /// still makes its element.
    fileprivate func grMobChildBehavior(_ s: GrMobStyle) -> AccessibilityChildBehavior {
        switch grMobChildMode(s) {
        case .ignore: .ignore
        case .contain: .contain
        case .combine: .combine
        }
    }

    @ViewBuilder fileprivate func grMobA11yHint(_ hint: String) -> some View {
        if hint.isEmpty { self } else { accessibilityHint(hint) }
    }

    /// The role half of the semantics, as traits.
    ///
    /// A separate step in the chain rather than another branch inside
    /// grMobAccessibility, and applied to every node that is not a quiet
    /// container (GrMobRoleModifier decides, as a concrete modifier, so no
    /// _ConditionalContent layer reaches grMobBox's opaque-type tower; see
    /// grMobTransition, which is written the way it is for exactly that
    /// reason). An empty AccessibilityTraits changes nothing about the element
    /// it lands on, so on a leaf or a labelled container it costs nothing. It
    /// is not nothing on a container that is not an element: there it folds
    /// the container into its one visible element, hidden siblings' frames
    /// and all (N-174, see GrMobHidden), which is why a quiet one skips it.
    ///
    /// Hidden still wins: a pruned subtree has no element for a trait to
    /// describe, which is the same exclusive choice grMobAccessibility and
    /// Compose's clearAndSetSemantics make.
    ///
    /// The heading *level* rides along here rather than in a step of its own,
    /// and unconditionally, for the reason stated above and in
    /// grMobTransition: `.unspecified` is AccessibilityHeadingLevel's own
    /// default, so applying it to the several hundred non-heading nodes of a
    /// tree changes nothing, where a @ViewBuilder branch would add another
    /// _ConditionalContent layer to grMobBox's opaque-type tower. Both arms of
    /// the guard below take the same two modifiers so the return types match.
    ///
    /// The selected state rides along for the same reason and by the same
    /// mechanism: it *is* a trait on this platform, so it unions into the
    /// role's set rather than needing a modifier of its own.
    fileprivate func grMobRole(_ s: GrMobStyle?) -> some View {
        guard let s, !s.accessibilityHidden else {
            return accessibilityAddTraits([]).accessibilityHeading(.unspecified)
        }
        let traits = grMobTraitsFor(s.accessibilityRole)
            .union(grMobSelectedTrait(s.accessibilitySelected))
            .union(grMobCurrentTrait(s.accessibilityCurrent, selected: s.accessibilitySelected))
        return accessibilityAddTraits(traits)
            .accessibilityHeading(grMobHeadingLevel(s))
    }

    /// The spoken form of a valued control's position, as the accessibility
    /// value.
    ///
    /// # The one member of core.ValueRange this platform can say
    ///
    /// Go carries four: three numbers and the words. SwiftUI has no numeric
    /// accessibility value — `accessibilityValue` takes a Text and nothing
    /// else, and there is no trait, no ProgressBarRangeInfo, no equivalent of
    /// the range Compose gets — so `now`, `min` and `max` cross the bridge,
    /// are parsed into the struct so a reader of GrMobStyle can see they
    /// arrived, and reach no view modifier. mobile/verify/value_test.go pins
    /// that they do not.
    ///
    /// Turning them into a string here is the move this file has already
    /// turned down twice, for AccessibilityExpanded and for the `, selected`
    /// suffix comps.Chip used to append: a renderer that emits "45
    /// percent" is inventing English for every app in every locale, and the
    /// value slot belongs to the app besides.
    ///
    /// `text` is different in exactly that respect and that is why it is here.
    /// The words are the app's own — the same channel accessibilityLabel and
    /// accessibilityHint already ride — so passing them through invents
    /// nothing. It is also, incidentally, the value slot the
    /// AccessibilityExpanded note below says the framework has no room for: an
    /// app that wants VoiceOver to hear "expanded" can now say so in its own
    /// words, in its own language, which is a different thing from this
    /// renderer deciding to.
    ///
    /// # Unguarded by the role, as the selection is
    ///
    /// VoiceOver announces an accessibility value on any element, so scoping
    /// this to `progressbar` the way the two web exporters must would drop a
    /// value this platform would otherwise have spoken. ARIA is the strict one
    /// here; the framework is not stricter than the platform it is addressing.
    ///
    /// Hidden wins, as it does over the role and the traits: a pruned subtree
    /// has no element for a value to belong to.
    ///
    /// # Only when there is a value to state
    ///
    /// This was applied unconditionally, on the belief that an empty string
    /// is the identity case and `accessibilityValue("")` leaves the
    /// announcement alone. For a text field it does not: it replaces the
    /// field's own value, which is its text, with nothing. XCUITest on the
    /// iOS 26.5 simulator read lesson 2.3's name field holding "HELLO WORLD"
    /// as a TextField with a placeholder and no value, so VoiceOver had no
    /// contents to read for any core.Input. Behind a ViewModifier rather than
    /// an if/else here, which keeps grMobBox's opaque-type tower one type
    /// deep, the reason grMobRole is written the way it is.
    fileprivate func grMobValueText(_ s: GrMobStyle?) -> some View {
        let text = (s?.accessibilityHidden ?? true) ? "" : s?.accessibilityValue.text ?? ""
        return modifier(GrMobValueTextModifier(text: text))
    }

    /// Conditional label for the Image "alt" fallback (internal because the
    /// Image case in Renderer.swift decides whether the fallback applies).
    @ViewBuilder func grMobAltLabel(_ label: String) -> some View {
        if label.isEmpty { self } else { accessibilityLabel(label) }
    }

    @ViewBuilder fileprivate func grMobClip(_ shape: UnevenRoundedRectangle?) -> some View {
        // Clipping is strictly conditional: a radius-0 clipShape would still
        // cut off child overflow (e.g. shadows), which un-clipped boxes allow.
        // Given only the clip grMobClipsToShape asks for, never the outline.
        if let shape { clipShape(shape) } else { self }
    }

    /// The Button's border, an overlay over its label. Internal rather than
    /// fileprivate: GrMobButtonStyle in Renderer.swift draws it. grMobBox no
    /// longer does: its border is drawn behind the box's content, as CSS
    /// paints it, by GrMobBorderUnder (N-164). A Button's only content is its
    /// label, set inside the button's padding, so nothing crosses the line
    /// and which side of the label it is drawn on changes no pixel.
    ///
    /// A Button draws its own container, so it is handed
    /// a style stripped of the box-drawing fields (marginAndSizeOnly) and never
    /// reaches grMobBox — which is how core.BorderWidth/BorderColor came to be
    /// dropped on Buttons alone, and why the rule comps.Button's
    /// EmphasisOutlined documents drew on the web and not on device.
    @ViewBuilder func grMobBorder(_ shape: UnevenRoundedRectangle?, color: Color?, width: CGFloat) -> some View {
        if let color, width > 0 {
            // strokeBorder insets the stroke fully inside the shape — the
            // placement Compose's border has — where a plain stroke would
            // straddle the edge and get half clipped away.
            overlay((shape ?? UnevenRoundedRectangle()).strokeBorder(color, lineWidth: width))
        } else {
            self
        }
    }

    /// core.Rotate as a `.rotationEffect`, always applied.
    ///
    /// Not a `@ViewBuilder` branch, for the reason spelled out on `.disabled`
    /// in grMobBox: zero is the identity case, and a conditional would wrap
    /// every unrotated node in a `_ConditionalContent` layer to express it.
    /// `.rotationEffect` is a geometry transform rather than a compositing
    /// group, so the identity costs nothing to apply.
    ///
    /// `.center` is the default anchor and the only origin core.Rotate offers;
    /// it is named here so the agreement with CSS's `transform-origin: 50% 50%`
    /// and Compose's layout-bounds centre is visible rather than inherited.
    fileprivate func grMobRotate(_ degrees: CGFloat) -> some View {
        rotationEffect(.degrees(degrees), anchor: .center)
    }

    @ViewBuilder fileprivate func grMobShadow(_ radius: CGFloat) -> some View {
        if radius > 0 {
            // compositingGroup flattens the subtree first so the shadow wraps
            // the box as a whole; without it SwiftUI shadows every opaque
            // pixel individually (each text glyph gets its own halo).
            compositingGroup().shadow(radius: radius / 2, y: radius / 3)
        } else {
            self
        }
    }

    /// Maps a Go dimension string onto a frame. Supported forms: "120px" or a
    /// bare number (points), "100%" (fill the parent), other percentages
    /// (fraction of the nearest container — an approximation of
    /// fraction-of-parent, which SwiftUI cannot express without a
    /// GeometryReader), and ""/"auto" (intrinsic size, no frame).
    ///
    /// `cap` is core.MaxWidth in points (GrMobMaxWidth.fixedLimit), horizontal
    /// only, and it clamps the two rigid arms. "100%" is left alone: it is a
    /// flexible frame, it takes what it is proposed, and GrMobMaxWidthLayout
    /// has already narrowed that proposal.
    ///
    /// `relativeCap` says the node's MaxWidth is a percentage, which `cap`
    /// cannot carry: it has no length until a parent offers one. A points
    /// Width under such a cap is then a flexible frame, not a rigid one —
    /// `frame(minWidth: 0, idealWidth: w, maxWidth: w)` — so the proposal
    /// GrMobMaxWidthLayout has already narrowed to the cap is what it takes:
    ///
    /// ```
    ///   proposed    rigid frame(width: 320)    flexible (0, ideal 320, max 320)
    ///   ────────    ───────────────────────    ────────────────────────────────
    ///   nil         320                        320 (the ideal)
    ///   400         320                        320
    ///   306         320, drawn 14pt past the   306 — CSS's min(width, max-width)
    ///               slot the Layout reported
    /// ```
    ///
    /// comps.StaticMap is the case that showed it (Width 320px with
    /// MaxWidth 100%): in lesson 4.11's 306pt column on a 402pt iPhone the
    /// map's frame drew 320 wide from the column's leading edge, where the
    /// web and Compose both take the column. Minimum-content floors do not
    /// move, because GrMobMinContent reads the declared Width off the tree
    /// rather than probing this frame.
    ///
    /// `squeezable` takes the same flexible arm for a second reason: the node
    /// is a Row's flex item that the solver may narrow below its Width
    /// (GrMobGrow.squeezesWidth, an Image whose natural size gives it a lower
    /// floor; N-021). The flex layout proposes the resolved slot, and the
    /// flexible frame takes it. Its base is unchanged, because the layout
    /// measures a base with no main-axis proposal, which this frame answers
    /// with its ideal, the declared width. A points `cap` still clamps the
    /// ideal and the maximum, as it clamps the rigid arm: min(width,
    /// max-width).
    @ViewBuilder fileprivate func grMobDimension(
        _ value: String, axis: Axis, alignment: Alignment = .topLeading, cap: CGFloat? = nil,
        relativeCap: Bool = false, squeezable: Bool = false
    ) -> some View {
        if value.isEmpty || value == "auto" {
            self
        } else if value == "100%" {
            switch axis {
            case .horizontal: frame(maxWidth: .infinity, alignment: alignment)
            case .vertical: frame(maxHeight: .infinity, alignment: alignment)
            }
        } else if value.hasSuffix("%"), let pct = Double(value.dropLast()) {
            containerRelativeFrame(axis == .horizontal ? .horizontal : .vertical,
                                   alignment: alignment) { length, _ in
                GrMobMaxWidth.clamp(length * min(max(pct / 100, 0), 1),
                                    to: axis == .horizontal ? cap : nil)
            }
        } else if let number = Double(value.hasSuffix("px") ? String(value.dropLast(2)) : value) {
            // `alignment` on the fixed and percentage frames as well as the
            // fill one. Left off, SwiftUI centres content smaller than the
            // frame on both axes, where a CSS box and a Compose Column put it
            // at the top-start: a hugging Column (GrMobFlexLayout reports its
            // children's size) of fixed Height drew its first child in the
            // middle. comps.Spinner showed it — the dot that orbits the rim
            // sat at the ring's centre, where turning it moves nothing.
            switch axis {
            case .horizontal where relativeCap || squeezable:
                // cap is nil under relativeCap (a percentage MaxWidth has no
                // points value), so the clamp only binds a squeezable node.
                frame(minWidth: 0, idealWidth: GrMobMaxWidth.clamp(CGFloat(number), to: cap),
                      maxWidth: GrMobMaxWidth.clamp(CGFloat(number), to: cap),
                      alignment: alignment)
            case .horizontal: frame(width: GrMobMaxWidth.clamp(CGFloat(number), to: cap),
                                    alignment: alignment)
            case .vertical: frame(height: CGFloat(number), alignment: alignment)
            }
        } else {
            self
        }
    }


    /// core.MinWidth and core.MinHeight as a flexible frame's minimums: CSS's
    /// `min-width` and `min-height` in points.
    ///
    /// A flexible frame with only minimums proposes at least the minimum to
    /// its content and reports max(content, minimum), which is CSS's rule for
    /// a box with a min-width and an auto width: a hugging box grows to the
    /// floor, a wider one keeps its width, and a rigid Width below the floor
    /// sits inside a frame of the floor (at `alignment`, as grMobDimension
    /// places content). It reports the floor even when proposed less, so a
    /// floored child in a narrow flex line overflows rather than shrinks, as
    /// a flex item stopped by min-width does.
    ///
    /// A percentage floor needs the containing block's length, which a frame
    /// modifier never sees, so a floor with a percentage in either axis goes
    /// through GrMobMinimumLayout instead, which resolves it against the
    /// proposal the way GrMobMaxWidthLayout resolves a percentage cap. A
    /// proposal with no length on that axis (an ideal-size query, a scroll's
    /// content) sets no floor there, as Compose ignores a percentage of an
    /// unbounded width.
    ///
    ///	floors            applied as
    ///	none              nothing (grMobGrow's reason: no floor, no frame)
    ///	points only       frame(minWidth:minHeight:alignment:)
    ///	any percentage    GrMobMinimumModifier → GrMobMinimumLayout
    ///
    /// Internal rather than fileprivate for GrMobButton, which applies the
    /// floors to its label as well, so the fill covers them.
    @ViewBuilder func grMobMinimum(width: String, height: String, alignment: Alignment) -> some View {
        let w = grMobFloorPoints(width)
        let h = grMobFloorPoints(height)
        if width.hasSuffix("%") || height.hasSuffix("%") {
            modifier(GrMobMinimumModifier(width: width, height: height, alignment: alignment))
        } else if w == nil && h == nil {
            self
        } else {
            frame(minWidth: w, minHeight: h, alignment: alignment)
        }
    }

    /// Kept strictly conditional: the no-fill case must add no frame at all,
    /// or every leaf in the tree would gain a layout container that changes
    /// how it reports its own ideal size.
    ///
    /// `alignment` is where the content sits when the frame is bigger than
    /// it, which for a fill frame is the usual case; see grMobFrameAlignment
    /// for why that is not left to SwiftUI's default.
    @ViewBuilder func grMobGrow(_ grow: GrMobGrow, alignment: Alignment = .topLeading) -> some View {
        if grow == .none {
            self
        } else {
            frame(maxWidth: grow.fillWidth ? .infinity : nil,
                  minHeight: grow.minHeight > 0 ? grow.minHeight : nil,
                  maxHeight: grow.fillHeight ? .infinity : nil,
                  alignment: alignment)
        }
    }
}

/// Where a node's content sits inside a frame larger than the content — the
/// flexible frames grMobGrow and grMobDimension("100%") add.
///
/// SwiftUI's `frame` centres by default, which is the wrong default for a
/// box model: a FlexGrow(1) title box in a header row put its text in the
/// middle of the row, and the FlexGrow(1) content box of a screen floated
/// short content to the vertical middle of the window. Compose's equivalents
/// (fillMaxWidth on a Box, weight on a Column child) keep content at the
/// top-start, so top-leading is the default here.
///
/// The exceptions follow the node's own alignment styles, because the flex
/// layouts hug their children (GrMobFlexSolver.containerMain and the cross
/// size in GrMobFlexLayout): a `Column(AlignItems(center), Width("100%"))`
/// is a content-wide layout inside a screen-wide frame, and its children are
/// centred within the layout, so the frame has to centre the layout or the
/// AlignItems is invisible. Compose has the same two steps (fillMaxWidth on
/// the Column, horizontalAlignment for the children) and they agree by
/// construction; here the frame is told what the layout was told.
///
///   - Column/List (vertical): horizontal from AlignItems, with Align as the
///     fallback exactly as the layout reads it (see crossAxisValue in
///     Renderer.swift); vertical is top.
///   - Row (horizontal): vertical from AlignItems, the Row's cross axis;
///     horizontal from Align, which is the leading edge unless the app set
///     one — a hugging Row is packed to the start, as flex-start is.
///   - Everything else: horizontal from Align, the DSL's text/content
///     alignment, which keeps `Text(.., Width("100%"), Align(AlignCenter))`
///     centred as it is on every other target; vertical is top.
///
/// "stretch" is not a placement and maps to leading/top: a stretched node
/// already fills the extent there is to place it in.
func grMobFrameAlignment(_ s: GrMobStyle?, axis: Axis? = nil) -> Alignment {
    let align = s?.align ?? ""
    let items = s?.alignItems ?? ""
    let horizontal: String
    let vertical: String
    switch axis {
    case .vertical:
        horizontal = items.isEmpty ? align : items
        vertical = ""
    case .horizontal:
        horizontal = align
        vertical = items
    case nil:
        horizontal = align
        vertical = ""
    }
    let h: HorizontalAlignment
    switch horizontal {
    case "center": h = .center
    case "end", "flex-end": h = .trailing
    default: h = .leading
    }
    let v: VerticalAlignment
    switch vertical {
    case "center": v = .center
    case "end", "flex-end": v = .bottom
    default: v = .top
    }
    return Alignment(horizontal: h, vertical: v)
}

/// Go's core.Corners: four physical radii, CSS's order.
struct GrMobCorners: Equatable {
    var topLeft: CGFloat
    var topRight: CGFloat
    var bottomRight: CGFloat
    var bottomLeft: CGFloat

    /// nil for a node that named no corner: all four zero is Go's "not
    /// stated" (Corners.Set), and the fields are omitzero, so an absent key
    /// is a zero.
    static func parse(_ obj: [String: Any]?) -> GrMobCorners? {
        guard let obj else { return nil }
        func num(_ k: String) -> CGFloat { CGFloat((obj[k] as? NSNumber)?.doubleValue ?? 0) }
        let c = GrMobCorners(topLeft: num("TopLeft"), topRight: num("TopRight"),
                             bottomRight: num("BottomRight"), bottomLeft: num("BottomLeft"))
        return c == GrMobCorners(topLeft: 0, topRight: 0, bottomRight: 0, bottomLeft: 0) ? nil : c
    }
}

/// The shape a style's box is drawn in: its four corners when it named them
/// (core.CornerRadii), else its one radius, else `defaultRadius`; nil for a
/// square box unless it `clips`, which wants a square shape to clip to.
/// core's Style.Radii states the same precedence.
///
/// Always an UnevenRoundedRectangle, which with four equal radii is the
/// RoundedRectangle every box used to be drawn in (the same `.circular`
/// corner, RoundedRectangle's default), so a box that names no corners draws
/// exactly as before, and one type serves both cases: strokeBorder needs an
/// InsettableShape, which a type-erased shape is not.
///
/// core's corners are physical and SwiftUI's are leading and trailing, so a
/// right-to-left layout swaps them back: a bubble's tail points at the same
/// side of the screen on every target.
///
/// grMobBox asks for it twice. Once without `clips`, for the outline the
/// fill and the border are drawn in: nil for a square box, which both draw
/// as a zero-radius rectangle anyway. And once, only when grMobClipsToShape
/// says the box clips, for the shape to clip to, with `clips` set by
/// Overflow("hidden"), so a square box asking for it gets a square shape.
/// grMobClip clips to any shape it is given, and an unasked clip would cut
/// off overflow (shadows, a translated child) that CSS's default visible
/// allows.
func grMobShape(_ s: GrMobStyle?, defaultRadius: CGFloat = 0, clips: Bool = false,
                direction: LayoutDirection = .leftToRight) -> UnevenRoundedRectangle? {
    if let c = s?.corners {
        let rtl = direction == .rightToLeft
        return UnevenRoundedRectangle(
            topLeadingRadius: rtl ? c.topRight : c.topLeft,
            bottomLeadingRadius: rtl ? c.bottomRight : c.bottomLeft,
            bottomTrailingRadius: rtl ? c.bottomLeft : c.bottomRight,
            topTrailingRadius: rtl ? c.topLeft : c.topRight,
            style: .circular)
    }
    let r = (s?.borderRadius ?? 0) > 0 ? s!.borderRadius : defaultRadius
    if r > 0 {
        return UnevenRoundedRectangle(topLeadingRadius: r, bottomLeadingRadius: r,
                                      bottomTrailingRadius: r, topTrailingRadius: r, style: .circular)
    }
    return clips ? UnevenRoundedRectangle() : nil
}

/// Whether a box cuts what it holds, or only rounds its own fill, border and
/// shadow (N-155). Compose's clipsToShape (GrMobStyle.kt) is the same rule
/// and carries the whole argument; in short:
///
/// CSS's `border-radius` clips nothing a box holds. A child that reaches a
/// corner, or runs past the box, is drawn whole, and an `overflow` other
/// than `visible` is what clips, to the curve. This runtime used to clip
/// every rounded box to its shape, as Compose did, which no browser does.
///
/// ```
///   clips when                    why
///   Overflow not "" / "visible"   hidden, scroll and auto all clip in CSS
///   clipsContent                  the node type is one a browser cuts
///                                 whatever its Overflow: an Image (CSS trims
///                                 a replaced element's picture to its
///                                 corners), and the CodeEditor and TextGrid,
///                                 which both web targets make scroll
///                                 containers of their own accord
///   otherwise                     no: GrMobFill and GrMobBorderUnder draw in the
///                                 outline, so the corners still show round
/// ```
///
/// A true here is not yet a clip: grMobBox then asks grMobShape for the
/// shape, which is nil for a square box unless it said Overflow("hidden").
/// "scroll" and "auto" therefore clip a rounded box to its curve, as a
/// browser's scroll container does, and leave a square one alone, as they
/// always did: this target scrolls through core.Scroll and core.List, not
/// through Overflow.
///
/// Compose keeps one more case, a tappable rounded box, because its ripple is
/// bounded by nothing but the clip. SwiftUI draws no ripple (a press dims the
/// view), so the gestures play no part here.
func grMobClipsToShape(_ s: GrMobStyle?, clipsContent: Bool) -> Bool {
    let overflow = s?.overflow ?? ""
    return (!overflow.isEmpty && overflow != "visible") || clipsContent
}

/// A box's fill, drawn in its outline: rounded for a box with a radius,
/// whether or not it clips, as CSS rounds a background with `border-radius`
/// alone (N-155). The fill used to be a plain rectangle cut round by the
/// clip, which every rounded box had then.
///
/// The rounded arm is a background *view*, the shape filled, and not
/// `background(_:in:)`, which looks like the same thing and is not: it also
/// makes the shape the container shape of everything inside the box, and
/// the square arm's ShapeStyle `background(_:)` fills the container shape
/// when one is set. So every plain-filled child of a rounded box took
/// rounded corners of its own. Seen on the iPhone 17 Pro simulator with a
/// probe screen: a square bar translated past a 16pt-rounded box was drawn
/// as a pill, and a square dark child that fills a rounded box drew round
/// corners where the web and Compose draw square ones.
///
/// The square arm is what it always was, `background(_:)`, which runs under
/// the safe area where the box meets it. The shape view does not, and
/// neither did a rounded fill before, because the clip cut that part away;
/// so neither arm changes what a box draws there.
///
/// A ViewModifier rather than a `@ViewBuilder` extension, for
/// GrMobBoxModifier's reason: the if/else stays inside this one body
/// instead of adding a conditional layer to the box chain's type.
struct GrMobFill: ViewModifier {
    let color: Color?
    let shape: UnevenRoundedRectangle?

    func body(content: Content) -> some View {
        if let shape, let color {
            content.background { shape.fill(color) }
        } else {
            content.background(color ?? .clear)
        }
    }
}

/// A box's border, drawn behind its content and over its fill, and the clip
/// at the border's inner edge for a box that clips (N-164).
///
/// # The paint order
///
/// CSS paints a box's background, then its border, then its in-flow
/// children, so a child that crosses its parent's border is drawn over the
/// line. The border used to be an `.overlay`, drawn over everything inside
/// the box, so an opaque child that crossed it was striped by the line.
/// Nothing crossed while every rounded box clipped to its shape. N-155
/// stopped that, and N-155's probe screen showed it: a bar translated past a
/// 2pt-bordered rounded box had the grey border drawn across it on the
/// simulator, and under it in headless Chrome. Compose had the same defect
/// and has the same fix (GrMobStyle.kt's borderUnder).
///
/// A background placed on the content, inside GrMobFill's, which puts the
/// three in CSS's order, bottom to top: fill, border, content. `strokeBorder`
/// as before, so the line lies wholly inside the outline in the ring that
/// GrMobStyle.contentInsets leaves for it.
///
/// # The clip at the inner edge
///
/// A box that clips cuts its content inside its border: CSS clips `overflow`
/// at the padding edge, and trims a replaced element's picture there too,
/// with each corner's radius less the border's width. grMobClip cuts at the
/// outer edge, which was the same picture while the overlay covered whatever
/// the content put in the ring. With the border behind the content, a child
/// that reached the ring in a box that clips would be drawn over the line, so
/// the content is also clipped to GrMobPaddingEdge here, before the border
/// is put behind it. grMobClip stays as it was, and cuts nothing more:
/// the fill and the border are drawn inside the outline.
///
/// `clip` is grMobBox's: nil when the box does not clip, its outline when a
/// rounded box does, a square shape for Overflow("hidden") on a square one.
///
/// # Why a ViewModifier
///
/// GrMobFill's reason: the branches stay inside this one body, so the box
/// chain gains one concrete layer, and loses the opaque one grMobBorder was.
/// That chain is at the height where one more opaque layer aborted the
/// compiler (see GrMobBoxModifier).
///
/// The guard is grMobBorder's (and contentInsets'): a colour and a positive
/// width, or no border. A box with no border is passed through untouched,
/// and so is its clip, which grMobClip makes alone, as it always did.
struct GrMobBorderUnder: ViewModifier {
    let shape: UnevenRoundedRectangle?
    let color: Color?
    let width: CGFloat
    let clip: UnevenRoundedRectangle?

    func body(content: Content) -> some View {
        if let color, width > 0 {
            if let clip {
                content
                    .clipShape(GrMobPaddingEdge(outline: clip, inset: width))
                    .background { (shape ?? UnevenRoundedRectangle()).strokeBorder(color, lineWidth: width) }
            } else {
                content
                    .background { (shape ?? UnevenRoundedRectangle()).strokeBorder(color, lineWidth: width) }
            }
        } else {
            content
        }
    }
}

/// A box's outline inset by its border's width on every side, with each
/// corner's radius less the width and never below zero: CSS's padding edge,
/// where `overflow` clips. It is also where strokeBorder's stroke ends inside,
/// so the content clipped here meets the line without a gap or an overlap.
///
/// ```
///   ╭──────────────╮  outline: the box's shape at its size
///   │╭────────────╮│  this shape: inset by the width, radii less the width
///   ││  content   ││  the ring between the two is the border's
///   │╰────────────╯│
///   ╰──────────────╯
/// ```
///
/// Built from the radii rather than with `outline.inset(by:)`, so the CSS
/// rule is stated here and not left to how SwiftUI insets a rounded corner.
/// A border as wide as half the box or more leaves nothing inside, and the
/// path is empty, as a browser's padding box is then.
///
/// The outline's own mirroring is kept: grMobShape has already swapped the
/// corners for a right-to-left layout on the understanding that the shape
/// is mirrored there, as UnevenRoundedRectangle is. The corner radii and the
/// inset animate as the outline's radii did, so a Transition that changes a
/// bordered clipping box's radius eases its clip too.
struct GrMobPaddingEdge: Shape {
    var outline: UnevenRoundedRectangle
    var inset: CGFloat

    func path(in rect: CGRect) -> Path {
        let inner = rect.insetBy(dx: inset, dy: inset)
        // insetBy returns the null rectangle, with no size, when the inset
        // passes the middle.
        guard inner.width > 0, inner.height > 0 else { return Path() }
        let r = outline.cornerRadii
        return UnevenRoundedRectangle(
            topLeadingRadius: max(0, r.topLeading - inset),
            bottomLeadingRadius: max(0, r.bottomLeading - inset),
            bottomTrailingRadius: max(0, r.bottomTrailing - inset),
            topTrailingRadius: max(0, r.topTrailing - inset),
            style: outline.style
        ).path(in: inner)
    }

    var layoutDirectionBehavior: LayoutDirectionBehavior { outline.layoutDirectionBehavior }

    var animatableData: AnimatablePair<UnevenRoundedRectangle.AnimatableData, CGFloat> {
        get { AnimatablePair(outline.animatableData, inset) }
        set {
            outline.animatableData = newValue.first
            inset = newValue.second
        }
    }
}

/// One axis of core.Translate: an amount in points and a fraction of the
/// view's own extent on that axis. Two numbers because the fraction resolves
/// only against a size, which GrMobTranslate is handed at draw time, and
/// because animating the pair linearly is how CSS interpolates "-100%" to none.
struct GrMobShift: Hashable {
    var points: CGFloat
    var fraction: CGFloat

    static let zero = GrMobShift(points: 0, fraction: 0)

    /// "Npx", a bare number (points) or "N%". Anything else is zero, as it is
    /// on the web targets and Compose.
    static func parse(_ value: String) -> GrMobShift {
        let v = value.trimmingCharacters(in: .whitespaces)
        if v.hasSuffix("%") {
            guard let pct = Double(v.dropLast().trimmingCharacters(in: .whitespaces)),
                  pct.isFinite else { return .zero }
            return GrMobShift(points: 0, fraction: CGFloat(pct / 100))
        }
        let number = v.hasSuffix("px") ? String(v.dropLast(2)) : v
        guard let n = Double(number.trimmingCharacters(in: .whitespaces)),
              n.isFinite else { return .zero }
        return GrMobShift(points: CGFloat(n), fraction: 0)
    }
}

/// core.Spin, core.Glide and core.Translate, applied as a single step of
/// grMobBox's chain.
///
/// # Why one modifier
///
/// Written as two `.modifier(...)` calls, the chain gained one ModifiedContent
/// layer over what it had with Spin alone, and that one layer was enough to
/// abort the Swift compiler building ios/verify's harness ("Possible
/// non-terminating conformance substitution detected" in
/// substOpaqueTypesWithUnderlyingTypes), the same limit GrMobBoxModifier and
/// GrMobMaxWidthModifier exist to stay under. A ViewModifier struct is not
/// generic over its content, so the effects compose inside this body over
/// one fixed type, and the box chain sees the single layer Spin used to be.
/// Glide rides GrMobLoop's TimelineView rather than a modifier of its own
/// for the same reason.
///
/// # Order
///
/// Translate outside the loops: CSS applies the individual `translate` before
/// `rotate` and `transform`, so a turned box slides along the screen's axes
/// rather than its own. All of it sits outside grMobRotate and inside the
/// margin. Always applied, like GrMobLoop: zero is the identity transform,
/// and a conditional would add a _ConditionalContent layer to the chain.
///
/// # Glide replaces Translate
///
/// A gliding node's fixed shift is passed as zero, on every target alike
/// (core.Glide, "It replaces Translate on its node"); the glide's own offset
/// is the GeometryEffect inside GrMobLoop.
///
/// # Scale and the turn, innermost
///
/// core.Scale and core.RotateY are GrMobTurn, applied first in this body, so
/// they sit inside the spin and the translation and outside everything
/// grMobBox applied before this modifier (the fixed angle and the
/// reflection): the order core's turn.go fixes for every target. They joined
/// this modifier rather than the chain for the reason above: one more
/// `.modifier` in grMobBox is one more layer of a type the compiler already
/// struggles with.
struct GrMobMotion: ViewModifier {
    let spinMs: Int
    let glideMs: Int
    let translateX: GrMobShift
    let translateY: GrMobShift
    var scale: CGFloat = 1
    var rotateY: CGFloat = 0
    var backfaceHidden: Bool = false

    func body(content: Content) -> some View {
        content
            .modifier(GrMobTurn(scale: scale, degrees: rotateY, backfaceHidden: backfaceHidden))
            .modifier(GrMobLoop(spinMs: spinMs, glideMs: glideMs))
            .modifier(GrMobTranslate(x: glideMs != 0 ? .zero : translateX,
                                     y: glideMs != 0 ? .zero : translateY))
    }
}

/// core.Scale, core.RotateY and core.BackfaceHidden as one GeometryEffect: the
/// node scaled about its centre, then turned about its vertical centre line
/// and seen from core.TurnPerspective, or collapsed to its centre while it
/// hides a back that is turned toward the viewer.
///
/// # CSS's matrix, by hand
///
/// `rotation3DEffect` would turn the view, but its `perspective` argument is
/// not a distance: it is scaled by the view's own size, so one value draws a
/// small chip and a full-screen card at different depths, and neither matches
/// CSS's perspective(1000px). The projection is built here instead, as CSS
/// builds it. In SwiftUI's row-vector convention ([x y 1] · M, then divide by
/// the third component), with u and v measured from the centre:
///
///	                 ┌ cos θ   0   sin θ / d ┐
///	[u v 1] · S(s) · │   0     1       0     │  =  [s·u·cos θ,  s·v,  1 + s·u·sin θ / d]
///	                 └   0     0       1     ┘
///
/// so a point right of centre is divided by more than 1 for a positive θ and
/// draws smaller: the right edge recedes, CSS's rotateY(). d is
/// core.TurnPerspective. The whole thing is conjugated by the move to and
/// from the centre, the one origin every transform here has.
///
/// # Direction
///
/// The angle is not negated for RTL. SwiftUI runs a GeometryEffect in the
/// mirrored space of a right-to-left layout, as it does GrMobTranslate's, so a
/// positive angle sends the left (trailing) edge away there by itself: the
/// leading-relative rule core.RotateY asks for, which the web gets from
/// --grmob-inline and Compose by negating its layer's angle. ios/verify's
/// turn.swift renders both directions to hold this.
///
/// # The back face
///
/// While backfaceHidden and the angle's cosine is negative (core.Style's
/// TurnedAway), the projection shrinks the view to its centre: nothing
/// draws, and nothing hit-tests, which is how a GeometryEffect can hide a view
/// without an opacity layer of its own. Read per frame, from the eased angle,
/// so a face disappears in the frame its turn passes 90 degrees.
///
/// # Never a factor of exactly zero
///
/// SwiftUI draws a singular ProjectionTransform as if it were the identity:
/// rendered with ImageRenderer, a 200 × 100 view under a zero scale filled all
/// 20,000 of its pixels, where the built-in `.scaleEffect(0)` and this effect
/// at a factor of 1e-6 drew none (2026-12-02). So the shrink, and core.Scale's
/// zero, use [vanish] instead: a millionth of the box, which draws nothing and
/// leaves the matrix invertible.
///
/// # Under a Transition
///
/// animatableData is the factor and the angle, so grMobTransition's
/// `.animation(value:)` eases the numbers, not the matrix: 0 → 180 sweeps
/// through 90 as CSS's rotateY() interpolation does. Always applied, like
/// GrMobLoop: at a factor of 1 and an angle of 0 it is the identity.
struct GrMobTurn: GeometryEffect {
    var scale: CGFloat
    var degrees: CGFloat
    var backfaceHidden: Bool

    /// core.TurnPerspective, restated; mobile/verify holds it to the Go
    /// constant.
    static let perspective: CGFloat = 1000

    /// The smallest factor drawn; see "Never a factor of exactly zero".
    static let vanish: CGFloat = 1e-6

    var animatableData: AnimatablePair<CGFloat, CGFloat> {
        get { AnimatablePair(scale, degrees) }
        set {
            scale = newValue.first
            degrees = newValue.second
        }
    }

    func effectValue(size: CGSize) -> ProjectionTransform {
        if scale == 1 && degrees == 0 { return ProjectionTransform() }
        let cx = size.width / 2, cy = size.height / 2
        let radians = degrees * .pi / 180
        // Turned away with its back hidden: shrunk to a point at the centre.
        // An easing that overshoots may dip a shrink below zero for a frame,
        // where a negative factor would reflect the box; and zero itself is
        // singular, which SwiftUI would draw at full size. Both floor at
        // vanish.
        let s = backfaceHidden && cos(radians) < 0 ? GrMobTurn.vanish : max(scale, GrMobTurn.vanish)
        var turn = ProjectionTransform()
        turn.m11 = cos(radians)
        turn.m13 = sin(radians) / GrMobTurn.perspective
        let toCentre = CGAffineTransform(translationX: -cx, y: -cy).concatenating(
            CGAffineTransform(scaleX: s, y: s))
        return ProjectionTransform(toCentre)
            .concatenating(turn)
            .concatenating(ProjectionTransform(CGAffineTransform(translationX: cx, y: cy)))
    }
}

/// core.Translate as a GeometryEffect rather than `.offset`.
///
/// `.offset` takes points, and a percentage has to resolve against the view's
/// own size ("-100%" is a panel's whole width, whatever it is). A
/// GeometryEffect is handed that size in effectValue(size:), with no
/// GeometryReader and no extra layout pass. Its animatableData is the four
/// numbers, so the box chain's `.animation(value:)` (grMobTransition)
/// interpolates a change the way it does any other style change.
///
/// x is not negated for RTL. SwiftUI already mirrors a GeometryEffect's
/// horizontal translation under a right-to-left layoutDirection (measured with
/// ImageRenderer: a 30pt shift moved a leading square right in LTR and left in
/// RTL, the same as `.offset`), which is exactly core.Translate's
/// leading-relative rule. Like `.offset`, the effect moves hit-testing with
/// the pixels and leaves the frame reported to the parent alone.
struct GrMobTranslate: GeometryEffect {
    var x: GrMobShift
    var y: GrMobShift

    var animatableData: AnimatablePair<AnimatablePair<CGFloat, CGFloat>, AnimatablePair<CGFloat, CGFloat>> {
        get {
            AnimatablePair(AnimatablePair(x.points, x.fraction), AnimatablePair(y.points, y.fraction))
        }
        set {
            x = GrMobShift(points: newValue.first.first, fraction: newValue.first.second)
            y = GrMobShift(points: newValue.second.first, fraction: newValue.second.second)
        }
    }

    func effectValue(size: CGSize) -> ProjectionTransform {
        ProjectionTransform(CGAffineTransform(
            translationX: x.points + x.fraction * size.width,
            y: y.points + y.fraction * size.height))
    }
}

/// Maps one core.Role onto SwiftUI accessibility traits.
///
/// Seven of the twenty-five roles land on a trait; the other eighteen are spelled out
/// anyway. SwiftUI's AccessibilityTraits is a small set about *controls* —
/// button, link, image, search field, header — and has no landmarks at all
/// (VoiceOver's rotor navigates by heading, not by banner) and no tabular
/// vocabulary, so nine of those eleven have nothing here to be mapped onto;
/// the remaining two are the live regions, which SwiftUI states imperatively
/// rather than as a property of the view (see the arm below).
/// Listing them is what keeps that a decision rather than an oversight: a
/// `default:` that swallowed them would look exactly like a role nobody had
/// taught this renderer about, which is the failure grMobScaled's ContentMode
/// arms already exist to prevent.
///
/// A column header is announced as a header, which is the nearest true thing
/// this platform can say about it — VoiceOver has one notion of heading.
///
/// One arm per line, string literals first, `default:` last: mobile/verify's
/// TestSwiftTraitsCoverEveryRole reads these arms out of the source and holds
/// them against core.Roles().
/// Go's core.Style.AccessibilityHeadingLevel as a SwiftUI heading level.
///
/// SwiftUI is the one native of the two that can express this at all —
/// Compose's `heading()` takes no argument — so the level reaches VoiceOver's
/// heading rotor here and is documented as inert in GrMobStyle.kt.
///
/// Two guards, matching the heading arm of the web exporters line for line
/// (htmlout's ariaLevel and the WASM runtime's). The role guard is ARIA's
/// scoping, which Go's field doc adopts: a level belongs to a heading, and a
/// columnheader takes the header trait without one. The range guard drops
/// rather than clamps — `.unspecified` is what a 0 or a 7 means, and inventing
/// an `.h6` for a 7 would state a structure the app never described.
///
/// # The other two roles aria-level serves have no mapping here
///
/// ARIA defines aria-level for listitem and row as well, which Go carries as
/// core.Style.AccessibilityNestingLevel — how deep an item sits inside a
/// nested collection. SwiftUI has no nesting-depth property of any kind, and
/// Compose's nearest one describes an item's index within a single collection
/// rather than its depth within nested ones, so that field is inert on both
/// natives and lives on the web alone. The key is deliberately not parsed
/// into GrMobStyle, for the reason the heading gap is written down in
/// GrMobStyle.kt: a field silently ignored is indistinguishable from one
/// nobody had heard of. mobile/verify/nesting_level_test.go pins both halves.
private func grMobHeadingLevel(_ s: GrMobStyle) -> AccessibilityHeadingLevel {
    guard s.accessibilityRole == "heading" else { return .unspecified }
    switch s.accessibilityHeadingLevel {
    case 1: return .h1
    case 2: return .h2
    case 3: return .h3
    case 4: return .h4
    case 5: return .h5
    case 6: return .h6
    default: return .unspecified
    }
}

/// # AccessibilityID and AccessibilityControls are not read here
///
/// Go's two IDREF props — an element identity and the aria-controls that
/// points at it — cross the bridge and are deliberately unparsed. There is no
/// relationship of that kind in SwiftUI's semantics vocabulary: VoiceOver moves
/// through a screen by swiping to the next element, not by following a
/// reference from a tab to the region it shows, so there is nothing here for
/// the pair to become.
///
/// The near miss is `accessibilityIdentifier`, and taking it would be wrong
/// rather than approximate. That property is a UI-test selector — XCUITest
/// reads it, VoiceOver never does — so filling it from an ARIA wiring string
/// would silently turn every hand-built tab into a test handle and still
/// announce nothing. mobile/verify/idref_test.go pins both halves.
///
/// # AccessibilitySelectionFollowsFocus is not read here either
///
/// Go's flag says a composite widget should choose the member its arrow keys
/// land on. It crosses the bridge and is deliberately unparsed, and the reason
/// is the flat one: there are no arrow keys. VoiceOver crosses a collection by
/// swipe, and a swipe moves the reader's cursor without moving focus at all —
/// so "selection follows focus" describes a sequence that does not happen on
/// this platform, rather than a behaviour SwiftUI spells differently.
///
/// The near miss is `.accessibilityRespondsToUserInteraction` or reaching for
/// `AccessibilityFocusState`, and both would be wrong in the same way: they are
/// about *whether* an element takes the reader's attention, where this is about
/// what a widget does once the attention has already moved. Acting on the flag
/// would mean firing the app's OnTap on every swipe past a row, which is a
/// selection nobody asked for on the one platform where the user cannot see it
/// coming. mobile/verify/followsfocus_test.go pins both halves.
///
/// # AccessibilityExpanded is not read here either, for a different reason
///
/// Go's core.ExpandedState — whether a disclosure is open — crosses the bridge
/// and is deliberately unparsed. This is not the IDREF case above, where the
/// concept has no meaning on the platform: a disclosure means exactly what it
/// means everywhere, SwiftUI ships a `DisclosureGroup`, and VoiceOver does
/// announce its state. What is missing is a *property to put it in*.
/// `AccessibilityTraits` has no expanded member, and `DisclosureGroup`
/// announces itself by writing an accessibility **value** — a localized string
/// SwiftUI supplies from its own bundle.
///
/// The near miss is therefore `accessibilityValue`, and taking it would mean
/// this renderer emitting the literal "expanded" or "collapsed" in English,
/// for every app, in every locale. That is the same move `comps.Chip`
/// deleted when it stopped appending ", selected" to its accessibility label:
/// a state written into a text channel, announced in the wrong place and in a
/// language nobody chose. The value slot also belongs to the app — a slider
/// or a field that states its own value would have it overwritten.
///
/// So this platform says nothing, and Compose — which has `expand`/`collapse`
/// semantics actions — says what it can. That asymmetry is the reverse of the
/// usual one for this framework, where the natives agree and the web is the
/// strict target. mobile/verify/expanded_test.go pins the note, the absence of
/// a parse, and the property it is turning down.
///
/// # AccessibilityHasPopup is not read here either
///
/// Go's popup kind says a control opens a dialog before it is pressed.
/// `AccessibilityTraits` has no popup member. The near miss is
/// `accessibilityHint`, which belongs to the app and would need this renderer
/// to write the English words "opens a dialog" into it — the move the note
/// above refuses for "expanded". A Modal presents here as a sheet, which
/// VoiceOver announces as it appears, so the warning arrives one step late
/// rather than not at all. The key is deliberately not parsed;
/// mobile/verify/expanded_test.go pins both halves.
private func grMobTraitsFor(_ role: String) -> AccessibilityTraits {
    switch role {
    case "heading", "columnheader": .isHeader
    case "button": .isButton
    // The one platform of the four that distinguishes a link from a button in
    // its own vocabulary, which is the argument for core.RoleLink existing.
    case "link": .isLink
    case "search": .isSearchField
    // A node standing in for a picture — VoiceOver announces the trait and
    // then the accessibilityLabel, instead of reading the parts the label was
    // supplied to replace.
    case "img": .isImage
    // The strip, not the control in it. SwiftUI has the container half of the
    // tab pair and no trait for a single tab; Compose has exactly the
    // opposite, which is why core.Role carries both and neither platform's
    // vocabulary could have supplied them. See core/role.go.
    case "tablist": .isTabBar
    // The other half, which this platform cannot name. A tab announces as a
    // button (it is one) plus, when the app states it, the .isSelected trait
    // grMobSelectedTrait adds — which is the part of "tab 2 of 3" VoiceOver
    // can actually be told here.
    case "tab": []
    // The region a tab shows. No trait, and little lost: what makes a tabpanel
    // announce as one on the web is being pointed at by an aria-controls, and
    // VoiceOver moves by swiping to the next element rather than by following
    // a reference — the same reason the IDREF pair above is unparsed. A
    // core.TabView announces correctly here regardless, through the bar
    // Renderer.swift draws.
    case "tabpanel": []
    // No SwiftUI trait names these.
    case "table", "rowgroup", "row", "cell": []
    case "list", "listitem": []
    // A listbox and one option in it. SwiftUI names neither, and the loss is
    // smaller than the empty arm suggests: what a chosen row most needs said
    // is the *state*, and grMobSelectedTrait below adds .isSelected on any
    // view without asking what contains it. Missing is only the container's
    // word for what the choice is among — which VoiceOver, navigating by
    // swipe rather than by arrow key, does not use the way a browser does.
    case "listbox", "option": []
    // A radio group and one radio in it. SwiftUI has no trait for either —
    // no radio-button trait, no container word for a set of them — so this is
    // the listbox pair's loss again: the checked radio is announced through
    // .isSelected, which grMobSelectedTrait adds on any view, and the word
    // "radio button" is what this platform cannot say.
    case "radiogroup", "radio": []
    // An interactive grid and one cell in it. No trait names a grid, and
    // VoiceOver moves through one by swiping rather than by arrow key, so the
    // container's word is the loss. The cell is a control and .isButton is the
    // control word this platform has — the same trait comps.Calendar's days
    // carried while they were RoleButton, so moving the widget onto the grid
    // pair changed nothing a VoiceOver user hears.
    case "grid": []
    case "gridcell": .isButton
    // A progress bar. No trait names one, and — unlike `tab` above, whose
    // state VoiceOver can at least be told — there is nothing this platform
    // can be told about the position either: `accessibilityValue` takes a
    // string and SwiftUI has no numeric equivalent of Compose's
    // ProgressBarRangeInfo. So the whole announcement here is whatever words
    // the app put in core.ValueRange.Text; see grMobValueText.
    case "progressbar": []
    case "banner", "navigation", "toolbar": []
    // The field that owns a popup list. No trait names one; the field is a
    // TextField, which VoiceOver already announces as editable, and the list
    // under it is reached by swiping. See core.RoleComboBox.
    case "combobox": []
    // Nor these: SwiftUI announces a change through
    // AccessibilityNotification, which is an imperative call at the moment of
    // the change and not a property of the view that changed. "log" is the
    // third of that family and is dropped with them — its distinction from
    // "status" is about the shape of the content (appended and ordered rather
    // than replaced), which this platform has no way to state at all.
    case "status", "alert", "log": []
    // The naming role, and the one empty arm here that is empty because this
    // platform does not *need* it rather than because it cannot say it. On the
    // web a name on a generic element is prohibited and dropped, so `group` is
    // what makes an accessibilityLabel on a plain container audible at all;
    // VoiceOver honours accessibilityLabel on any view, so there is nothing
    // for the role to unlock here. See core/role.go's RoleGroup.
    case "group": []
    default: []
    }
}

/// Go's core.SelectedState as a trait.
///
/// SwiftUI has one word where ARIA has two: .isSelected covers both
/// aria-selected and aria-pressed, so unlike the two web targets this needs no
/// switch on the role — see the mapping table in Go's
/// core.Style.AccessibilitySelected.
///
/// It also has no word for the *off* state. An unselected control simply
/// carries no trait, which is the same view an unstated one produces, so this
/// platform cannot distinguish "off" from "not selectable" and does not try.
/// That is a real loss and it is on SwiftUI's side of the line: the value
/// crosses the bridge and there is nothing here to spend it on. The web
/// targets, where a tablist genuinely needs every tab to answer, write both.
///
/// The role is deliberately not consulted. VoiceOver honours .isSelected on
/// any view, so guarding it the way the web exporters do would drop a state
/// this platform would otherwise have announced — the web is strict because
/// ARIA scopes its attributes, not because the framework does.
private func grMobSelectedTrait(_ state: String) -> AccessibilityTraits {
    state == "true" ? .isSelected : []
}

/// Go's core.CurrentKind as a trait.
///
/// SwiftUI has no current trait. .isSelected is what a UITabBar's current item
/// carries, so VoiceOver announces a current bottom-bar cell here as it
/// announces the platform's. The kind (page, step, true) is not distinguished.
///
/// A stated core.SelectedState wins, including "false": grMobSelectedTrait has
/// already answered for it, and a node that says both is making the more
/// specific claim with that field.
///
/// "date" is not folded. A calendar's today cell carrying .isSelected would be
/// announced as the chosen day, and a calendar has a chosen day of its own; the
/// fact goes into the label instead, through grMobCurrentLabel. See Go's
/// core.CurrentKind, "CurrentDate is the exception to the fold".
private func grMobCurrentTrait(_ kind: String, selected: String) -> AccessibilityTraits {
    !kind.isEmpty && kind != "date" && selected.isEmpty ? .isSelected : []
}

/// The accessibility label with core.CurrentDate spoken into it.
///
/// SwiftUI has no current trait and "today" must not become .isSelected (see
/// grMobCurrentTrait), so the label is the one channel left. The suffix is the
/// one comps.Calendar used to write in Go for every target; it moved here when
/// the web targets gained aria-current="date", which a browser's screen reader
/// announces in the user's own language.
///
/// The word is the platform's, in the user's language: grMobTodayWord asks
/// Foundation, as the web's aria-current="date" asks the screen reader. Only
/// the ", " joining it to the label is fixed; a comma is a pause to
/// VoiceOver in every language it speaks.
///
/// # Why the label and not the accessibility value, as Compose uses its state
///
/// VoiceOver reads label, value and traits as separate parts, so the value
/// would let VoiceOver do the joining, which is what Compose's
/// stateDescription does on Android. It was tried and measured: on a
/// simulator, XCUITest read the tutorial calendar's today cell with the label
/// and an EMPTY value, both with the value applied by grMobValueText and with
/// it applied beside the label here. That cell's box has control children
/// (its numeral), so it stays an accessibility container, and the value does
/// not reach the element that carries the label, while the label does. So the
/// word stays in the one channel that is known to arrive.
///
/// Only called with a non-empty label (grMobAccessibility's branch requires
/// one), so there is no bare ", today" to guard against here.
private func grMobCurrentLabel(_ label: String, kind: String) -> String {
    kind == "date" ? label + ", " + grMobTodayWord() : label
}

/// Foundation's word for the current day ("today", "aujourd’hui", "heute") in
/// the user's current locale.
///
/// RelativeDateTimeFormatter's `.named` style turns a zero-day offset into the
/// word rather than "in 0 days". A formatter per call, not a shared one: it
/// runs once per today cell per body evaluation, and a global formatter is a
/// non-Sendable value that strict concurrency checking refuses to share.
private func grMobTodayWord() -> String {
    let formatter = RelativeDateTimeFormatter()
    formatter.dateTimeStyle = .named
    formatter.locale = .autoupdatingCurrent
    return formatter.localizedString(from: DateComponents(day: 0))
}


/// core.MaxWidth as a proposal cap; see GrMobMaxWidthLayout.
///
/// A ViewModifier, not a `@ViewBuilder` extension on View like its neighbours,
/// and the difference is the compiler's rather than the layout's. Called from
/// grMobBox's chain as a generic extension, `GrMobMaxWidthLayout(...) { self }`
/// crashed swiftc in SILGen (signal 6 in QueryReplacementTypeArray while
/// lowering GrMobBoxModifier.body): a Layout's callAsFunction is itself generic
/// over its content, and nesting that inside the chain's opaque types was one
/// substitution too many. Inside a modifier the content is the one concrete
/// `_ViewModifier_Content<Self>` type — the same reason GrMobBoxModifier
/// exists — and the crash is gone.
///
/// The body stays strictly conditional, like grMobGrow: an uncapped node —
/// nearly every node — gets its content back with no layout container around
/// it, so its ideal size is not reported through one more layer for nothing.
struct GrMobMaxWidthModifier: ViewModifier {
    let value: String
    let margin: CGFloat
    /// True when a flex Row has already resolved this node's percentage cap
    /// along its main axis; see GrMobFlexSolver.percentCaps.
    @Environment(\.grMobPercentCapResolved) private var resolvedByParent

    @ViewBuilder func body(content: Content) -> some View {
        if value.isEmpty || value == "none" || value == "auto" {
            content
        } else if resolvedByParent && value.hasSuffix("%") {
            // The Row proposes a slot already held to the cap. Resolving the
            // percentage again here would take it of that slot, and compound.
            // Reset for the subtree, so a descendant's own percentage is its
            // own parent's to resolve.
            content.environment(\.grMobPercentCapResolved, false)
        } else {
            GrMobMaxWidthLayout(value: value, margin: margin) {
                content.environment(\.grMobPercentCapResolved, false)
            }
        }
    }
}

/// Set by FlexChildren on a Row child whose percentage MaxWidth the Row's
/// layout resolves itself, and read by that child's GrMobMaxWidthModifier,
/// which resets it for everything beneath. An environment value rather than
/// a style field because it is a fact about the parent, which the child's
/// own style cannot know.
private struct GrMobPercentCapResolvedKey: EnvironmentKey {
    static let defaultValue: Bool = false
}

extension EnvironmentValues {
    var grMobPercentCapResolved: Bool {
        get { self[GrMobPercentCapResolvedKey.self] }
        set { self[GrMobPercentCapResolvedKey.self] = newValue }
    }
}

/// The horizontal margin grMobBox reserves outside a node's border box.
func grMobHorizontalMargin(_ s: GrMobStyle?) -> CGFloat {
    guard let s else { return 0 }
    return CGFloat(s.margin.left + s.margin.right)
}

/// CSS `max-width` for one view: never propose more than the cap, never report
/// more than the cap, and sit at the leading edge of a wider slot.
///
/// A Layout rather than `.frame(maxWidth: cap)`, because a flexible frame with
/// only a maximum is greedy: it reports min(cap, proposal) even around content
/// that wants less, so a hugging label given a 320-point cap would claim 320
/// points of its row. CSS's max-width never grows a box. This proposes the
/// capped width inward and reports what the child actually took.
///
/// ```
///   proposal W     child is proposed              reports               places child
///   ──────────     ─────────────────              ───────               ────────────
///   definite       min(W, cap + margin)           min(child, that)      leading edge
///   nil (ideal)    nil; cap + margin only if      min(child, cap + m)
///                  the ideal overflows the cap
/// ```
///
/// The nil row is what a flex parent's basis measurement asks (baseMains in
/// Renderer.swift proposes nil on the main axis). A Text proposed nil answers
/// with its one-line width; clamping that number without re-proposing would
/// report a capped frame around a line that still draws uncapped, so an ideal
/// wider than the cap is measured again at the cap and wraps there — CSS's
/// hypothetical main size clamped by max-width.
///
/// Placement is leading, not centred: a parent that hands over bounds wider
/// than this reported — a stretched Column child is placed at the whole cross
/// extent — gets a capped box at the start of its slot, which is where CSS
/// puts a stretched item that max-width stopped short. Centring is the
/// author's to ask for with the parent's AlignItems, as on the web.
///
/// Not handled: a FlexGrow child in a Row whose cap binds keeps the share the
/// solver gave it and leaves the rest of that share empty. CSS re-runs the
/// distribution with that item frozen at its max; GrMobFlexSolver has no max
/// input, and Compose has the same gap (see widthModifier in GrMobStyle.kt).
struct GrMobMaxWidthLayout: Layout {
    let value: String
    /// Horizontal margin inside this layer, added back to the cap.
    let margin: CGFloat

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        guard let child = subviews.first else { return .zero }
        let size = child.sizeThatFits(childProposal(proposal, child: child))
        guard let bound = outerLimit(proposal.width) else { return size }
        return CGSize(width: min(size.width, bound), height: size.height)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        guard let child = subviews.first else { return }
        // Resolved against the bounds actually drawn into, as GrMobFlexLayout
        // does, so a parent that places this wider than it measured still
        // gets a capped child rather than one proposed the whole slot.
        let inner = childProposal(ProposedViewSize(width: bounds.width, height: bounds.height),
                                  child: child)
        child.place(at: bounds.origin, anchor: .topLeading, proposal: inner)
    }

    /// The cap plus the margin it must not eat, against an offered width.
    private func outerLimit(_ offered: CGFloat?) -> CGFloat? {
        GrMobMaxWidth.limit(value, available: offered).map { $0 + margin }
    }

    private func childProposal(_ p: ProposedViewSize, child: LayoutSubview) -> ProposedViewSize {
        guard let offered = p.width else {
            // Ideal-size query: only a points cap can bind (a percentage has
            // nothing to resolve against), and only if the ideal overflows it.
            guard let bound = outerLimit(nil),
                  child.sizeThatFits(p).width > bound else { return p }
            return ProposedViewSize(width: bound, height: p.height)
        }
        // `.infinity` is a proposal too (SwiftUI's max-size probe): a points
        // cap binds it, and a percentage of it resolves to nothing.
        guard let bound = outerLimit(offered.isFinite ? offered : nil) else { return p }
        return ProposedViewSize(width: min(offered, bound), height: p.height)
    }
}

/// A core.MinWidth or core.MinHeight in points ("280px" or a bare number), or
/// nil for anything that sets no floor without a parent to resolve against:
/// "", "auto", "none", a percentage, zero or a negative number (invalid CSS,
/// dropped as Compose drops it). GrMobMinSize.floor with no offered length.
func grMobFloorPoints(_ value: String) -> CGFloat? {
    GrMobMinSize.floor(value, available: nil)
}

/// A percentage MinWidth/MinHeight; see grMobMinimum. A ViewModifier around
/// the Layout for GrMobMaxWidthModifier's reason: a Layout called from the
/// @ViewBuilder chain directly crashed swiftc.
struct GrMobMinimumModifier: ViewModifier {
    let width: String
    let height: String
    let alignment: Alignment

    func body(content: Content) -> some View {
        GrMobMinimumLayout(width: width, height: height, alignment: alignment) { content }
    }
}

/// CSS `min-width` / `min-height` with a percentage, resolved per proposal.
///
/// The same contract as `frame(minWidth:minHeight:alignment:)`, with the floor
/// computed from what the parent offers on each axis:
///
/// ```
///   floor     = GrMobMinSize.floor(value, available: proposal on that axis)
///   child is proposed   max(proposal, floor)   (nil stays nil: an ideal query)
///   reports             max(child, floor)      even when proposed less, so a
///                                              floored flex item overflows
///                                              rather than shrinks
///   places child        inside the bounds, at `alignment`
/// ```
///
/// A floor in points on the other axis goes through the same function, which
/// reads points without an offered length, so a mixed pair needs no second
/// path.
struct GrMobMinimumLayout: Layout {
    let width: String
    let height: String
    let alignment: Alignment

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        guard let child = subviews.first else { return .zero }
        let w = GrMobMinSize.floor(width, available: proposal.width)
        let h = GrMobMinSize.floor(height, available: proposal.height)
        let inner = ProposedViewSize(width: proposal.width.map { max($0, w ?? 0) },
                                     height: proposal.height.map { max($0, h ?? 0) })
        let size = child.sizeThatFits(inner)
        return CGSize(width: max(size.width, w ?? 0), height: max(size.height, h ?? 0))
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        guard let child = subviews.first else { return }
        // The bounds already hold the floor (they are at least what
        // sizeThatFits reported), so the child is proposed the bounds and
        // placed where `alignment` puts a smaller box inside them, as a
        // flexible frame does.
        let inner = ProposedViewSize(width: bounds.width, height: bounds.height)
        let size = child.sizeThatFits(inner)
        let x = bounds.minX + (bounds.width - size.width) * grMobAlignmentFraction(alignment.horizontal)
        let y = bounds.minY + (bounds.height - size.height) * grMobAlignmentFraction(alignment.vertical)
        child.place(at: CGPoint(x: x, y: y), anchor: .topLeading, proposal: inner)
    }
}

/// Where along its slack an alignment puts a box: 0 at the start, 1 at the
/// end, 0.5 for centre and anything else (a custom guide has no fixed answer
/// here, and centre is SwiftUI's own default).
private func grMobAlignmentFraction(_ h: HorizontalAlignment) -> CGFloat {
    h == .leading ? 0 : (h == .trailing ? 1 : 0.5)
}

private func grMobAlignmentFraction(_ v: VerticalAlignment) -> CGFloat {
    v == .top ? 0 : (v == .bottom ? 1 : 0.5)
}

/// The first page-global chord of a core.AccessibilityKeyShortcuts value, as
/// SwiftUI's keyboardShortcut arguments, or nil when there is none.
///
/// # Which chords
///
/// Page-global means the chord holds Control, Alt or Meta, or its key is an
/// F-key, the same rule as the web and Compose; see Go's
/// Style.AccessibilityKeyShortcuts for why a bare key (PageDown, a letter) is
/// left to the widget that owns it.
///
/// # F-keys are not SwiftUI's
///
/// A chord whose key is an F-key is skipped here and pressed by
/// GrMobFunctionKeys instead, from the GameController framework's keyboard.
///
/// KeyEquivalent has no named function keys. Its named keys are AppKit's
/// function-key characters in the Unicode private use area (`.upArrow` is
/// U+F700, `.pageUp` U+F72C, measured by printing them), and F1 to F12 sit at
/// U+F704 to U+F70F in the same table, so a KeyEquivalent built from U+F709
/// was tried for F6. It compiled and never fired: on the iOS 26.5 simulator,
/// XCUITest's typeKey(.F6) pressed nothing, both as a Button's own shortcut
/// and as the second one behind it, while Control+Option+K fired in both
/// positions. SwiftUI's mapping to UIKeyCommand inputs covers the named keys
/// and not the F-key characters.
///
///	ARIA          SwiftUI
///	Control       .control
///	Alt           .option
///	Meta          .command     (Command on an iPad keyboard)
///	Shift         .shift
///	"p", "P"      KeyEquivalent("p")
///	Enter         .return      and the other named keys in the switch
///	F1 … F12      none here: GrMobFunctionKeys
///
/// A chord with an unknown modifier or key name is skipped, so a misspelling
/// adds no shortcut rather than a wrong one. The first usable chord is the
/// Button's own keyboardShortcut; see grMobKeyShortcut for the rest, and
/// grMobBoxKeyShortcuts for a tappable box, which has no slot of its own.
func grMobKeyChord(_ spec: String) -> (key: KeyEquivalent, modifiers: EventModifiers)? {
    grMobKeyChords(spec).first
}

/// Every page-global chord of a core.AccessibilityKeyShortcuts value, in the
/// order written, as grMobKeyChord describes each one.
func grMobKeyChords(_ spec: String) -> [(key: KeyEquivalent, modifiers: EventModifiers)] {
    var found: [(key: KeyEquivalent, modifiers: EventModifiers)] = []
    chords: for chord in spec.split(separator: " ") {
        var parts = chord.split(separator: "+", omittingEmptySubsequences: false).map(String.init)
        guard let name = parts.popLast(), !name.isEmpty else { continue }
        var modifiers: EventModifiers = []
        for part in parts {
            switch part {
            case "Control": modifiers.insert(.control)
            case "Alt": modifiers.insert(.option)
            case "Meta": modifiers.insert(.command)
            case "Shift": modifiers.insert(.shift)
            default: continue chords
            }
        }
        // An F-key chord is GrMobFunctionKeys'; see "F-keys are not SwiftUI's".
        if grMobFunctionKeyNumber(name) != nil { continue }
        // A chord with no Control, Alt or Meta is not page-global.
        guard !modifiers.subtracting(.shift).isEmpty else { continue }
        let key: KeyEquivalent
        if name.count == 1, let c = name.lowercased().first {
            key = KeyEquivalent(c)
        } else {
            switch name {
            case "Enter": key = .return
            case "Escape": key = .escape
            case "Tab": key = .tab
            case "Backspace": key = .delete
            case "Delete": key = .deleteForward
            case "ArrowUp": key = .upArrow
            case "ArrowDown": key = .downArrow
            case "ArrowLeft": key = .leftArrow
            case "ArrowRight": key = .rightArrow
            case "Home": key = .home
            case "End": key = .end
            case "PageUp": key = .pageUp
            case "PageDown": key = .pageDown
            default: continue chords
            }
        }
        found.append((key, modifiers))
    }
    return found
}

/// 1 to 12 for "F1" to "F12", nil for anything else, including spellings
/// such as "F01" and F13 and above: GrMobFunctionKeys listens for F1 to F12,
/// the function row every Apple keyboard has, where the web accepts up to
/// F24.
func grMobFunctionKeyNumber(_ name: String) -> Int? {
    guard name.count >= 2, name.count <= 3, name.first == "F",
          let n = Int(name.dropFirst()), (1...12).contains(n),
          String(n) == name.dropFirst() else { return nil }
    return n
}

/// One F-key chord of a core.AccessibilityKeyShortcuts value, or a key press
/// described the same way: the F-key's number and the modifiers held with it.
///
/// The half of the value SwiftUI cannot deliver (see "F-keys are not
/// SwiftUI's" on grMobKeyChord). GrMobFunctionKeys builds one from each F-key
/// press and GrMobRuntime.pressFunctionKey looks for a node declaring an
/// equal one. An F-key is page-global with or without modifiers, as on the
/// web and Compose, and modifiers match exactly, so Shift+F6 does not answer
/// F6.
struct GrMobFunctionKeyChord: Equatable {
    let number: Int
    let control: Bool
    let alt: Bool
    let meta: Bool
    let shift: Bool

    /// The F-key chords of a value, in order; every other chord is skipped,
    /// as is one with an unknown modifier.
    static func parseAll(_ spec: String) -> [GrMobFunctionKeyChord] {
        spec.split(separator: " ").compactMap { chord in
            var parts = chord.split(separator: "+", omittingEmptySubsequences: false).map(String.init)
            guard let name = parts.popLast(), let number = grMobFunctionKeyNumber(name) else { return nil }
            var control = false, alt = false, meta = false, shift = false
            for part in parts {
                switch part {
                case "Control": control = true
                case "Alt": alt = true
                case "Meta": meta = true
                case "Shift": shift = true
                default: return nil
                }
            }
            return GrMobFunctionKeyChord(number: number, control: control, alt: alt, meta: meta, shift: shift)
        }
    }
}

extension View {
    /// A Button's page-global shortcuts, from grMobKeyChords. Strictly
    /// conditional, like grMobGrow: a button that declares none gets itself
    /// back, with no modifier in its chain.
    ///
    /// # Every chord, not only the first
    ///
    /// A view carries one keyboardShortcut, so the first chord goes on the
    /// Button itself, where it also presses the Button's own action and is
    /// disabled with it. Each further chord ("Control+Alt+K F6" declares two,
    /// and the web and Compose answer both) is a Button of its own behind it,
    /// running `press`:
    ///
    /// ```
    ///   Button ─ .keyboardShortcut(chord 1)
    ///     └ background
    ///         ├ Button(press) .keyboardShortcut(chord 2)   invisible, 0×0
    ///         └ Button(press) .keyboardShortcut(chord 3)
    /// ```
    @ViewBuilder func grMobKeyShortcut(_ spec: String, press: @escaping () -> Void) -> some View {
        let chords = grMobKeyChords(spec)
        if let first = chords.first {
            // Through a ViewModifier rather than .keyboardShortcut directly:
            // the modifier is what can read grMobAccessibilityHidden, and a
            // chord inside a hidden subtree must not be live. See
            // GrMobVisibleChord.
            modifier(GrMobVisibleChord(key: first.key, modifiers: first.modifiers))
                .background { GrMobShortcutButtons(chords: Array(chords.dropFirst()), press: press) }
        } else {
            self
        }
    }

    /// A tappable box's page-global shortcuts: every chord on an invisible
    /// Button behind the box, running its tap. See GrMobGestures.
    ///
    /// A box is not a Button, so it has no keyboardShortcut slot of its own
    /// to give the first chord; each chord takes the route grMobKeyShortcut
    /// gives the second and later ones. Strictly conditional, so a box that
    /// declares no chord gets itself back.
    @ViewBuilder fileprivate func grMobBoxKeyShortcuts(_ spec: String, press: @escaping () -> Void) -> some View {
        let chords = grMobKeyChords(spec)
        if chords.isEmpty {
            self
        } else {
            background { GrMobShortcutButtons(chords: chords, press: press) }
        }
    }
}

/// Invisible Buttons, one per chord, each pressing `press` from a hardware
/// keyboard: the half of a page-global shortcut SwiftUI can only attach to a
/// Button. Shared by a Button's further chords (grMobKeyShortcut) and by a
/// tappable box's every chord (grMobBoxKeyShortcuts).
///
/// Invisible by opacity and a zero frame rather than `.hidden()`, which
/// SwiftUI treats as not there and so drops the shortcut with it. Hidden from
/// accessibility and from touch. A `.disabled` on an ancestor reaches these
/// Buttons as it reaches any, so a disabled control's chords go with it.
struct GrMobShortcutButtons: View {
    let chords: [(key: KeyEquivalent, modifiers: EventModifiers)]
    let press: () -> Void

    /// A chord inside a core.AccessibilityHidden subtree is not live; see
    /// GrMobAccessibilityHiddenKey. Read here rather than at the call sites
    /// because both of them — a Button's further chords and a tappable box's
    /// every chord — arrive through this one view.
    ///
    /// The Buttons below set accessibilityHidden(true) on THEMSELVES, which is
    /// a different statement: it keeps a 0×0 control out of the reader's
    /// swipe order and says nothing about whether the chord should fire.
    @Environment(\.grMobAccessibilityHidden) private var subtreeHidden

    var body: some View {
        if subtreeHidden {
            EmptyView()
        } else {
            ForEach(Array(chords.enumerated()), id: \.offset) { _, chord in
                Button("", action: press)
                    .keyboardShortcut(chord.key, modifiers: chord.modifiers)
                    .opacity(0)
                    .frame(width: 0, height: 0)
                    .accessibilityHidden(true)
                    .allowsHitTesting(false)
            }
        }
    }
}

/// One keyboardShortcut, applied only outside a core.AccessibilityHidden
/// subtree.
///
/// A View extension cannot read the environment — `grMobKeyShortcut` is a
/// function on View, not a View — and the first chord of a Button goes on the
/// Button itself rather than through GrMobShortcutButtons, so it needs a
/// modifier of its own to ask the same question.
///
/// Applying nothing is the right "off": a keyboardShortcut that is not
/// attached cannot be matched, where `.disabled(true)` would also grey the
/// Button out for everyone.
struct GrMobVisibleChord: ViewModifier {
    let key: KeyEquivalent
    let modifiers: EventModifiers

    @Environment(\.grMobAccessibilityHidden) private var subtreeHidden

    @ViewBuilder func body(content: Content) -> some View {
        if subtreeHidden {
            content
        } else {
            content.keyboardShortcut(key, modifiers: modifiers)
        }
    }
}

extension View {
    /// core.TextColor on a container, inherited by every Text under it that
    /// states none, as CSS's `color` is on the web: the container sets the
    /// foreground style, and a Text's `.primary` (grMobTextStyle) resolves
    /// against it. Before this a plain core.Text drew the system's primary
    /// whatever its container said.
    ///
    /// Applied by the container views after grMobBox rather than inside
    /// GrMobBoxModifier, whose chain is at the height where one more layer
    /// crashes the compiler; a ViewModifier whose branch is inside its own
    /// body keeps the caller's type one layer deep.
    func grMobInk(_ s: GrMobStyle?) -> some View {
        modifier(GrMobInkModifier(color: s?.textColor))
    }
}

private struct GrMobInkModifier: ViewModifier {
    let color: Color?

    func body(content: Content) -> some View {
        if let color {
            content.foregroundStyle(color)
        } else {
            content
        }
    }
}

/// grMobRole as one concrete step of GrMobBoxModifier's chain, stating nothing
/// on a quiet container: a Row, Column, Card, Box or ZStack with nothing to say
/// (grMobStatesNoSemantics). Its empty traits and unspecified heading would
/// fold such a container into its one visible element, and that element's
/// frame would take in every hidden sibling (N-174; see GrMobHidden).
///
/// The branch is on presence, never on a value: a node is quiet or not for as
/// long as it has no role, label, selection and so on, so a selection that
/// toggles, or Hidden flipping, keeps the node's identity (N-106).
private struct GrMobRoleModifier: ViewModifier {
    let style: GrMobStyle?
    let quiet: Bool

    func body(content: Content) -> some View {
        if quiet {
            content
        } else {
            content.grMobRole(style)
        }
    }
}

/// grMobValueText's modifier: a stated value, or nothing at all. See there
/// for why nothing is not `accessibilityValue("")`.
private struct GrMobValueTextModifier: ViewModifier {
    let text: String

    func body(content: Content) -> some View {
        if text.isEmpty {
            content
        } else {
            content.accessibilityValue(Text(text))
        }
    }
}
