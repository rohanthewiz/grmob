# N-098: core.MirrorsRTL, and the disclosure chevron follows the reading direction

Session: `bf69abbe-71c6-4264-a01b-f2485eec8eda`
**Date:** 2026-12-01 11:30 · **Branch:** master (39800cb → one commit with this doc)

## Ask

Work N-098: "The disclosure chevron does not mirror under RTL." A collapsed
"▸" pointed right, against the reading direction, on all three hosts. The
glyph is a plain `core.Text` built by the shared `disclosure` helper, so
Accordion, TreeView, Discussion and the grouping bands all drew it. The item
was filed as an API decision with three options laid out on 2026-10-10. The
user then ran `/sw`.

## 1. The decision

The user was offered:

1. a mirror style prop, `core.MirrorsRTL()`, a paint-time Style field like
   Rotate (the recommendation);
2. swapping "▸" for the bidi-mirrored "›", with no new API but a changed look
   for every disclosure widget;
3. drawing the chevron as a small Canvas with `CanvasMirrorsRTL`, which
   changes the node type four renderers draw.

They chose (1). Two facts decided the shape. `core.Text` takes StyleProps
only, so a Text-mirroring prop had to be a Style field, and a Style field
reaches every node type. And each platform already had a short native way to
mirror: a CSS transform, a Compose layer, and SwiftUI's own modifier.

Three departures from the preview the user picked:

- **Web: inside `transform`, not the `scale` property.** A Canvas's `<svg>` is
  styled by the same pass, and `CanvasMirrorsRTL` already writes `scale`
  there. A total style pass writing `scale` would have erased the canvas's
  reflection on every update-style patch. It would also have needed a
  totality exemption. As a function at the head of Rotate's list
  (`scale(var(--grmob-inline, 1), 1) rotate(Ndeg)`), the list states the
  composition order itself.
- **Compose: a layout node, not `graphicsLayer`.** A graphics layer's block
  cannot read the layout direction. A `MeasureScope` can.
- **`disclosure.ChevronWidth`.** See §3.

## 2. What landed

### core

- **`core.MirrorsRTL()` and `Style.MirrorRTL`** (`core/mirror.go`,
  `core/style.go`). The node is reflected about its own vertical centre when
  the layout is right-to-left, and nothing happens in a left-to-right one.
  - Paint-time like Rotate: the box keeps its size and place, and the touch
    target is reflected with the pixels.
  - Opt-in. It merges one way under UseStyle, like AccessibilityHidden.
  - `omitzero`, so every existing node's wire is unchanged.
  - The doc says what it must not go on: words, Bidi_Mirrored characters
    (`‹ › « »` and brackets, which a second reflection turns back), and
    things that point at the world or at time (play ▶, clocks, check marks).
- **Composition order, the same on every target, outside in:** Translate,
  Spin, the reflection, Rotate. Rotate goes inside so a "▸" turned 90° to
  point down still points down under RTL. Spin goes outside so a spinner
  keeps its direction.
- **On a Canvas**, `core.Canvas` turns the field into the canvas's own
  `mirror` prop and clears it. That reflection also maps taps back into the
  drawing and keeps `CanvasText` readable, and no renderer ever sees two
  reflections of one canvas.
- `style_equal_gen.go` regenerated.

### The renderers

| Target | Where | Mapping |
| --- | --- | --- |
| htmlout | `transformDecl`, `MirrorTransform` in `htmlout/export.go` | `transform: scale(var(--grmob-inline, 1), 1) [rotate(Ndeg)]`; `treeMotion` adds `core.TranslateDirectionCSS` for a mirroring node |
| WASM | `styleFromGrMob`, `MIRROR_TRANSFORM` | the same string, total like the rest; `ensureRule(TRANSLATE_DIRECTION_CSS)` |
| Compose | `MirrorElement` / `MirrorNode` in `GrMobStyle.kt` | `placeWithLayer { scaleX = -1f }` only when `layoutDirection == Rtl`, plain `place` otherwise. The spin moved above the fixed rotation (they commute) so the mirror sits between them. |
| SwiftUI | `grMobBox` in `GrMobStyle.swift` | `.flipsForRightToLeftLayoutDirection(s?.mirrorRTL ?? false)`, always applied, between `grMobRotate` and `GrMobMotion` |

Every GrMob container is a flex or grid container, so a Text's `<span>` is
always a flex item. That is a block box, so a CSS transform applies to it,
as it already did for Rotate.

## 3. The disclosure chevron

`disclosure.view` appends `core.MirrorsRTL()` after the caller's
`ChevronStyle`. The open "▾" is symmetric and reflects onto itself.

TreeView was the one caller that sized the glyph: a 20pt-wide Text so labels
line up across rows. A box reflection carries a start-aligned glyph to the
box's far end. Under RTL the "◂" would have sat 12pt inward, against the
label, so the row would not have been the LTR row's mirror image. On every
host the glyph is start-aligned in that box (SwiftUI's frame alignment
defaults to `.leading` here).

`disclosure` gained **`ChevronWidth`**. When it is set, the glyph (own width,
mirrored) sits in a `core.Box` of that width with `FlexShrink(0)` and
`AlignItemsStart`. The explicit start matters: a Box's cross axis would
otherwise stretch the glyph to the column's width on the web. TreeView moved
its `Width`/`FlexShrink` from `ChevronStyle` to `ChevronWidth:
treeChevronWidth`. The other callers set no width and are unchanged.

## 4. Checked

### Tests and harnesses

| Check | Result |
| --- | --- |
| `core` (`mirror_test.go`) | the prop sets the field on a Text; omitted from the wire unless set; one-way merge; on a Canvas it becomes the `mirror` prop and leaves the field clear |
| `htmlout` | a bare reflection on a Text; reflect-then-turn order with Rotate; the direction rule; an unmirrored export unchanged |
| `comps` | `disclosureShape` gained `chevronMirrors`, so every disclosure is held to it; TreeView's glyph mirrors at its own width inside a 20px start-aligned Box that does not mirror |
| `mobile/verify` (`mirror_test.go`) | both parsers read `MirrorRTL`; Compose order spin < mirror < rotate < background and the Rtl-only layer; SwiftUI order rotate < flip < motion, outside the shadow |
| `wasm/verify` | `MIRROR_TRANSFORM` held to `htmlout.MirrorTransform`; `rotate_test.mjs` covers the list, the rule, dropping the mirror on a live element, and a mirrored canvas keeping its `scale` through a style patch; `MirrorRTL` added to the totality sweep's `FULL_STYLE` |
| `wasm/verify/run.sh` | green, browser pass included. Check 21 now also measures two 100px Texts holding "▸" through a Range: under `dir="rtl"` the plain glyph sits in the right half and the mirrored one in the left; under ltr both in the left. 261 lesson views clean. |
| `android/verify/run.sh`, `lint.sh` | green; lint 0 errors |
| `ios/verify/run.sh` | green; view layer and Release build type-check |
| `go test ./...` | green, after the two fixes in §5 |

### Seen

- **iPhone 17 Pro simulator**, `testTreeViewUnderArabic` (lesson 4.35): "◂"
  on api, src and assets at the outer (right) edge of their column; "▾" on
  the open docs.
- **Foldable emulator**, per-app locale `ar`, lesson 4.35: the same picture.
  A tap on the mirrored "◂" of api opened it (core.md and comps.md
  appeared), so pointer input reaches the row through the layer.

## 5. Pitfalls

- **A new core file needs an apidoc topic.** `internal/apidoc` fails the
  build of the docs until `mirror.go` is listed. It went into "Styling: style
  props" beside `opacity.go`, and `docs/api` was regenerated.
- **The file-count census counted the three new Go files before they were
  tracked**: 792 against the sentences' 789. The five sentences in
  `repowalks_test.go` and `timings_test.go` now say 792.
- **`wasm/verify`'s Node tests need the transcript.** Run alone with
  `node --test`, `canvas_test.mjs`, `chart_test.mjs` and `replay_test.mjs`
  fail on a missing `transcript.json`. `run.sh` generates it first.
- **uiautomator names a TreeView row "api. Expands or collapses the branch"**,
  label and hint joined, so an exact `content-desc="api"` match finds nothing.

## 6. Cleanup

- The xcframework and the AAR were rebuilt from `./examples/tutorial`, and the
  tutorial was reinstalled on the simulator and the emulator.
- The app's per-app locale was reset.
- The emulator was shut down. It was not running before.
- Screenshots and logs stay in the session scratchpad.

## Next

Closed: N-098. Declined: None. Raised: N-162. Deferred: None. Promoted: None.
Moved: None. Updated: None. Full list: `ai_docs/todo/next-list.md`.
