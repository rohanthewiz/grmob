# N-164: a box's border is drawn under its content on both natives

Session: `ec6fc52f-ac54-4f5f-8f0f-8038812c0133`
**Date:** 2026-12-01 19:28 · **Branch:** master (3df032b → one commit with this doc)

## Ask

Work N-164 (value low). Both natives painted a box's border over its
children, and CSS paints it under them. Compose's `Modifier.border` draws
after `drawContent()`, and SwiftUI's `grMobBorder` was an `.overlay`. An
opaque child that crossed its parent's border was striped by the line on
device, where a browser draws the child on top. This had been hidden while
every rounded box clipped, and became reachable once N-155 let a child run
past a rounded edge. Mid-session the user asked for `/sess-wrap` at the end.

## 1. The fix has two halves

**The paint order.** CSS paints a box's background, then its border, then
its in-flow children. Both natives now draw the border between the fill and
the content.

**The clip.** While the border was drawn over the content, it hid whatever
a clipping box's content put in the border's ring. So the natives' clip at
the box's *outer* edge drew the same picture as CSS's clip at the *padding*
edge, which is inside the border, with each corner's radius less the
border's width. With the border underneath, a bordered box that clips
(`Overflow` not visible, or the `clipContent` node types: Image, CodeEditor,
TextGrid, MapView) would show its content over the line. So such a box now
also cuts its content at the padding edge. A rounded Image with a border
would otherwise have pushed its square picture corners into the ring's
curve.

A box that clips only for Android's ripple (a tappable rounded box) does
not take the inner clip: CSS clips nothing there. Its content runs over the
border and is cut at the outer edge, which is the documented N-155
divergence.

## 2. The change

**Compose** (`GrMobStyle.kt`):

- `Modifier.borderUnder(width, color, shape)` replaces `m.border(...)`.
  - It uses `drawWithCache` with `onDrawBehind`, filling the ring: the
    outline minus `insetOutline(outer, w)`, combined with
    `Path.combine(Difference, …)`.
  - A border as wide as half the box or more fills the whole outline.
  - A Generic outline, which no GrMob shape produces, is stroked at twice
    the width inside a clip to itself.
- `insetOutline(outline, inset)`: the rect inset on every side, with each
  `CornerRadius` axis reduced by the inset and floored at 0. It returns
  null when nothing is left.
- `PaddingEdgeShape(outer, inset)`: a Shape that is `insetOutline` of the
  outer outline. Its `equals`/`hashCode` let `Modifier.clip` skip layer
  updates.
- In `boxModifier`, after `m.then(gestures)` and before the padding:
  `if (borderInset > 0f && ((shape != null && cssClips(overflow,
  clipContent)) || overflow == "hidden")) m = m.clip(PaddingEdgeShape(…))`.
  - After the gestures, so the ripple still covers the whole box, border
    included, bounded by the outer clip.
  - The outer clip is unchanged.
- `cssClips(overflow, clipContent)` split out of `clipsToShape`, which is
  now `cssClips(…) || gestures !== Modifier`.
- The `foundation.border` import was dropped, and the new geometry and draw
  imports added.

**SwiftUI** (`GrMobStyle.swift`):

- `GrMobBorderUnder(shape:color:width:clip:)` is a ViewModifier.
  - It puts `strokeBorder` on the content as a `.background`.
  - When the box clips, it first applies
    `.clipShape(GrMobPaddingEdge(outline: clip, inset: width))`.
  - A box with no border passes through untouched.
- Placed after `grMobGrow` and before `GrMobFill`, so from the bottom up the
  layers are fill, border, content. The `.grMobBorder(...)` line is gone from
  the chain, so the chain gains one concrete layer and loses one opaque
  layer: the same height for SILGen.
- `GrMobPaddingEdge: Shape` builds the inner path explicitly:
  - `rect.insetBy(dx: inset, dy: inset)`, and an empty `Path()` when the
    inset passes the middle.
  - An `UnevenRoundedRectangle` with each radius `max(0, r - inset)` and the
    outline's `style`.
  - `layoutDirectionBehavior` is forwarded from the outline, so the RTL
    corner swap grMobShape makes still holds.
  - `animatableData` covers the radii and the inset.
- `grMobClip(clip)` (the outer clip) stays where it was.
- `grMobBorder` stays for `GrMobButtonStyle`. Its doc now says that only
  the Button uses it and why that is safe: the label sits inside the
  padding.

**Docs and comments:**

- `docs/platforms/native.md`: a new section, "A border is drawn under the
  content", with a target table.
- The stale "overlay" and "Modifier.border" wording was corrected in:
  - `contentInsets`
  - `grMobClipsToShape`'s table
  - `Renderer.kt`'s Button border note
  - `htmlout/export.go` and `htmlout/tag.go`
- `GrMobMinContent.swift`: the "a border — not added" bullet had been stale
  since `e06a4a2` (2026-09-13). `outerInsets` adds `2 * s.borderInset`.
  The bullet now says so.

## 3. Seen

Probe screen (`examples/zzborderprobe`, deleted). It was built for the
emulator (GrMob_Foldable, unfolded 1768×2208), the iPhone 17 Pro simulator,
and headless Chrome through an htmlout export.

| case | expected | Android | iOS | Chrome |
|---|---|---|---|---|
| A: bar translated past a 4px-bordered rounded box | bar over the border | ✓ | ✓ | ✓ |
| B: A + `Overflow("hidden")` | cut inside the border, ring intact | ✓ | ✓ | ✓ |
| C: A + `OnClick` | Android: over the border, cut at the outer edge; others run past | ✓ | ✓ | ✓ |
| D: square box, border, hidden | cut inside the border | ✓ | ✓ | ✓ |
| E: filling child, 6px border, r24, hidden | corners cut at the inner curve | ✓ | see below | ✓ |
| F: E without the clip | square child corners over the ring | ✓ | see below | ✓ |
| G: plain bordered card | unchanged | ✓ | ✓ | ✓ |
| I/J: E/F with a px-sized child | as E/F | — | ✓ | — |

- On iOS, E and F's children were sized `Width/Height("100%")` and drew
  nothing. A control box (H) with the same child and no border drew nothing
  too, so the border is not the cause. With px sizes (I and J), iOS matches
  the web exactly. This became **N-165**.
- Android's box C showed a grey tint. A uiautomator dump showed it had
  `focused="true"`: it is the first clickable, and the tint is Compose's
  focus state layer. That layer, like the ripple, is now drawn over the
  border as well.
- **Builds:** `compileDebugKotlin` clean. `swiftc -typecheck` clean. iOS
  Debug and **Release** succeeded (simulator, `CODE_SIGNING_ALLOWED=NO`), so
  the box chain change did not bring back the SILGen crash.
- Lesson 8.2's Repair button (the item's named case) was not re-viewed. Its
  fill is transparent, so the line shows through on every target either way.

## 4. Guard

`mobile/verify/border_under_test.go`:

- `TestComposeDrawsTheBorderUnderTheContent`:
  - refuses `.border(` in boxModifier;
  - pins the order fill → borderUnder → gestures → PaddingEdgeShape clip →
    padding;
  - pins the clip condition, with literals, through `valuesOf`;
  - checks that `borderUnder` uses `onDrawBehind`, never
    `onDrawWithContent` or `drawContent()`;
  - checks `insetOutline`'s floored radius arithmetic, and that
    `PaddingEdgeShape` goes through it.
- `TestSwiftUIDrawsTheBorderUnderTheContent`:
  - refuses `.grMobBorder(` in GrMobStyle.swift;
  - pins `grMobGrow` < `GrMobBorderUnder` < `GrMobFill`;
  - checks that the struct has no `overlay`, has the stroke in two
    background arms, and has the `GrMobPaddingEdge` clip;
  - checks `GrMobPaddingEdge`'s four `max(0, r.… - inset)` and its
    direction behaviour.
- A local `between()` helper. `codeOf` stops at the first nested
  declaration (insetOutline's `less`, PaddingEdgeShape's `createOutline`).
- **Break-tested:** four mutations (`onDrawWithContent`, the unfloored
  radius, an overlay arm, and `.clipShape(clip)`) gave six failures. The files were
  restored and re-run green.
- Moved anchors:
  - `corner_clip_test.go` pins `m.borderUnder(… RectangleShape)`,
    `clipsToShape` reading `cssClips(…)`, `cssClips` reading the Overflow
    and `clipContent`, and `.modifier(GrMobBorderUnder(…`.
  - `rotate_test.go` anchors on `m = m.borderUnder(borderWidth.dp`.
  - `codeOf` blanks string literals, so `overflow != "visible"` cannot be
    pinned through it.

## 5. Housekeeping

- `wasm/verify`'s five quoted tracked-Go-file counts went from 793 to 794,
  for the new test file. It was staged `git add -N` so the count check saw
  it before the commit.
- `go test ./...` passes.
- **Temporary files, all deleted:** `examples/zzborderprobe` (`app.go` and
  `zz_export_test.go`).
- **Devices left as found:** the tutorial was rebuilt and reinstalled on
  the emulator (lastUpdateTime 2026-12-01 19:27:46) and on the simulator.
- `sips -c` again cropped around the centre. `sips -Z` on the whole shot is
  the reliable view.
- A `simctl io screenshot` taken right after `simctl launch` caught the
  launch animation (a blank white card). Take it again a moment later.

## Next

Closed: N-164. Declined: None. Raised: N-165. Deferred: None.
Promoted: None. Moved: None. Updated: None.
Full list: `ai_docs/todo/next-list.md`.
