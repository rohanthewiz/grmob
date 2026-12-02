// core.Scale, core.RotateY and core.BackfaceHidden on SwiftUI, checked as
// behaviour: GrMobTurn's matrix against CSS's own formula, and the effect
// rendered with ImageRenderer in both layout directions.
//
// The matrix half is arithmetic, so it could be checked anywhere. The render
// half is why this file exists: two of GrMobTurn's decisions are claims about
// SwiftUI rather than about the arithmetic, and each was found by rendering.
//
//   - SwiftUI runs a GeometryEffect in a right-to-left layout's mirrored
//     space, so a positive angle sends the left edge away there with no code
//     (core.RotateY is leading-relative). An SDK that stopped doing so would
//     turn every RTL card the physical way, and nothing else would notice.
//   - SwiftUI draws a singular projection as the identity, so a face shrunk
//     to exactly nothing drew at full size. GrMobTurn floors the factor at
//     GrMobTurn.vanish; a hidden back and a Scale(0) must both draw nothing.
//
// ImageRenderer needs the main actor and nothing else: no window, no host app,
// so it runs in this command-line harness as it does in a test.
import AppKit
import SwiftUI

/// Every way GrMobTurn differs from CSS or from its own documented rules, one
/// line each.
func checkTurn() -> [String] {
    var problems: [String] = []
    problems += checkTurnMatrix()
    problems += MainActor.assumeIsolated { checkTurnRendering() }
    return problems
}

/// The four corners of a 200 × 100 box under every combination of a few
/// factors and angles, against CSS's perspective(d) rotateY(θ) scale(s) about
/// the centre, worked through by hand: a point (u, v) from the centre lands at
/// (s·u·cos θ, s·v) / (1 + s·u·sin θ / d).
private func checkTurnMatrix() -> [String] {
    var problems: [String] = []
    let size = CGSize(width: 200, height: 100)
    let d = GrMobTurn.perspective
    for s in [1.0, 0.5, 2.0] as [CGFloat] {
        for deg in [0.0, 30.0, -45.0, 80.0, 400.0] as [CGFloat] {
            let m = GrMobTurn(scale: s, degrees: deg, backfaceHidden: false).effectValue(size: size)
            let t = deg * .pi / 180
            for (x, y) in [(0.0, 0.0), (200.0, 0.0), (0.0, 100.0), (200.0, 100.0)] as [(CGFloat, CGFloat)] {
                let u = x - 100, v = y - 50
                let w = 1 + s * u * sin(t) / d
                let want = CGPoint(x: 100 + s * u * cos(t) / w, y: 50 + s * v / w)
                let got = CGPoint(x: x, y: y).applying(m)
                if abs(got.x - want.x) > 1e-6 || abs(got.y - want.y) > 1e-6 {
                    problems.append("scale \(s) turn \(deg)°: corner (\(x), \(y)) lands at "
                        + "\(got), CSS puts it at \(want)")
                }
            }
        }
    }
    return problems
}

/// A card whose leading half is red and trailing half blue, so a rendering
/// says which edge is which in either direction.
private struct TurnCard: View {
    var scale: CGFloat = 1
    var degrees: CGFloat = 0
    var backfaceHidden = false

    var body: some View {
        HStack(spacing: 0) {
            Color.red.frame(width: 100, height: 100)
            Color.blue.frame(width: 100, height: 100)
        }
        .modifier(GrMobTurn(scale: scale, degrees: degrees, backfaceHidden: backfaceHidden))
        .frame(width: 300, height: 200)
        .background(Color.white)
    }
}

/// The painted columns of a rendering: for each column with any non-white
/// pixel, how many there are. Empty when nothing but the white ground drew.
@MainActor private func paintedColumns(_ view: some View) -> [Int]? {
    let renderer = ImageRenderer(content: view)
    renderer.scale = 1
    guard let image = renderer.cgImage else { return nil }
    let rep = NSBitmapImageRep(cgImage: image)
    var columns: [Int] = []
    for x in 0..<rep.pixelsWide {
        var painted = 0
        for y in 0..<rep.pixelsHigh {
            guard let c = rep.colorAt(x: x, y: y)?.usingColorSpace(.deviceRGB) else { continue }
            if c.redComponent < 0.9 || c.greenComponent < 0.9 || c.blueComponent < 0.9 { painted += 1 }
        }
        if painted > 0 { columns.append(painted) }
    }
    return columns
}

@MainActor private func checkTurnRendering() -> [String] {
    var problems: [String] = []

    // 40 degrees, d = 1000, half-width 100: the receding edge is
    // 100 / (1 + sin 40° / 10) ≈ 94 tall and the near one ≈ 107. Which side
    // recedes is the whole question, so compare rather than pin pixels.
    for (direction, recedes) in [(LayoutDirection.leftToRight, "right"),
                                 (LayoutDirection.rightToLeft, "left")] {
        let view = TurnCard(degrees: 40).environment(\.layoutDirection, direction)
        guard let cols = paintedColumns(view), let first = cols.first, let last = cols.last else {
            problems.append("\(direction): a 40° turn drew nothing")
            continue
        }
        let leftRecedes = first < last
        if leftRecedes != (recedes == "left") {
            problems.append("\(direction): a positive turn sent the "
                + "\(leftRecedes ? "left" : "right") edge away (heights \(first), \(last)); "
                + "core.RotateY sends the trailing edge, the \(recedes)")
        }
        if !(90...97).contains(min(first, last)) || !(103...110).contains(max(first, last)) {
            problems.append("\(direction): a 40° turn's edges are \(first) and \(last) tall; "
                + "CSS's perspective(1000px) draws about 94 and 107")
        }
    }

    // Nothing drawn: a hidden back turned away, and a scale of zero. Each is
    // the case SwiftUI's identity fallback for a singular matrix would have
    // drawn at full size.
    for (name, card) in [("a hidden back at 120°", TurnCard(degrees: 120, backfaceHidden: true)),
                         ("a hidden back at -180°", TurnCard(degrees: -180, backfaceHidden: true)),
                         ("Scale(0)", TurnCard(scale: 0))] {
        if let cols = paintedColumns(card), !cols.isEmpty {
            problems.append("\(name) drew \(cols.count) columns; it should draw nothing")
        }
    }
    // And drawn: a hidden back still facing the viewer, and a visible back
    // turned away (mirrored, as CSS draws it).
    for (name, card) in [("a hidden back at 60°", TurnCard(degrees: 60, backfaceHidden: true)),
                         ("a visible back at 120°", TurnCard(degrees: 120))] {
        if (paintedColumns(card) ?? []).isEmpty {
            problems.append("\(name) drew nothing; it faces the viewer or shows its back")
        }
    }
    return problems
}
