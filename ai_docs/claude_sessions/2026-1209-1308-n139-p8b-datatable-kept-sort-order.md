# N-139 P8b: DataTable keeps its sort order and checks it before reuse

Session: `c2c97bf8-3b1f-4181-87d3-9997131ef027`
**Date:** 2026-12-09 ~12:57 → 13:08 CST · **Branch:** master (e45a622 → this commit)

## Ask

The user pasted N-139 (host and library hot spots, plan P6-P9). Everything
but P8b had landed: P7 and P8a/c/d on 2026-11-14, P6a-c and P9a-b on
2026-12-02. P8b was written up as a decision left "until a 10,000-row table
shows up": DataTable sorts every row on every pass, and the two fixes on
the table both had a cost.

- A hook slot (`hooks.UseMemo`) breaks DataTable's promise that it calls no
  hook. That promise is what lets a screen render the table conditionally
  (inside a `core.IfElse`, say) without moving its own hook cursor. The
  same promise is stated on GroupedList, SearchField, CodeEditor and
  Calendar.
- A cache keyed on the Rows slice's identity goes stale when a caller
  reorders or edits Rows in place. Column.Less is also a new closure every
  pass, and funcs cannot be compared, so a Less that changes meaning cannot
  be seen either. `hooks.UseMemo` has the same weakness: reflect.DeepEqual
  answers two slices that share a backing array as equal without walking
  them.

## The third option: keep the order, check it before using it

A stable sort's result is the one order in which rows rise by Less and equal
rows rise by index. Given that Less is a strict weak ordering (sort already
requires that), "by Less, then by index" is a strict total order, so an
order in which every adjacent pair rises is that order. It doesn't matter
where the order came from.

So a kept order is checked against the current rows and the current Less:
for each adjacent pair (i, j), `Less(rows[i], rows[j])` is in order;
`Less(rows[j], rows[i])` is stale; neither (equal) needs `i < j`. That is
n-1 to 2(n-1) calls of Less and no allocation, against n log n for a sort.
Correctness needs nothing from the cache key. The key only picks which
kept order is worth checking. A wrong candidate costs one partial pass over
the rows, which for unrelated rows usually stops at the first pair.

This needs no API change, and DataTable still calls no hook.

## Measurements (Apple M3)

Exploratory, on 10,000 random-titled rows paged by 20:

| What | Time |
|---|---|
| Render pass, sorted (the old code) | 5.26 ms |
| Render pass, unsorted | 0.094 ms |
| `sort.SliceStable` over the rows (the old sort) | 5.20 ms |
| `slices.SortStableFunc` over the rows | 3.15 ms |
| `slices.SortStableFunc` over indices | 2.43 ms |
| `slices.SortFunc` (pdqsort) over indices, ties broken by index | 1.88 ms |
| Check plus copying all rows out | 0.15 ms |

The sort was 98% of the pass. At small sizes the check was still 4 to 14
times cheaper than the old sort (8 rows: 93 ns against 393 ns; 32: 354 ns
against 2.8 µs; 128: 1.4 µs against 19.6 µs), so there is no lower
threshold.

The committed `BenchmarkDataTable10000Rows` (keys "Sermon on passage
%05d", pages of 20), three runs each:

| Pass | Time | Allocated |
|---|---|---|
| Before (the old SliceStable on this data: 4.37 ms) | about 4.4 ms | |
| cold (cache emptied every pass) | 1.44 ms | 355 KB |
| warm (same rows and sort as last pass) | 0.109 ms | 273 KB |
| unsorted | 0.062 ms | 272 KB |

A warm pass now allocates what an unsorted one does, because only the shown
page is copied out.

## What changed (0ffcd75)

`comps/data_table.go`:

- `sorted()` became `order()`, which returns indices into Rows, or nil for
  "as given" (no sort, no Less, fewer than two rows). Descending still
  reverses the comparator and not the result, so equal rows keep the
  caller's order both ways.
- `sortOrder` does the lookup, the check (`orderHolds`) and the sort on a
  miss (`sortIndices`: pdqsort over indices with an index tiebreak). The
  tiebreak makes the order total, so any correct sort gives the stable
  answer.
- `sortCache` is a 16-entry LRU modelled on highlight/cache.go. Its key is
  {address of Rows' first element as a uintptr, n, column, direction}. The
  uintptr pins nothing. A pointer held by a package-level cache would keep
  old row arrays alive. An address reused by a later array gives a
  candidate that the check settles. The lock is not held while Less runs.
  Two passes racing on one key both sort, and the second store wins with
  the same order.
- Render windows the order and then copies out the page (`pick`), and
  `slice` now returns bounds instead of rows.
- A "Sorting once" comment block carries the argument, the check's diagram
  and the numbers.
- Rows rebuilt every pass (filtered inside Render) get a new address and
  always miss, but they pay pdqsort's 1.4 ms instead of 4.4 ms.

Docs: a paragraph in DataTable's doc comment, so docs/api/comps-lists.md
was regenerated. Also a sentence in docs/components.md ("a page step on a
10,000-row table does not sort again, and editing `Rows` in place is still
seen"), and P8 row b of the plan is marked landed.

## Pin

`TestTheSortIsKeptAndCheckedBeforeReuse` (comps/data_table_test.go) uses
1,000 rows over 300 keys, so ties are common. Its oracle is the old
algorithm (`sort.SliceStable` on a copy). It checks:

- The second pass makes at most 2(n-1) Less calls; the first made 16,936.
- An in-place shuffle and an in-place edit.
- Two rows kept in key order against their indices that become equal, so
  the stable answer flips to index order.
- Descending, and descending after an in-place swap.
- A Less closure that changes meaning between passes.
- Pointer rows changed behind the pointer.
- The LRU never holds more than its size.

Four mutations were each seen to fail it, at the expected step:

| Mutation | Fails at |
|---|---|
| `orderHolds` always true | in-place shuffle |
| No `i > j` tiebreak in the check | two rows became equal |
| Never reuse | the call count (16,936 both passes) |
| Descending by reversing the result | descending |

`go test ./...` passed, `go test -race ./comps` passed, and the tutorial
built for GOOS=js GOARCH=wasm. wasm/verify/run.sh and the native suites
were not run: nothing outside Go changed.

## A trap met on the way

`wasm/verify`'s `TestTheBrowserChecksAreOneNumberedSequence` scans every
tracked file for the word "check" followed by a number, read as a citation
of browser.mjs's numbered checks. A comment that put a timing straight
after "the check" was read as a citation of a check numbered zero, and
failed the suite. It is reworded to "of which checking the order is
0.05 ms". Only `go test ./...` catches this, so it went into the memory
note on prose-reading tests.

## State left behind

Nothing running. The scratchpad holds a copy of data_table.go used to
restore it between mutations; it is not needed.

## Next

Closed: N-139. Declined: None. Raised: None.
Deferred: None. Promoted: None. Moved: None.
Updated: None. Full list: `ai_docs/todo/next-list.md`.
