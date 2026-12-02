# N-155: a rounded box clips nothing; the natives follow CSS

Session: `0a6da56a-4383-4775-8875-7c9f340179f1`
**Date:** 2026-12-01 19:10 · **Branch:** master (b2de993 → one commit with this doc)

## Ask

Work N-155 (value low, API decision). Both natives clipped a rounded box's
content to its shape, and CSS's `border-radius` clips nothing. After N-154,
lesson 8.2's "Repair (set B = A)" runs past its Row at 360dp. Android cut it
at the demo panel's 12dp corner, where a browser draws it whole. The item
asked which target moves. The user then ran `/sw`.

## 1. The decision (the user's)

Investigated first, then asked with three options:

- **Natives follow CSS** (recommended, chosen). A radius rounds a box's own
  paint. `Overflow("hidden")` asks for the clip everywhere. React Native
  uses this rule, and `comps.Gallery` already wrote it that way.
- **Web follows the natives.** `overflow: clip` on every rounded box. Turned
  down: it cuts children's focus rings, shadows, and in-flow dropdowns
  inside a rounded panel, and BorderRadius stops meaning what CSS means.
- **Keep it and record it.**

N-098, the last API-decision item, was also settled by the user choosing,
so this one was asked rather than decided.

What the investigation found before asking:

| | web | Compose (before) | SwiftUI (before) |
|---|---|---|---|
| rounded box | no clip | `m.clip(shape)` | `clipShape(shape)` |
| square + `Overflow("hidden")` | clip | `clipToBounds()` | square `clipShape` |
| any box with `Shadow` | no clip | **clip** | no clip |

- `Modifier.shadow`'s `clip` defaults to `elevation > 0`. This was confirmed
  by disassembling `ShadowKt` in `ui` 1.10.0: `Dp.compareTo … ifle`. So
  Android also cut every shadowed box, square ones included. That is a
  second divergence, on this target alone.
- Images on both natives get their rounded corners from the box clip. CSS
  also cuts a replaced element's picture to its corners, so Image must keep
  clipping.
- Compose bounds a ripple by the node's clip and nothing else. A tappable
  rounded box without the clip would ripple in a square.

## 2. The rule

A box cuts its content to its shape when:

- its `Overflow` is not empty and not `visible` (hidden, scroll and auto all
  clip in CSS);
- its node type is one a browser cuts whatever its Overflow (`clipContent`
  on Android, `clipsContent` on iOS):
  - Image: a replaced element.
  - CodeEditor: both DOM targets write `overflow:auto` on it.
  - TextGrid: both DOM targets write `overflow-x:auto`.
  - MapView on iOS: leaflet.css hides its container's overflow. Android's
    `mapClip` already clipped it.
- **Android only:** it takes a tap or long-press. The ripple is drawn by the
  clickable over everything inside it, so no clip can take in the ripple
  and leave out the content. This is the one divergence left on purpose.

A square box clips only for `Overflow("hidden")`, as before. `"scroll"` and
`"auto"` on a square box still clip nothing on device: the natives scroll
through `core.Scroll` and `core.List`, not through Overflow.

## 3. The change

**Compose** (`GrMobStyle.kt`):

- `boxModifier(extra, gestures, clipContent = false)`.
- `clipsToShape(overflow, clipContent, gestures)` is the one decision. It
  identity-checks `gestures !== Modifier`, because gestureModifier returns
  the companion object for a node with no handlers or a disabled one.
- `m.background(it, shape ?: RectangleShape)`.
- `clip = false` on both shadow calls and on the API < 28 `graphicsLayer`.
- Image, TextGrid (`Renderer.kt`) and CodeEditor pass `clipContent = true`.

**SwiftUI** (`GrMobStyle.swift`):

- Two shapes. `shape` is the outline: the fill and border are drawn in it.
  `clip` is non-nil only when `grMobClipsToShape(s, clipsContent:)` says
  the box clips. It is then built by `grMobShape(s, clips: overflow ==
  "hidden")`, which reuses that function's existing contract.
- `.modifier(GrMobFill(color:shape:))` replaces
  `.background(s?.background ?? .clear)`. It is a ViewModifier, so its
  if/else does not add a conditional layer to the box chain's type (the
  Release-build SILGen crash GrMobBoxModifier exists for).
- `grMobBox(…, clipsContent:)`. Image and TextGrid (`Renderer.swift`),
  CodeEditor and MapView pass it.
- Moved a doc paragraph that had come loose above `GrMobCorners` into
  `grMobShape`'s doc.

**Go and docs:**

- `comps.SearchableSelect`'s list gained `Overflow("hidden")`. Its rows run
  to its edges (`Padding(0)`), so a selected first or last row's Surface
  tint showed square corners past the list's in a browser, and would have
  on device. This is safe for two reasons. The web's active-option ring is
  drawn inset (`outlineOffset -2px`), and the rows are not tab stops. The
  only layout effect is a zero automatic minimum height, and the widget's
  Column states no height.
- New doc comments on `core.BorderRadius` (with a full-bleed-image Card
  example) and `core.Overflow`, and a line on `CornerRadii`.
- The `Overflow` doc says only the web zeroes the flex minimum for a
  non-visible box, with iOS doing so only for a height in a column. That
  became N-163.
- `docs/platforms/native.md`: a new "A rounded box clips nothing" section,
  with a target table and the three differences left. The N-154 paragraph
  was corrected. API pages regenerated (`go run ./internal/apidoc/gen`).

## 4. Found on the device: `background(_:in:)` sets the container shape

The first `GrMobFill` drew the rounded arm with
`content.background(color, in: shape)`. On the simulator probe, a square
bar translated past a rounded box came out as a **pill**, and a square dark
child filling a rounded box had **round corners**. That overload also makes
the shape the container shape of the box's content. The children's plain
`background(color)` (the ShapeStyle overload) fills the container shape when
one is set.

The rounded arm is now a shape view, `content.background { shape.fill(color)
}`. The square arm is unchanged (`background(_:)`, which extends under the
safe area as before). The census test now refuses `in: shape` inside
`GrMobFill`.

## 5. Seen

**Lesson 8.2 on GrMob_Foldable**, at 360dp (`wm size 945x2208`, reset after):

| | before | after |
|---|---|---|
| LTR | cut at the panel's right edge, x≈858 | drawn whole past it |
| Arabic (per-app locale, cleared after) | cut at the panel's left edge, x≈86 | runs left past the edge, whole |

The panel's border line crosses the button. Its fill is transparent, so a
browser shows the line too.

**Other emulator checks:**

- Lesson 2.2's tappable Card, mid-press (`input motionevent DOWN`): the
  ripple fills the rounded shape, corners round, and the shadow is intact.
- Lesson 4.17 (not 4.18, which is Drawers): typed "an", picked Canada, then
  deleted one letter. The list reopened with Canada selected; the tint is
  cut to the list's curve. Zoomed on a corner: no square nub.

**Probe screen** (`examples/zzclipprobe`, deleted), on the emulator, the
iPhone 17 Pro simulator and headless Chrome (htmlout export):

| case | expected | result |
|---|---|---|
| A: bar translated past a rounded box | runs past | all three |
| B: the same with `Overflow("hidden")` | cut at the curve | all three |
| C: bar past a square box with `Shadow(4)` | runs past | all three (Android cut it before) |
| D: rounded Image | round | all three |
| E: rounded box with `OnClick` | Android cuts, others run past | as expected |
| F: dark child filling a rounded box, `Padding(0)` | square corners show | all three, after the `GrMobFill` fix |

- The first probe used a 260px child in a 200px box. Compose narrows a child
  that is too wide to fit, so it never overflowed there; Translate moves the
  paint without changing layout.
- In case A on both natives, the grey border is drawn over the bar. Chrome
  draws the bar over the border. That became N-164.

**Builds:** iOS Debug and **Release** built (simulator, `CODE_SIGNING_ALLOWED
NO`) after both versions of `GrMobFill`. The Kotlin compile is clean.
`swiftc -typecheck` is clean.

**iOS lesson 8.2 itself was not viewed.** simctl cannot scroll, and at 402pt
the button may not overflow. The probe covered iOS's behaviour.

The contents screen on iOS looks right after the fix: rounded cards with
shadows and the progress track.

## 6. Guard

`mobile/verify/corner_clip_test.go`:

- `TestTheWebClipsARoundedBoxOnlyWhenAsked` renders through htmlout. It
  checks for `overflow:` (the page's body writes `overflow-wrap`).
- `TestComposeClipsARoundedBoxOnlyWhenItShould` pins the clip decision, the
  shaped fill and border, the three `clip = false` spellings,
  `clipsToShape`'s inputs and the three `clipContent = true` call sites.
- `TestSwiftUIClipsARoundedBoxOnlyWhenItShould` pins the two shapes,
  `GrMobFill`, `.grMobClip(clip)`, the shape-view fill (refusing `in:
  shape`), and `clipsContent: true` in Renderer.swift (exactly 2),
  GrMobCodeEditor.swift and GrMobMapView.swift.

Break-tested by restoring the old spellings (`if (shape != null)`, the
unshaped shadow, `.grMobClip(shape)`, `background(color, in: shape)`): each
fails.

Six census anchors moved to the new spellings: mirror, rotate ×2, opacity
×2, maxwidth and codeeditor. A struct's `codeOf` cut stops at its first
member, so the Swift pins use `codeIn`, or anchor on `if let shape, let
color {`.

## 7. Housekeeping

- `wasm/verify`'s five quoted tracked-Go-file counts went from 792 to 793,
  for the new test file, as its sharedparse arm asks.
- **Temporary files, all deleted:**
  - `examples/tutorial/zz_n155_clipscan_test.go`: a scan of every lesson's
    first render for rounded boxes with less inset than ~0.3 of their radius
    and a painting descendant. 5 hits, all false positives: ProgressBar
    fills and Spinner's dot carry their own radius, and one Button's fill was
    transparent.
  - `zz_n155_find_test.go`.
  - `examples/zzclipprobe`.
- **Devices left as found:**
  - Emulator: `wm size reset`, app locales cleared, the tutorial rebuilt and
    reinstalled.
  - Simulator: the tutorial rebuilt and reinstalled, with an incremental
    rebuild after a one-second break-test mutation in case xcodebuild read
    it.
- `adb shell monkey -p com.grmob.app` launched `com.gonotes.mobile` instead.
  That app's activity class is also `com.grmob.app.MainActivity`. Use
  `am start -n com.grmob.app/com.grmob.app.MainActivity`.
- `sips -c H W --cropOffset` crops around the centre on this machine; use
  `sips -Z` on the whole shot instead.
- `go test ./...` passes.

## Next

Closed: N-155. Declined: None. Raised: N-163, N-164. Deferred: None.
Promoted: None. Moved: None. Updated: None.
Full list: `ai_docs/todo/next-list.md`.
