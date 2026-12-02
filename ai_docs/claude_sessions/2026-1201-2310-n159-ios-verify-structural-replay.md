# N-159: ios/verify replays the structural transcript, step by step

Session: `9e86c7e2-653b-45ec-9ef8-4a15575a3a02`
**Date:** 2026-12-01 23:10 · **Branch:** master (4798870 → one commit with this doc)

## Ask

Work N-159 (value medium). The bridge transcript both natives replay
(`transcriptfixture.Record`) only updates props and styles, because the demo
app switches tabs by props. Android also replays
`transcriptfixture.Structural` (reconcile.Diff between hand-built trees,
with Go's tree after each step in `After`). iOS did not, so `TreeStore.swift`'s
add-child, remove-child and replace arms had never run against anything Go
emitted. Add the structural transcript to `ios/verify/gen.go` and replay it
in `main.swift` with a per-step diff, as `android/verify/Replay.kt` does.
Then `/sw`.

## 1. What changed

- **`ios/verify/gen.go`**: the transcript JSON gains a nested `structural`
  object (`initial`, `steps`, `after`, `final`) from
  `transcriptfixture.Structural()`. The generator refuses to write it unless
  `len(After) == len(Steps)`. The side that owns the trees refuses, as with
  `pinfixture.Validate`, because an empty `after` would leave the per-step
  comparison comparing nothing.
- **`ios/verify/main.swift`**:
  - `StructuralTranscript` decodes it, and `Transcript.structural` holds it.
  - `checkStructural` guards the table (at least 5 steps, one tree per
    step), mounts, and applies each step. After each step it fails on any
    drift (`onDrift` counted), then diffs against `after[i]`. It stops at
    the first divergent step and prints that step's patches. Finally it
    diffs against `final`.
  - `checkAdd` holds the `add` arm by hand with the same two patches as
    Android's `checkAdd`: insert at root/1, then clamp root/9 to the end.
    No rendered tree produces `add`, because core.renderAll drops nil slots
    (R9c).
  - Both run after the recorded replay and before `checkResync`. A failure
    there is then about the arms that move sibling indices, not the parse
    or the update arms.
  - `parseTree(_:)` is a small helper. The existing inline parse of `final`
    is left as it was.
- **`diff` in main.swift**: compares `got.style ?? unset` with
  `want.style ?? unset`, where `unset = GrMobStyle.parse([:])`. When a node
  loses its style, reconcile's wireStyle sends `{}`. TreeStore parses that
  into a non-nil GrMobStyle with every field at zero, while Go's tree omits
  the Style, which parses to nil. The renderer reads both alike: every read
  is `node.style?.x ?? zero`, and an omitted field parses to that same zero.
  Android's `PlainCodec.readStyle` makes the same equation (`{}` reads as
  null).
- **`internal/transcriptfixture/structural.go`**: the doc gains a "Who
  replays it" section naming both harnesses. It says why both compare at
  every step.

`ai_docs/todo/next-list.md`: N-159 moved to Closed.

## 2. Break tests

Each mutation was applied to a copy of `TreeStore.swift` (and `main.swift`
where noted) in the scratchpad. The real files were never edited. Mutated
harnesses were compiled with the same swiftc line as run.sh.

| Mutation | Result |
|---|---|
| add-child inserts at `count - 1` (one slot off) | fails **after step 0** (`root/3: type Text != Row`) |
| non-root replace is a no-op | fails **after step 1** |
| remove-child removes `index - 1` | fails **after step 1** |
| `diff` without the empty-style equation | fails **after step 2** (style `{}` vs nil on the Row losing `Gap`) |
| final-only comparison + add-child off by one | still fails, at the final tree: the last step (after the root replace) does its own add-child |
| final-only comparison + remove-child one early | **passes everything, checkResync included**: no remove happens after the root is replaced |
| final-only comparison + no-op replace | fails, through drift at step 2 (a later patch dangles) |

The fifth and sixth rows decide the design. A final-only comparison catches
a mistake only if a patch of the same kind comes after the root replace,
and remove-child does not. This concrete case is in `checkStructural`'s
comment and in the `structural.go` doc.

## 3. Verification

- `go vet ./internal/transcriptfixture ./ios/verify`, gofmt clean.
- `go test ./internal/transcriptfixture`: ok.
- `sh ios/verify/run.sh`: all green. New line:
  `OK: 6 reconciler diffs that add, remove and replace nodes, the root
  included, match Go's tree after every step`. The view-layer typecheck,
  whole-module optimisation, importer and iOS app-layer passes all ran.

## 4. Notes

- Structural has 7 trees, so 6 steps. `after step i` in a failure is
  `steps[i+1]` in `structural.go`'s literal (step 0 is the first diff).
- The editor's LSP reported `tr.After undefined` in `structural.go` after
  the doc edit. That was stale: `go build`/`go vet`/`go test` all passed, and
  `Transcript.After` is at `transcriptfixture.go:50`.

## Next

Closed: N-159. Declined: None. Raised: None. Deferred: None.
Promoted: None. Moved: None. Updated: None.
Full list: `ai_docs/todo/next-list.md`.
