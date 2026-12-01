package com.grmob.runtime

/*
 * The arithmetic half of core.Canvas on Android: how a viewBox maps onto the
 * canvas's measured box, and how core's flat path opcodes decode into drawing
 * calls. Everything that can be wrong without a pixel being drawn lives here.
 *
 * This file imports nothing, like GrMobSelectMenu.kt and GrMobProgress.kt, so
 * android/verify can compile it with the bare Kotlin compiler and run it on a
 * JVM against cases Go generates. GrMobCanvas.kt is the Compose half, which
 * only forwards these calls to androidx.compose.ui.graphics.Path.
 */

/**
 * A viewBox-to-box mapping: a point (x, y) in viewBox units lands at
 * (x · scaleX + offsetX, y · scaleY + offsetY) in pixels.
 */
data class CanvasViewport(
    val scaleX: Double,
    val scaleY: Double,
    val offsetX: Double,
    val offsetY: Double,
)

/**
 * The mapping for a vw × vh viewBox drawn into a width × height box.
 *
 *   stretch  each axis on its own: SVG preserveAspectRatio="none"
 *   fit      one factor, the smaller, with the slack split evenly on the axis
 *            that has it: SVG "xMidYMid meet"
 *
 * A non-positive viewBox side is treated as 100, which is what core.Canvas
 * writes for one, so a hand-assembled node cannot divide by zero.
 */
fun canvasViewport(vw: Double, vh: Double, width: Double, height: Double, stretch: Boolean): CanvasViewport {
    val w = if (vw > 0) vw else 100.0
    val h = if (vh > 0) vh else 100.0
    val sx = width / w
    val sy = height / h
    if (stretch) return CanvasViewport(sx, sy, 0.0, 0.0)
    val k = minOf(sx, sy)
    return CanvasViewport(k, k, (width - w * k) / 2, (height - h * k) / 2)
}

/**
 * This mapping reflected about the vertical centre line of a width-wide box:
 * a point that landed at x · scaleX + offsetX lands at width minus that. It is
 * core.MirrorCanvasMapping, restated, and applies to a core.CanvasMirrorsRTL
 * canvas laid out right-to-left. y is untouched, and so is a stroke's width
 * (a reflection has scale magnitude 1).
 *
 * Mirroring the mapping rather than the DrawScope (a scale(-1, 1)) keeps it
 * in this file, where android/verify can hold it to Go's table, and keeps a
 * gradient's shader in step: canvasGradientBrush builds its matrix from the
 * same viewport.
 */
fun CanvasViewport.mirrored(width: Double): CanvasViewport =
    copy(scaleX = -scaleX, offsetX = width - offsetX)

/** The four drawing calls every platform's path API has. */
interface CanvasPathSink {
    fun moveTo(x: Double, y: Double)
    fun lineTo(x: Double, y: Double)
    fun cubicTo(x1: Double, y1: Double, x2: Double, y2: Double, x: Double, y: Double)
    fun close()
}

/**
 * Replays core's path opcodes (0 move, 1 line, 2 cubic, 3 close — core.PathMove
 * and its siblings) into sink, mapped through vp. A truncated or unknown
 * operation ends the path there, as htmlout's PathData does: one bad shape must
 * not fail the drawing.
 *
 * ops is whatever JSON decoding produced, so its elements are Numbers of any
 * width; anything else ends the path too.
 */
fun decodeCanvasPath(ops: List<*>, vp: CanvasViewport, sink: CanvasPathSink) {
    fun x(v: Any?) = (v as Number).toDouble() * vp.scaleX + vp.offsetX
    fun y(v: Any?) = (v as Number).toDouble() * vp.scaleY + vp.offsetY
    var i = 0
    while (i < ops.size) {
        val op = (ops[i] as? Number)?.toInt() ?: return
        val operands = when (op) {
            0, 1 -> 2
            2 -> 6
            3 -> 0
            else -> return
        }
        if (i + operands >= ops.size && operands > 0) return
        for (j in 1..operands) if (ops[i + j] !is Number) return
        when (op) {
            0 -> sink.moveTo(x(ops[i + 1]), y(ops[i + 2]))
            1 -> sink.lineTo(x(ops[i + 1]), y(ops[i + 2]))
            2 -> sink.cubicTo(
                x(ops[i + 1]), y(ops[i + 2]),
                x(ops[i + 3]), y(ops[i + 4]),
                x(ops[i + 5]), y(ops[i + 6]),
            )
            3 -> sink.close()
        }
        i += 1 + operands
    }
}

/** Where a core.CanvasText is drawn: its left edge in the box, and whether it took its fallback. */
data class CanvasTextPlace(val left: Double, val fallback: Boolean)

/**
 * core.CanvasTextPlacement, restated: where a text measured `width` wide goes
 * in a `boxWidth`-wide canvas drawn through vp (already mirrored when
 * `reflected`). It reads the text's own wire props: "at", "align", "gap" and
 * the fallback keys. internal/canvasfixture's text table holds it to Go's
 * answers (android/verify).
 *
 *   the text at (at, align) inside the box                    → there
 *   else at (fallbackAt, fallbackAlign) inside the box and
 *   fallbackSpan, when there is one                           → there
 *   else                                                      → at "at"
 *
 * Under a reflection, start is the text's right-hand end, so the share of the
 * width left of the anchor is reversed and the gap pushes the other way. The
 * verdict is the same either way; only the left edge differs.
 *
 * `unit` is the pixels in one layout unit (the density). Go states the gap
 * and the half-unit grace in layout units, and the box, the viewport and the
 * measurement here are in pixels. The fixture runs at 1.
 */
fun canvasTextPlace(
    props: Map<String, Any?>, width: Double, boxWidth: Double,
    vp: CanvasViewport, reflected: Boolean, unit: Double = 1.0,
): CanvasTextPlace {
    val grace = 0.5 * unit // core's canvasTextGrace
    val rawGap = (props["gap"] as? Number)?.toDouble() ?: 0.0
    val gap = if (rawGap > 0 && rawGap.isFinite()) rawGap * unit else 0.0

    // The text's [lo, hi] with its anchor at viewBox x.
    fun place(x: Double, align: Any?): Pair<Double, Double> {
        var share = 0.0
        var push = gap
        when (align) {
            "middle" -> { share = 0.5; push = 0.0 }
            "end" -> { share = 1.0; push = -gap }
        }
        if (reflected) { share = 1 - share; push = -push }
        val lo = x * vp.scaleX + vp.offsetX + push - share * width
        return lo to lo + width
    }
    fun within(lo: Double, hi: Double, a: Double, b: Double) = lo >= a - grace && hi <= b + grace
    fun numbers(v: Any?): List<Double>? = (v as? List<*>)?.mapNotNull { (it as? Number)?.toDouble() }

    val at = numbers(props["at"])?.takeIf { it.size == 2 } ?: listOf(0.0, 0.0)
    val (lo, hi) = place(at[0], props["align"])
    val fallbackAt = (props["fallbackAt"] as? Number)?.toDouble()
    if (fallbackAt == null || within(lo, hi, 0.0, boxWidth)) return CanvasTextPlace(lo, false)
    val (flo, fhi) = place(fallbackAt, props["fallbackAlign"])
    var a = 0.0
    var b = boxWidth
    val span = numbers(props["fallbackSpan"])
    if (span != null && span.size == 2 && span[0] != span[1]) {
        // Mapped, then ordered: under a reflection scaleX is negative and the
        // span's ends swap sides.
        val s0 = span[0] * vp.scaleX + vp.offsetX
        val s1 = span[1] * vp.scaleX + vp.offsetX
        a = maxOf(a, minOf(s0, s1))
        b = minOf(b, maxOf(s0, s1))
    }
    return if (within(flo, fhi, a, b)) CanvasTextPlace(flo, true) else CanvasTextPlace(lo, false)
}
