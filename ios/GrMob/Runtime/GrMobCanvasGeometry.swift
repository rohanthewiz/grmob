import Foundation

// The arithmetic half of core.Canvas on iOS: how a viewBox maps onto the
// canvas's measured box, and how core's flat path opcodes decode into drawing
// calls. Everything that can be wrong without a pixel being drawn lives here.
//
// Foundation only (for NSNumber, which is what JSONSerialization hands back for
// every number), so ios/verify links it into its harness and runs it against
// cases Go generates (internal/canvasfixture). GrMobCanvas in Renderer.swift is
// the SwiftUI half, which only forwards these calls to a Path. The Kotlin
// transliteration is GrMobCanvasGeometry.kt, held to the same table.

/// A viewBox-to-box mapping: a point (x, y) in viewBox units lands at
/// (x · scaleX + offsetX, y · scaleY + offsetY) in points.
struct GrMobCanvasViewport: Equatable {
    let scaleX: Double
    let scaleY: Double
    let offsetX: Double
    let offsetY: Double

    /// The mapping for a vw × vh viewBox drawn into a width × height box —
    /// core.CanvasMapping, restated.
    ///
    ///   stretch  each axis on its own: SVG preserveAspectRatio="none"
    ///   fit      one factor, the smaller, with the slack split evenly on the
    ///            axis that has it: SVG "xMidYMid meet"
    ///
    /// A non-positive viewBox side reads as 100, which is what core.Canvas
    /// writes for one, so a hand-assembled node cannot divide by zero.
    init(vw: Double, vh: Double, width: Double, height: Double, stretch: Bool) {
        let w = vw > 0 ? vw : 100
        let h = vh > 0 ? vh : 100
        let sx = width / w
        let sy = height / h
        if stretch {
            (scaleX, scaleY, offsetX, offsetY) = (sx, sy, 0, 0)
        } else {
            let k = min(sx, sy)
            (scaleX, scaleY, offsetX, offsetY) = (k, k, (width - w * k) / 2, (height - h * k) / 2)
        }
    }

    private init(scaleX: Double, scaleY: Double, offsetX: Double, offsetY: Double) {
        (self.scaleX, self.scaleY, self.offsetX, self.offsetY) = (scaleX, scaleY, offsetX, offsetY)
    }

    /// This mapping reflected about the vertical centre line of a width-wide
    /// box: a point that landed at x · scaleX + offsetX lands at width minus
    /// that. core.MirrorCanvasMapping, restated, for a core.CanvasMirrorsRTL
    /// canvas laid out right-to-left. y is untouched, and so is a stroke's
    /// width (a reflection has scale magnitude 1).
    ///
    /// The mapping rather than the GraphicsContext (a scaleBy(x: -1)) or
    /// flipsForRightToLeftLayoutDirection, so it stays in this file where
    /// ios/verify holds it to Go's table, and so a gradient, which is built
    /// from the same viewport, reflects with its shape.
    func mirrored(width: Double) -> GrMobCanvasViewport {
        GrMobCanvasViewport(scaleX: -scaleX, scaleY: scaleY, offsetX: width - offsetX, offsetY: offsetY)
    }
}

/// One drawing call in box points, as the decoder emits it.
enum GrMobCanvasCall: Equatable {
    case move(Double, Double)
    case line(Double, Double)
    case cubic(Double, Double, Double, Double, Double, Double)
    case close
}

/// Replays core's path opcodes (0 move, 1 line, 2 cubic, 3 close — core.PathMove
/// and its siblings) through the mapping, calling emit once per operation. A
/// truncated or unknown operation, or an operand that is not a number, ends the
/// path there, as htmlout's PathData does: one bad shape must not fail the
/// drawing.
func grMobDecodeCanvasPath(_ ops: [Any], _ vp: GrMobCanvasViewport, _ emit: (GrMobCanvasCall) -> Void) {
    func num(_ v: Any) -> Double? {
        if let n = v as? NSNumber { return n.doubleValue }
        return v as? Double
    }
    var i = 0
    while i < ops.count {
        guard let code = num(ops[i]) else { return }
        let operands: Int
        switch code {
        case 0, 1: operands = 2
        case 2: operands = 6
        case 3: operands = 0
        default: return
        }
        if operands > 0 && i + operands >= ops.count { return }
        var a = [Double]()
        a.reserveCapacity(operands)
        for j in 0..<operands {
            guard let v = num(ops[i + 1 + j]) else { return }
            // Even operands are x, odd are y.
            a.append(j % 2 == 0 ? v * vp.scaleX + vp.offsetX : v * vp.scaleY + vp.offsetY)
        }
        switch code {
        case 0: emit(.move(a[0], a[1]))
        case 1: emit(.line(a[0], a[1]))
        case 2: emit(.cubic(a[0], a[1], a[2], a[3], a[4], a[5]))
        default: emit(.close)
        }
        i += 1 + operands
    }
}

/// Where a core.CanvasText is drawn: its left edge in the box, and whether it
/// took its fallback.
struct GrMobCanvasTextPlace: Equatable {
    let left: Double
    let fallback: Bool
}

/// core.CanvasTextPlacement, restated: where a text measured `width` wide
/// goes in a `boxWidth`-wide canvas drawn through vp (already mirrored when
/// `mirrored`). It reads the text's own wire props: "at", "align", "gap" and
/// the fallback keys. internal/canvasfixture's text table holds it to Go's
/// answers (ios/verify's canvas.swift).
///
///   the text at (at, align) inside the box                    → there
///   else at (fallbackAt, fallbackAlign) inside the box and
///   fallbackSpan, when there is one                           → there
///   else                                                      → at "at"
///
/// Under a mirror, start is the text's right-hand end, so the share of the
/// width left of the anchor is reversed and the gap pushes the other way. The
/// verdict is the same either way; only the left edge differs. Everything is
/// in points, which are layout units, so the gap and the half-unit grace need
/// no conversion.
func grMobCanvasTextPlace(_ props: [String: Any], width: Double, boxWidth: Double,
                          viewport vp: GrMobCanvasViewport, mirrored: Bool) -> GrMobCanvasTextPlace {
    func num(_ v: Any?) -> Double? {
        if let n = v as? NSNumber { return n.doubleValue }
        return v as? Double
    }
    func numbers(_ v: Any?) -> [Double]? {
        (v as? [Any])?.compactMap { num($0) }
    }
    let grace = 0.5 // core's canvasTextGrace
    let rawGap = num(props["gap"]) ?? 0
    let gap = rawGap > 0 && rawGap.isFinite ? rawGap : 0

    // The text's [lo, hi] with its anchor at viewBox x.
    func place(_ x: Double, _ align: Any?) -> (Double, Double) {
        var share = 0.0, push = gap
        switch align as? String {
        case "middle": (share, push) = (0.5, 0)
        case "end": (share, push) = (1, -gap)
        default: break
        }
        if mirrored { (share, push) = (1 - share, -push) }
        let lo = x * vp.scaleX + vp.offsetX + push - share * width
        return (lo, lo + width)
    }
    func within(_ lo: Double, _ hi: Double, _ a: Double, _ b: Double) -> Bool {
        lo >= a - grace && hi <= b + grace
    }

    let at = numbers(props["at"]).flatMap { $0.count == 2 ? $0 : nil } ?? [0, 0]
    let (lo, hi) = place(at[0], props["align"])
    guard let fallbackAt = num(props["fallbackAt"]), !within(lo, hi, 0, boxWidth) else {
        return GrMobCanvasTextPlace(left: lo, fallback: false)
    }
    let (flo, fhi) = place(fallbackAt, props["fallbackAlign"])
    var (a, b) = (0.0, boxWidth)
    if let span = numbers(props["fallbackSpan"]), span.count == 2, span[0] != span[1] {
        // Mapped, then ordered: under a mirror scaleX is negative and the
        // span's ends swap sides.
        let s0 = span[0] * vp.scaleX + vp.offsetX, s1 = span[1] * vp.scaleX + vp.offsetX
        a = max(a, min(s0, s1))
        b = min(b, max(s0, s1))
    }
    return within(flo, fhi, a, b)
        ? GrMobCanvasTextPlace(left: flo, fallback: true)
        : GrMobCanvasTextPlace(left: lo, fallback: false)
}
