# /work-next-list, last batch: N-176 closed, N-153 narrowed, N-139 P6b landed

Session: `2cab1c94-519c-4541-a7db-fff5983732fe`
**Date:** 2026-12-02 → 14:25 · **Branch:** master (7b86257 → this commit)

## Ask

The rest of the `/work-next-list` run (triage in
`2026-1202-1346-n066-n174-n002-numberpad-corner-swiftui-fold-talkback-compose`,
second batch in `2026-1202-1410-n139-p6a-n173-n170-create-path-styles-key-replace-ios-percent-height`).

## 1. N-176: a labelled container is a traversal group on Compose (`04a4446`)

uiautomator had already shown the Rating group and star 1 sharing the
top-left corner (123,406). Adding `isTraversalGroup = true` for a labelled
node in boxModifier's semantics (GrMobStyle.kt) fixed the order. TalkBack
next-item on 4.15 now reads "0 of 5, Your rating", then "1 of 5" … "5 of 5".
Walks of 4.13 and 4.17 matched this session's earlier ones line for line,
and 4.37's grid was unchanged. Pinned by
`TestALabelledContainerIsATraversalGroupOnCompose`. mobile/verify and
android/verify passed. Closed.

**Slip, again:** each new Go test file moves the tracked-file count that
wasm/verify's walk-timing prose quotes. `1e515c6` (N-170's pin) and
`04a4446` left `go test ./wasm/verify` red until `b71138f` set it to 804.
From then on the full `go test ./...` ran before every push.

## 2. N-153: only Food is dropped in row 2 (`b3caf84`)

Row 2's Category, picked to Travel with TalkBack off, reads "Category, row
2, Travel" in place. So Home and Travel are read and only Food is dropped,
while row 4's Food is read. The grid's options are Home, Food and Travel
(no Fun). It is still skipped after N-176's traversal groups. Next is the
AccessibilityNodeInfo logging the item names.

## 3. N-139 P6b: one ancestor climb for five passes (`9867116`)

`touchedAncestry(touched)` climbs once and stops at the first element
already met, listing elements in first-discovery order, the order each pass
acted in. Tab views, overlays, end reached, start reached and maps take that
list. Composites keep their own walk, because they also descend from each
touched element, interleaved with the climb. Nothing between the passes
reparents an element, so one list computed before the first pass serves
them all.

Chrome 158 (a synthetic 4,180-element tree, every element touched): the
same 1,651 elements acted on in the same order; 20.0 → 1.5 ms of walking
per batch. Pinned by `TestTheAncestorPassesShareOneClimb`. P6a's pin moved
with it into `wasm/verify/batchcost_test.go` (renamed, so the file count
holds). `overlay_test.go`'s anchor follows the new call. run.sh, browser
checks included, and `go test ./...` passed. P6 is done; P8b (a decision)
and P9 (iOS) remain in N-139.

## Not reached

N-005 (the iOS chord gate behind a modal and inside a shut Drawer panel)
is doable on the simulator: XCUITest's `typeKey` reaches SwiftUI
keyboardShortcuts. But no lesson declares a chord in either place, and the
probe app has no Go runtime to observe a press. It needs a `grmob new`
scratch app with both arrangements and a throwaway XCUITest.

## Next

Closed: N-176. Declined: None. Raised: None. Deferred: None. Promoted: None.
Moved: None. Updated: N-153, N-139. Full list: `ai_docs/todo/next-list.md`.
