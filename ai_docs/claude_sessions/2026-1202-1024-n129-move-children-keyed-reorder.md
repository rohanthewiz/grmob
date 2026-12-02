# N-129: a move patch for keyed reorders (`move-children`) on all four targets

Session: `74315c05-4c4e-48df-a18a-ec87474bfb30`
**Date:** 2026-12-02 → 10:24 · **Branch:** master (9529f52 → this commit)

## Ask

The user first pasted N-113, which had already been closed in the previous
session (4e069b8, 9529f52); I reported that and pointed at N-171 and N-172.
Then the user pasted N-129: the reconciler has no move patch, so a keyed
reorder replaces every slot whose key changed. On the web that rebuilds each
moved item's element (focus, scroll offset, transitions lost); N-121's CDP
probe had found none of a StockTicker's five quote elements reused after a
Step. `reconcile/doc.go` named identity-based node IDs as the prerequisite.

## 1. Design: one patch for the whole child list

Node IDs turned out not to be needed. The objection to moves was that a
"move child 3 to 1" patch shifts every sibling between, so every later patch
would be addressed against a list half rearranged. One patch on the parent
carrying its whole new child list has no such moment:

```
{"Type":"move-children","TargetID":"root/2","Changes":[1,{"Type":"Text",...},0]}
   1     keep the child now at index 1 (its native node, state and all)
   {…}   build this node here
   0     keep the child now at index 0
         a child no entry names is removed
```

- `reconcile.Slot{From int; Node *core.Node}` with a `MarshalJSON` that
  writes a bare number or the node: one mixed array rather than two parallel
  ones, so a host reads one list front to back.
- Emitted after the parent's own update-props/style and before every patch
  inside its children, which then use the new indices (the recursion pushes
  `j`, the new index, onto the path).
- `differ.arrangeByKey(old, new)` decides. An allocation-free precheck first
  (any index whose keys differ); then it applies only when a non-empty key
  present on both sides sits at a different index. Every pass without a
  reorder emits exactly what it did before (pure swaps of one item for
  another are still a `replace`; tails still add-child / remove-child).
- Declines (index walk) on a repeated key among either side's children, or a
  nil child slot.
- Pairing: keyed ↔ same key; keyed only in new → built; unkeyed children pair
  off in order (k-th with k-th), so a heading/footer around a moved keyed
  list stays itself. A pair whose types differ is built anew.
- Bench: unchanged and one-change diffs keep 1 and 3 allocs, times within
  noise. New `BenchmarkDiffRotated` (250 / 2,500 keyed rows turned by one):
  128 µs / 1.35 ms, one move-children patch.

## 2. Hosts

- **Kotlin** (`GrMobPatches.kt`): `GrMobSlot<N>(from, node)`, `readSlots`
  (number or `{`; anything else throws so the batch is refused whole), and
  an apply arm that checks every slot (in range, not kept twice) before
  touching the list, then `clear()` + `addAll()` on the SnapshotStateList.
- **Swift** (`TreeStore.swift`): the same checks, then one assignment of
  `parent.children`. Kept GrMobNode instances keep their ForEach identity.
- **Web** (`grmob-runtime.js`, `moveChildren` and helpers next to
  `nodeChildCount`):
  - node children only (chrome such as a TabView's bar or a CodeEditor's
    filler rows has no `data-node-path` and stays put);
  - slots validated first; a misfit returns false and the case asks for a
    resync, leaving the list as it was;
  - unkept elements removed, new ones rendered at `${path}/${j}`;
  - placement from the last slot back, skipping the longest strictly
    increasing run of kept indices (`increasingRun`, patience sort with
    predecessor links), so a ticker step moves one element;
  - `placeChild` uses `Node.moveBefore` where present (keeps focus,
    animations), else `insertBefore`; focus that was inside the parent and
    is still connected is put back with `focus({preventScroll: true})`;
    both happen inside the batch (`applyingTree`), so no blur/focus reaches
    Go;
  - `renamePaths` rewrites each moved subtree's `data-node-path` prefix and
    pushes every renamed TabView and Canvas into `touched`, since their ids
    derive from the path (tabScope, canvasGradientId) and the end-of-batch
    passes rewrite them.

## 3. A TabView wiring bug the move exposed (fixed)

`canBeTabPanel` accepted a page's id only if it was null or the panel id for
the page's *present* slot and path. A page moved inside a TabView therefore
lost its wiring for a sync, and a page of a TabView that itself moved kept a
stale `grmob-root-1-panel-0` that matched no scope it would ever have again,
so it was unwired for good. New `mintedPanelId(page)`: the `data-grmob-panel`
marker plus the reserved `grmob-` prefix in the panel shape. Eligibility
accepts it, and the unwired branch clears by it (read before the marker is
deleted, since the marker is half the test). An author's AccessibilityID
fails the prefix and is kept, as before. The two source pins
(`a11y_test.go`, `tabchrome_test.go`) were updated to the new lines.

## 4. Tests and fixtures

- `reconcile/move_test.go`: exact-patch cases (swap, move-then-update at the
  new index, middle removal, front insert, heading/footer pairing, type
  change, repeated key and nil slot fallbacks, nested paths, the wire form),
  and a randomised property test: 4,000 rounds of keyed/unkeyed lists
  reordered, dropped, added, changed and retyped, applied by a reference
  applier written like the native stores (`applyAsHost`), compared with the
  new tree, and every key present once on both sides with the same type
  required to be the same host node. Break-tested: recursing at the old
  index fails three tests; dropping the type check fails the exact test (the
  property still holds there, via a replace).
- `TestDiffKeyedMismatchReplacesSlot` rewritten: a swap is now
  `TestDiffKeyedSwapIsOneMove`; a real item swap is still a replace.
- `internal/transcriptfixture/structural.go`: steps 2–4 rewritten so the
  sequence covers a move that builds and keeps, a nested move inside a moved
  list, an update at a moved child's new index, and two unkeyed siblings
  removed highest index first (the old step 2 lost that once it became a
  move). `TestStructuralCoversEveryShapeChange` requires both slot kinds.
- The natives replay it: android/verify and ios/verify pass; each failed when
  its applier was broken on purpose (Kotlin dropping built slots: "child
  count 4 != 5"; Swift reversing the list: reported as drift).
- `wasm/verify/gen.go` now carries the structural transcript, and
  `move_test.mjs` replays it through the runtime comparing after every step,
  plus identity, ticker (one move each way), focus, moveBefore, TabView chrome
  and ids, and bad-slot cases. `dom.mjs` gained `contains`, `nextSibling`,
  and focus loss when a subtree holding focus leaves its parent (moves
  included), which is what a browser does. Break-tested: no refocus, no
  `mintedPanelId`, no increasing run each fail a case.
- `comps/stock_ticker_test.go`: `TestStockTickerStepIsAMoveOfEveryQuote`
  (N-121's "a step arrives as moves" in Go: one move-children, slots
  `[1 2 0]`, nothing built or replaced).
- Adding `reconcile/move_test.go` made the tree 801 tracked Go files; the five
  sentences in `repowalks_test.go` / `timings_test.go` quoting 800 updated.

## 5. Measured

- `go test ./...` green; `wasm/verify/run.sh` green including the
  headless-Chrome pass (the 4.33 thread anchor and the 80-lesson overflow
  sweep among it); android/verify and ios/verify green.
- Scratch CDP probe (scratchpad, not committed), lesson 4.42 in headless
  Chrome 152, tape paused, first quote (AAPL) focused, Step pressed: all
  five quote elements the same objects, order rotated, focus still on AAPL,
  0 blur events, paths renamed (`…/1/4` for AAPL). With
  `Element.prototype.moveBefore` deleted: the same, focus kept by the
  refocus. With moveBefore deleted *and* the refocus disabled: focus went to
  the body, so the fallback is doing real work.
- GrMob_Foldable emulator, tutorial rebuilt and installed, 4.42 deep-linked:
  the ticking tape rotates (AMZN AAPL MSFT … then MSFT NVDA TSLA), no
  "could not resolve" / "asking Go for its tree" in logcat.
- Not run: the iOS simulator (TreeStore.swift is compiled and replayed by
  ios/verify, and SwiftUI's ForEach already identifies keyed children by
  key).

## 6. Found, not fixed: N-173

The randomised test hit it: a slot whose node gains or loses a key under the
same type (keyed one side, unkeyed the other, nothing moving) is diffed in
place, and no patch carries a key, so the host keeps the old key. Hosts read
keys (SwiftUI `viewID`, Compose `key(child.key)`, web `data-key`). React's
rule (any key difference replaces) is the likely fix, but it changes
behaviour for views that toggle `core.Keyed` in place, so it is raised, not
done. The property test strips keys from its tree comparison, with a comment
naming N-173.

## Files

- `reconcile/{patch,doc}.go`, `reconcile/{patch,bench,move}_test.go`
- `internal/transcriptfixture/structural.go`, `transcriptfixture_test.go`
- `android/app/src/main/java/com/grmob/runtime/{GrMobPatches,GrMobNode}.kt`,
  `android/verify/Replay.kt`
- `ios/GrMob/Runtime/{TreeStore,GrMobNode}.swift`, `ios/verify/main.swift`
- `wasm/grmob-runtime.js`, `wasm/verify/{dom.mjs,move_test.mjs,gen.go}`,
  `wasm/verify/{a11y,tabchrome,repowalks,timings}_test.go`
- `comps/stock_ticker{,_test}.go`, `examples/tutorial/chapter4.go` (4.42)
- `docs/concepts/{reconciliation,architecture}.md`, `docs/components.md`,
  `docs/api/*` (regenerated), `ai_docs/SKILL.md`, `ai_docs/todo/next-list.md`

## Next

Closed: N-129. Declined: None. Raised: N-173.
Deferred: None. Promoted: None. Moved: None.
Updated: None. Full list: `ai_docs/todo/next-list.md`.
