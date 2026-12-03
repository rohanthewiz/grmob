# N-178, N-177, N-170: unsized images on three hosts, the alarm banner left up, a Column's percentage Width

Session: `06677576-d109-4209-9151-4df9de996cd3`
**Date:** 2026-12-02 19:51 → 20:27 · **Branch:** master (ca79afc → 9f4b3d5, 7353748, e6c772d, c2b972d, this doc)

## Ask

`/work-next-list`, second batch of the same run (the first is
`2026-1202-1951-n114-n179-n153-share-fallback-toast-live-region-grid-sort`):
the doable items left after N-114, N-179 and N-153.

## 1. N-178: an unsized Image on three hosts (closed)

Each host's runtime rendered the same tree: a 200×100 PNG (left half red,
right half blue, as a data: URL) with no Width or Height, in a padded
Column, in a Column with text, and in a Row.
- **Chrome 158**: the web runtime mounted the tree that Go's render manager
  produced (a scratch module with a `replace` onto the repo), at 402 px.
- **iOS 26.5 simulator**: a throwaway `examples/n178probe` package was built
  into the framework and deleted afterwards.
- **GrMob_Foldable**: the same package in the AAR.

The drawn extents were read straight out of the screenshots (a zlib PNG
reader, `extent.py`):

| | Column | Row |
|---|---|---|
| Chrome (402 px) | 338 × 169 | 200 × 100 |
| iOS (402 pt) | 338 × 169 | 200 × 100 |
| Compose (674 dp) | 609.5 × 304.8 dp (fills) | 76.2 × 38.1 dp |

In a Column, all three hosts stretch the image across and take its height
from its ratio. The doc was wrong: GrMobImage's "an unsized image is still
exactly its bitmap" described the view's own answer, not the drawn size.
GrMobImage's doc now says so with a diagram, and so does `core.Image`'s,
including how to keep the image's own size: a Width, or `core.AlignSelf`.
Two side findings were raised:
- **N-180**: Compose counts a downloaded bitmap's pixels as physical px.
- **N-181**: the web leaves a mode-less Image's object-fit unset, so the
  browser's `fill` stretches it, where core and the natives fit it.
  `comps.Avatar` with a non-square photo shows it.

The doc edit left `docs/api/core-controls.md` stale. 9f4b3d5 went out with
`TestGeneratedPagesAreUpToDate` failing, because only the touched packages
were tested. `e6c772d` regenerated the page (`go run ./internal/apidoc/gen`).
The rule is now in the go-test-before-push memory.

## 2. N-177: the alarm banner left up (closed)

A temporary NSLog of springboard's "Try it" elements in the sweep test
showed the class-mate's banner, "GrMobApp, Try it, Snooze, Stop" (374×88 at
the top), at the test's start and still there 33 s later at the query. An
alarm's banner waits for Snooze or Stop rather than timing out.
- **The repair**: `clearTryItBanners` (a swipe up, Stop as the fallback,
  bounded) runs at the end of the first test and before the sweep test's
  tap. The sweep test also asserts that no banner is left. `tryItBanner` is
  now the shared query.
- **Result**: as a class, 93 s and 68 s, both passing.

## 3. N-170: a Column's percentage Width (landed; left Open for the rest)

- FlexChildren hands a vertical stack's child its percentage Width as
  `GrMobFlexPercentCross` and marks it `GrMobGrow.percentWidthResolved`.
  grMobBox then draws the Width as "100%", a fill.
- GrMobFlexLayout's `childCross` proposes the fraction of the cross extent.
  It does so in `contentMain`, so a wrapping Text's base is measured at its
  own width, and at placement, where the child is placed at that size. An
  AlignSelf moves it without fitting it to its content.
- When the layout sizes itself, a percentage child with a definite bound
  asks for the whole bound. The first cut let the fraction shrink the
  Column: a stretching frame then centred the narrower layout, and a 50% bar
  in a centring Column drew 59 instead of 118.
- One pinned expression (`TestEachContainerReadsTheChildsAlignSelf`) was
  kept intact by restating the ternary.

A probe tree (a 300-wide Column with 16 padding) was measured on the
simulator and in Chrome. The first Chrome pass used content-box because the
scratch page lacked the runtime's hosting rule, `*{box-sizing:border-box}`.
With the rule, both drew 50% = 134, 25% = 67, a 50% paragraph 134 wide,
"100%" = 268, and the centred 50% bar 118 wide at x 107. Only the
paragraph's height differs (72 vs 81.3, the fonts).
- Pinned by `TestAColumnResolvesEveryPercentageWidthOfItsChild`, beside the
  Height pin in `percentheight_test.go`. The Height pin's anchor follows the
  new call.
- ios/verify passed (Release included), `go test ./...` passed, and so did
  the eight tutorial layout UI suites: 51 tests, 0 failures.
- Still on containerRelativeFrame: a Row's percentage Width, and a
  percentage under a ZStack, a Scroll or a List.

## Housekeeping

- Both devices were rebuilt from the tutorial after each probe. The probe
  packages were deleted, and both are untracked.
- Memory: the emulator harness note gained the Compose traversal-map probe
  (from N-153). The go-test-before-push note gained the stale-API-docs case.

## Next

Closed: N-178, N-177. Declined: None. Raised: N-180, N-181. Deferred: None.
Promoted: None. Moved: None. Updated: N-170. Full list:
`ai_docs/todo/next-list.md`.
