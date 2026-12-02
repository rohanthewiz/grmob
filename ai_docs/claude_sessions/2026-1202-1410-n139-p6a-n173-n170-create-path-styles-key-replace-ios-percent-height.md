# /work-next-list, second batch: N-139 P6a, N-173, N-170

Session: `2cab1c94-519c-4541-a7db-fff5983732fe`
**Date:** 2026-12-02 → 14:10 · **Branch:** master (b98df1b → this commit)

## Ask

The rest of the `/work-next-list` run begun in
`2026-1202-1346-n066-n174-n002-numberpad-corner-swiftui-fold-talkback-compose`
(triage is there). This batch took the low-value code items, lowest ID first.

## 1. N-139 P6a: a new element gets only its style's non-empty values (`069f8fb`, `f4cc48e`)

The item's warning (an empty `overflowX` after a non-empty `overflow` on the
total path) turned out to be stale. `overflowX`/`overflowY` are only written
by the TextGrid and Modal branches, always with a non-empty fallback. And
dom.mjs *does* model shorthands (`cssstyle.mjs`).

Proof, before landing:

- A temporary test in `examples/tutorial` (deleted) dumped every lesson's
  tree (`route(id)` then `Manager().RenderInitial()`). An instrumented copy
  of the runtime (`load.mjs` pointed at it) logged each `applyStyle`'s css
  entries in order. Over 87 lessons and 2 scenarios that came to 9,771
  calls and 52 distinct keys. No empty longhand followed a non-empty
  shorthand, and no empty shorthand followed a non-empty longhand.
- The keys `styleFromGrMob` can write are those 52 plus `overflowX`. The
  only shorthand family among them is overflow's.
- Headless Chrome 158 (`--dump-dom`): the 585 distinct styles gave the same
  `cssText` on fresh elements both ways. Inlined (a `file://` page, no
  virtual-time budget, since that freezes `performance.now`): 5.9 µs per
  element assigned in full, 2.0 µs skipping.

Landed: `applyStyle(el, style, nodeType, created = false)`. `createElement`
passes `true`, and then only non-empty values are assigned. Updates stay
total. `TestTheCreatePathSkipsOnlyEmptiesThatRemoveNothing` (wasm/verify)
reads `styleFromGrMob`'s keys against a shorthand table. It fails if an
`overflowX` loses its fallback, or if a new shorthand/longhand pair (a
`flex` key) appears.

Fifteen Node assertions of "no declaration" on a new node failed. dom.mjs
answers `undefined` for an unwritten property, on purpose, where a browser
answers "". They now read through `asRead()` (load.mjs, `?? ""`).

**Slip:** `wasm/verify/run.sh` ran only the Node and browser suites, so it
passed, and I pushed `069f8fb` with `go test ./wasm/verify` red. Two
source pins quoted the old `applyStyle(...)` call, and the prose quoted 801
tracked Go files where the new test made 802. Fixed in `f4cc48e`. Run
`go test ./...` as well as the run.sh scripts.

## 2. N-173: a key gained or lost in place is a replace (`5b56d1b`)

`diff`'s key check is now `old.Key != new.Key` (React's rule), so the
replace carries the node with its new key. `arrangeByKey` never pairs a
keyed child with an unkeyed one, so the pairwise walk and the root are the
only places this could happen, and both go through the one check. N-129's
randomised test stopped stripping keys in `canon`, and it fails on the old
rule. `TestDiffAKeyGainedOrLostInPlaceIsAReplace` covers both directions and
the root. `go test ./...`, ios/verify and android/verify pass. Closed.

## 3. N-170: a Column resolves any percentage Height (`1e515c6`)

FlexChildren floors any percentage Height in a vertical stack (as N-165 did
for "100%") and sets `GrMobGrow.percentHeightResolved`. grMobBox then draws
that Height as "100%", a fill that takes the floored slot.

Probe app (the AX probe re-pointed at a percentage tree), children in a
120 × 60 Box, HEAD → fix:

| child | HEAD | fix |
|---|---|---|
| 50% | 375 | 30 |
| 25% | 188 | 15 |
| 100% | 60 | 60 |
| two 50% halves | 375 each | 30 each |
| 50% in an indefinite Column | 375 | text height (auto) |

Pinned by `TestAColumnResolvesEveryPercentageHeightOfItsChild`;
`TestBothNativesApplyMinWidthAndMinHeight`'s anchor follows the new call.
ios/verify passed, Release build included, and so did 25 tests in eight
layout tutorial suites. N-170 stays Open for percentage Widths and for
ZStack/Scroll parents.

## Also

- N-176 (raised in the first batch): uiautomator puts the Rating group and
  star 1 at the same top-left (123,406). Recorded in the item; trying
  `isTraversalGroup` is next.

## Next

Closed: N-173. Declined: None. Raised: None. Deferred: None. Promoted: None.
Moved: None. Updated: N-139, N-170, N-176. Full list: `ai_docs/todo/next-list.md`.
