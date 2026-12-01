# N-024: canvas text gets a host-chosen fallback place, and horizontal bar values use it

Session: `fc03ba92-813a-487b-91ec-daee248036f3`
**Date:** 2026-12-01 10:54 · **Branch:** master (ba7198b → one commit with this doc)

## Ask

Work N-024: "`barValueRoom` is still an estimate. Exact needs host measurement
of the plot." A horizontal `comps.BarChart` with `ShowValues` put each value
past its bar's tip, or inside the bar when too little of the plot was left. Go
made that call before layout, guessing the plot at 220 px and each glyph at
0.6 em. A wider screen moved labels inside that had room outside, and a
narrower one cut them at the plot's edge. The 2026-10-10 session had filed the
item as an API decision. The user then ran `/sw`.

## 1. The decision

N-007 (2026-10-03) had since given `core.Canvas` text of its own, which every
live host measures and draws after layout, knowing the canvas's box. That made
an exact answer possible without a general layout-callback primitive. The user
was offered three options:

1. let the host decide, with a fallback place on `CanvasText`;
2. a better estimate, from the window record's width;
3. close the item as a non-goal.

They chose (1), the recommendation. Its cost was stated up front: canvas text
has a fixed size, so on Android the values stop following the system font
size, while the names and ticks beside them still do.

Two departures from the sketch the user picked:

- **The name.** The field is `Fallback` (`CanvasTextFallback`) rather than
  `Else`.
- **The span (`From`/`To`).** Without it, a label wider than both the room past
  its tip and the bar itself could take the inside place in a mixed-sign chart.
  It would then run past the bar's foot onto the plot, in an ink chosen to read
  on the bar. That can be white on white.

## 2. What landed

### core (`core/canvas.go`)

- **`CanvasText.Gap`:** in layout units. It pushes a start text past its X and
  an end text short of it. A middle text ignores it.
- **`CanvasText.Fallback`:** a `*CanvasTextFallback` holding `X`, `Align`,
  `Fill` (`""` keeps the shape's fill), and `From`/`To`. These are an optional
  unordered span the fallback must also lie within.
- **Wire keys:** `gap`, `fallbackAt` (its presence means there is a fallback),
  `fallbackAlign`, `fallbackFill` and `fallbackSpan`. They are flat keys, like
  the gradient keys, so each host reads them as it reads `align`. A NaN or
  infinite gap is dropped. A span whose ends round to one point is not
  written.
- **`CanvasTextPlacement(t, w, boxW, sx, ox, mirrored) (left, fallback)`:** the
  rule, stated once.
  - The first place if the text lies inside the box.
  - Else the fallback, if it lies inside the box and inside the span.
  - Else the first place.

  "Inside" is horizontal only, with 0.5 layout units of grace. Under a mirror,
  the share of the width left of the anchor and the gap's direction both flip.
  The verdict is mirror-invariant, which is documented and tested.

### The hosts

Each host restates `CanvasTextPlacement`:

| Host | Where | Measures | Notes |
| --- | --- | --- | --- |
| web | `canvasTextPlace` in `wasm/grmob-runtime.js` | `<text>.getComputedTextLength()` against the `<svg>`'s `clientWidth` | Decides in the unreflected frame. |
| Android | `canvasTextPlace` in `GrMobCanvasGeometry.kt` | the `TextLayoutResult` already built | Takes `unit` = density, because Compose works in px. Draws via `drawText(layout, color = …)`, so one measurement serves both inks. |
| iOS | `grMobCanvasTextPlace` in `GrMobCanvasGeometry.swift` | `ctx.resolve(text).measure(in:)` | Draws at the left edge with a leading anchor. The fallback ink is a second resolve. The canvas outset now adds the gap. |

**Web details:**
- **Placement pass:** `placeCanvasTexts` runs from `applyCanvasTextScale`. That
  covers mount, every patch batch that reaches the canvas, and every resize. It
  reads every measurement before writing any attribute.
- **Rewrites keep the current place:** `applyCanvasTextAttrs` rewrites a text
  at the place it already holds. Each sync rewrites every text, so a fallen-back
  label would otherwise flip out and back in on every patch.
- **The gap:** a CSS `translate:calc(±G * var(--grmob-canvas-ix, 1) * 1px) 0`,
  in the drawing's own frame. It needs no direction term, unlike a `dx`, whose
  sense the text's direction flips. The reasoning is on
  `htmlout.CanvasTextAttrs`.
- **The fallback's attributes:** they come from
  `htmlout.CanvasTextFallbackProps`, which the runtime restates as
  `canvasTextFallbackProps`.

**htmlout:** a static export writes the first place only, because it has no
script to measure with. See N-161.

### comps.BarChart

`bandValueShapes` replaces both `bandValueLayer` (the Text overlay in a
`ZStack`) and `barValueRoom` with its constants. Each horizontal value is a
canvas text:

- **Anchor:** at the tip, on the bar's centre (`barValueCells`' shares, which is
  `barRects`' arithmetic).
- **Positive bar:** first place is start-aligned past the tip, gap 4. The
  fallback is end-aligned inside the bar in `contrastInk`, spanned zero to tip.
- **Negative bar:** the same with the alignments swapped.
- **Clip:** to the plot's width, extended a plot's height above and below, so a
  label that fits nowhere is cut at the edge rather than running over the
  category names.

`horizontalFrame` lost three parameters it no longer used. Vertical charts
still use the Text overlay, because their headroom is reserved in px and needs
no measurement.

## 3. Checked

### Tests and harnesses

| Check | Result |
| --- | --- |
| `core` | wire keys; placement at three bar lengths; exact fit and grace; the span refusing an over-long inside place; gap direction per alignment; mirror invariance; letterbox offset |
| `internal/canvasfixture` | `TextCases` (13): both verdicts with and without a mirror, mirrored twins agreeing |
| `htmlout` | the gap's signed translate; `CanvasTextFallbackProps` |
| `comps` | the values are CanvasText with the expected props; negative, stacked and missing values; no `ZStack` |
| `wasm/verify` Node | all files green. `canvas_test.mjs` mounts each fixture case, fakes the box and the width, fires the ResizeObserver, and compares with htmlout's attributes. It also checks a fallen-back label moving out on a wider box and staying put across a patch. |
| `android/verify/run.sh` | green, "13 canvas texts are placed as Go places them"; Compose sources compile; lint 0 errors |
| `ios/verify/run.sh` | green, the same 13; view layer and Release build type-check |
| `go test ./...` | green, after the file-count fix below |

### Seen

**Headless Chrome, lesson 4.20** (shots host, probe scripts):

| Phone width | Plot width | `$1.2k` |
| --- | --- | --- |
| 414 px | 194 px | past its tip at 159–187, with the 4 px gap, at a 13 px line |
| 300 px | 80 px | end-aligned inside the bar, in `#000000` |
| back to 414 px | 194 px | out again |

At a 40 px plot, `$450` fits neither place and stays past its tip, cut by the
clip, as the rule says. The screenshots matched.

**Foldable emulator (unfolded) and iPhone 17 Pro simulator, LTR and RTL.** This
was a throwaway app with long, short, negative and grouped charts. It was built
as a scratch Go module that `replace`s this checkout, so nothing untracked
entered the tree.

- Every outside label sat 4 units past its tip.
- Inside labels sat against their ends in the contrast ink.
- Negative bars mirrored the arrangement.
- The narrower iPhone moved "96" and Feb's `$300.00` inside where the foldable
  kept them outside.
- Under RTL the placements mirrored, with the same verdicts.
- Android under Arabic shows "$-900.00" as "900.00-$". That is the RTL text
  direction reordering the string. The `core.Text` tick labels show the same
  thing, so it is not new.

## 4. Pitfalls

- **`delete out.<name>;` is reserved in the runtime.** `totality_test.mjs`
  reads that pattern as `styleFromGrMob` abstaining from a style property. A
  helper that builds a props copy must not name its local `out`.
- **The fake DOM's `style` is a Proxy that stringifies what it is given.** A
  test that needs `setProperty` wraps the style in a Proxy rather than
  assigning onto it.
- **The file-count census counts untracked files.** `sharedparse_test`
  enumerated 789 while `git ls-files` said 788, because the new
  `core/canvas_text_test.go` counted before it was committed. The five
  sentences quoting the count now say 789.
- **`com.grmob.app` didn't come up on the first launch.** `monkey -p
  com.grmob.app` returned while another project's app
  (`com.gonotes.mobile`, also on grmob) stayed in front. `am start -W -n
  com.grmob.app/.MainActivity` brought it up.
- **A scratch module needs a matching `go` line.** Without `go 1.26.8` it
  tried to switch toolchains and failed under `GOPROXY=off`.

## 5. Cleanup

- The AAR and the xcframework were rebuilt from `./examples/tutorial`, and the
  tutorial was reinstalled on the emulator and the simulator.
- The app's per-app locale was reset.
- The emulator was shut down. It was not running before.
- The other project's app on it was left as found.
- The scratch app, `www` build, probes and screenshots stay in the session
  scratchpad.

## Next

Closed: N-024. Declined: None. Raised: N-161. Deferred: None. Promoted: None.
Moved: None. Updated: None. Full list: `ai_docs/todo/next-list.md`.
