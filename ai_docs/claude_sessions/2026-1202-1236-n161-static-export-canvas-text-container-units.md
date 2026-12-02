# N-161: a static export draws canvas text at its Size, through container query units on the `<svg>`

Session: `b45039cf-5360-46f6-9922-3d9127959036`
**Date:** 2026-12-02 → 12:36 · **Branch:** master (6568b42 → this commit)

## Ask

The user pasted N-161. A static htmlout export draws `core.CanvasText`
(horizontal bar values since N-024, and every canvas text since N-007) at
the drawing's scale. It has no script to set `--grmob-canvas-ix/-iy`, so
its glyphs stretched with the viewBox, about 2× on a phone-width plot. It
also always drew a bar value past the tip, where the live runtime moves a
value that does not fit inside the bar. The item's own guess was a
container query unit inside a wrapper element, at the cost of changing the
DOM both web targets share. Then `/sw`.

## 1. Probing in headless Chrome 158

A scratch CDP driver (`scratchpad/n161/cdp.mjs`) loaded hand-written pages
at a pinned width and read boxes back.

**No wrapper is needed.**
- The `<svg>` itself can be the size container.
- `--grmob-canvas-ix` set on the `<svg>` as
  `calc(100 / tan(atan2(100cqw, 1px)))` is an unregistered custom property,
  so it inherits as tokens. It is substituted into the `<text>`'s `scale`
  and resolved there, against the `<svg>`.
- A 12px label came out 42.69 × 14, exactly a 12px HTML span.
- Typed division (`calc(100px / 100cqw)`) also works in Chrome 158.
  `tan(atan2())` was kept because every engine has had it since 2023.

**The final forms all held at 390px:**

| Case | Result |
| --- | --- |
| fitted, stated Height | `max(vw/W, vh/H)`; scale 0.4, label centred |
| stretched, Gap 4 | starts at 194, 4px past the tip at 190 |
| mirrored under `rtl` | ends at 186 |
| zero-width box | scale clamps to 1.8e308 and nothing paints |

**The cost was layout.**
- *Shrink-to-fit parents:* size containment makes the `<svg>`'s natural
  size 0 × 0. In shrink-to-fit parents (inline-block, max-content, an auto
  grid track, a table cell, absolute positioning) the canvas collapsed to
  nothing. `contain-intrinsic-size:300px 150px` restores the default object
  size, and the aspect-ratio still gives the height. This was checked at
  2:1, 15:8, 1:1 and 1:2.
- *Flex minimum:* it also makes the `<svg>`'s automatic flex minimum 0.

  | Context | Today | With containment |
  | --- | --- | --- |
  | width-100% canvas beside a label in a 300px Row | overflows at 300 | 240.91 |
  | canvas in a 100px Column with a 30px sibling | 150 tall | 70 tall |

  None of these restored the Row case under size containment:
  `contain-intrinsic-size` at 300 or 9999px, or `min-width:min-content`.
  Chrome's old minimum is the parent's full width (600 in a 600px Row).
- *Why not inline-size:* inline-size containment avoids the Column change,
  but it has no `cqh`. The counter-scale needs `cqh` whenever H is not the
  ratio's, as with a stated Height or a Row's stretch.
- *The real text canvases:* neither is affected. comps.BarChart's plot is a
  grow-1, basis-0, min-width-0 item, and the tutorial's week chart is a
  block with a stated Height.

**The fallback cannot be done in CSS.** Choosing the inside place needs
the label's width, and no CSS unit or query reports it. Only an estimate
could drive a container query, and N-024 removed the estimate.

## 2. The decision

The user was offered three options:

1. Export only (the recommendation): the live page keeps today's layout,
   and the two web targets diverge for a squeezed text canvas.
2. Both web targets: the layouts stay alike, and live text canvases shrink
   when squeezed.
3. Decline the item as a non-goal.

The fallback was declined in options 1 and 2. **They chose 2.**

## 3. What landed

### htmlout (`htmlout/canvas.go`)

- **`CanvasTextContainment(node)`:** returns
  `container-type:size; contain-intrinsic-size:300px 150px` as name/value
  pairs for a canvas holding a `CanvasText`, and nil otherwise. It is
  exported for wasm/verify. Its doc carries the reasoning and every
  measurement above.
- **`canvasTextScaleVars(props)`:** export only. It writes ix and iy as
  container-unit expressions:
  - stretched: `calc(vw / W)` and `calc(vh / H)`;
  - fitted: both are `max(vw / W, vh / H)`;
  - W and H are `tan(atan2(100cq{w,h}, 1px))`;
  - a non-positive side reads as 100, as in `core.CanvasMapping`.
- **`canvasChassis`** now takes the node and appends both for a text
  canvas. The order is the chassis, the mirror's scale, the containment,
  the vars, then the author's style.
- **Docs:** `CanvasTextAttrs`' doc now says where the variables come from
  on each target. It also says why the fallback stays runtime-only: CSS
  cannot measure text.

### Runtime (`wasm/grmob-runtime.js`)

- `CANVAS_TEXT_CONTAINMENT` restates htmlout's pairs as camelCase style
  properties.
- `syncCanvasTextScale` writes them (once, flagged by
  `__grmobTextContained`) before measuring, and clears them with the last
  text. `styleFromGrMob` never assigns either property, so style patches
  leave them standing.
- The runtime's measured ix/iy numbers are unchanged. It never writes the
  expressions, so nothing competes with them.

### core

`CanvasText`'s doc now says the export states the inverse in container
query units. It points at `htmlout.CanvasTextContainment` for the flex
cost. The fallback table's htmlout row adds "CSS cannot measure text". The
API pages were regenerated (`go run ./internal/apidoc/gen`).

## 4. Checked

| Check | Result |
| --- | --- |
| `htmlout` `TestATextCanvasExportsAsASizeContainer` | exact chassis for stretched with a stated Height, fitted, and mirrored; `CanvasTextContainment` pairs; nil without text; non-positive sides. `TestCanvasExport` still pins a textless chassis exactly |
| `canvas_test.mjs` | every canvas case's containment matches `gen.go`'s `Container` (htmlout's pairs, or none); a new test adds a text by `add-child` (containment arrives) and removes it (containment leaves) |
| browser check 26 | details below |
| `wasm/verify/run.sh` | all green, browser pass included (261 overflow views spill nothing with the containment live) |
| `go test ./...` | green |

**Browser check 26** (new; header, tally, `run.sh` and
`checknumbering_test`'s number words updated):
- `gen.go`'s `canvasTextPage` is one tree: a 12px "MMMM" Text, a stretched
  100 × 20 canvas at 60px with a Gap-4 start label at the middle, a fitted
  120 × 64 canvas at 160px with a middle label, and a canvas in an
  absolutely placed Box.
- At 390px, it is read as htmlout's export (served at
  `/export/canvas-text`) and as the runtime's mount.
- On both pages:
  - each label is the reference's size, read through a Range because the
    span is stretched to the column;
  - the start label begins 4px past the box's middle;
  - the middle label is centred;
  - the placed canvas is 300 × 150.
- The canvas boxes must also match between the two pages.

The check was confirmed to fail by measuring the same export with each
half of the fix taken out:

| Export at 390px | Labels | Placed canvas |
| --- | --- | --- |
| this change | 42.69 × 14 | 300 × 150 |
| before (no containment or vars) | 145.97 × 41.97, 106.7 × 36, 128 × 41 | 300 × 150 |
| without `contain-intrinsic-size` | 42.69 × 14 | 0 × 0 |

Seen in Chrome only; not in Safari or Firefox.

## 5. Pitfalls

- **Containment is not free.** It changes the natural size (fixed by
  `contain-intrinsic-size`) and the flex automatic minimum (not fixable).
  Any future use of `container-type` on a laid-out element needs the same
  look.
- **A stretched flex item's box is not its text's width.** The reference
  Text's `<span>` spans the column, so the glyph width comes from a Range.
- **Patch shapes in `canvas_test.mjs`:** `add-child` carries the node in
  `Changes` with the parent as `TargetID`. `remove-child` targets the
  child's own path (`root/0/<slot>`).
- **`go run ./wasm/verify` must run from the module root.** From the
  scratchpad, the package path resolves outside the module.
- **`checknumbering_test`'s number words stop at the current count.** A
  27th check needs "twenty-seven" added too.

## 6. Cleanup

The CDP probes, test pages, transcripts and screenshots stay in the session
scratchpad (`scratchpad/n161/`). Each Chrome profile was removed after its
run. No device or simulator was used.

## Next

Closed: N-161. Declined: None. Raised: None. Deferred: None. Promoted:
None. Moved: None. Updated: None. Full list: `ai_docs/todo/next-list.md`.
(N-161's static-export fallback half was declined inside its Closed entry,
not as a separate item.)
