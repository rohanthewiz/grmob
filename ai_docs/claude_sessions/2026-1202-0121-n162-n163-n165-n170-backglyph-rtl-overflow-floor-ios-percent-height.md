# N-162, N-163, N-165, N-170: an arrow back glyph under RTL, Overflow's zero floor on the natives, iOS's 100% height

Session: `1dae9841-941a-435c-9794-efe296257628`
**Date:** 2026-12-02 01:01 → 01:21 · **Branch:** master (41fbe39 → 440271b, a59acff, d5a730b, this doc)

## Ask

`/work-next-list`, last batch: the remaining Open items, all value low.

## 1. N-162: an arrow BackGlyph points back under RTL (closed)

`comps/app_bar.go`: `backGlyphMirrors` gives the back control
`core.MirrorsRTL()` when its label is one rune from Unicode's arrow and
geometric-shape blocks, leaving out U+2BFE. The exclusion was checked with
Python's `unicodedata.mirrored` against Unicode 15.1: no other character in
those blocks is Bidi_Mirrored. Go's `unicode` package has no Bidi_Mirrored
table, and taking `golang.org/x/text` for one check was not worth a
dependency. "‹", "<", "«", "❮", letters and words are never reflected. This
was the item's second option, chosen over a `BackGlyphMirrors` field,
since a caller who picks an arrow wants it to point back.
`TestAppBarBackGlyphPointsBackUnderRTL` covers each case.

## 2. N-163: a Row floors an Overflow(hidden) child at zero (closed)

- Android: RowChildren's `scrollContainer` is a Scroll or any child whose
  Overflow is not ""/"visible".
- iOS: `GrMobMinContent.flexItemWidth` returns 0 for such a child, and
  `width(of:)` otherwise. The zero applies to the item's own floor only, so
  a Row holding the box still measures its content. New row-axis checks in
  `ios/verify/mincontent.swift` (break-tested), and the Android pin in
  `row_hug_test.go` now names the Overflow read. `core.Overflow`'s doc was
  updated.
- A temporary probe atop 4.41 (reverted): a 220px Row holding "Label" and a
  box with one long word. Hidden: the box ends at the row's edge on the
  emulator, the simulator and headless Chrome (measured 76.4 + 175.6 =
  32 + 220), with the word wrapped inside it on all three. Visible: it
  holds open past the row on all three.

## 3. N-165: iOS's Height("100%") in a Column (closed), and N-170 (raised)

- Cause confirmed. The flex layout measures a child's base with no
  main-axis proposal, and "100%" is `frame(maxHeight: .infinity)`, which
  answers with its content's ideal height.
- Fix: FlexChildren passes a Column child's `Height("100%")` as a
  percentage floor of 1. `percentFloors` resolves it against the definite
  extent and leaves it alone in a ScrollView.
- Before and after on the simulator, the same build with and without the
  Swift change (`git stash` of the one file): an empty 100% box in a
  120 × 60 Box drew nothing before and fills it after. One holding "hi" was
  only as tall as the text before and fills after, so content did not
  protect the 100% case.
- Only "100%". Every other percentage goes through `containerRelativeFrame`,
  a fraction of the nearest container. A `Height("50%")` box drew about half
  the screen tall, both before and after: raised as **N-170** (low).
- 25 UI tests in eight layout classes and ios/verify (Release build
  included) pass.

## 4. Left for the user

- **N-161**: the fix wraps every Canvas `<svg>` in an element in the DOM
  both web targets share, which is a design decision the item names, and
  nobody has hit the bug.

## Memory

Saved `watching-transitions` (animator scale, Chrome playback rate, frames
from screenrecord without ffmpeg, phone browsers on the emulator), and
extended the iOS simulator and TalkBack harness notes (the bundle id,
filled-image frames, Safari via XCUITest, the status-bar scroll trap, the
Accessibility Suite prompt).

## Files

- `comps/app_bar.go`, `comps/app_bar_test.go`
- `android/app/src/main/java/com/grmob/runtime/Renderer.kt`
- `ios/GrMob/Runtime/GrMobMinContent.swift`, `ios/GrMob/Runtime/Renderer.swift`
- `ios/verify/mincontent.swift`, `mobile/verify/row_hug_test.go`
- `core/style_props.go`
- `ai_docs/todo/next-list.md`

## Next

Closed: N-162, N-163, N-165. Declined: None. Raised: N-170. Deferred:
None. Promoted: None. Moved: None. Updated: None. Full list:
`ai_docs/todo/next-list.md`.
