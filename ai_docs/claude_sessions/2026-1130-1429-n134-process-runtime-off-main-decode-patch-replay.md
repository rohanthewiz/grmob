# N-134: one Android runtime per process, payloads decoded off the main thread, and the patch applier replayed against Go

Session: `555eaab4-7830-419d-80b1-679db1e8d012`
**Date:** 2026-11-30 14:29 · **Branch:** master (e13b077 → one commit with this doc)

## Ask

Work N-134, plan R5, R6, P5 and R9m
(`ai_docs/plans/reliability-performance-convenience.md`). Android built a new
bridge, runtime and TreeStore in every `MainActivity.onCreate`, so every
rotation, dark-mode switch and fold rebuilt them. Pushes in the remount window
went to the dead store, `lastEditSeq` restarted under Go's ledger,
`setTimeZone` was rewritten, and the launch deep link was replayed. The same
wave asked for payload decoding off the main thread (P5) and for the patch
applier to be split from the Compose state holders so `android/verify` could
replay Go's transcript (R9m), including N-133's drift and resync handling. The
user then ran `/sess-wrap`.

## 1. Baseline first

`android/verify/run.sh` was green before any edit (17 s; lint 0 errors, 68
warnings), and the tree was clean. There were no peer grmob sessions.

## 2. What landed

### R5: `GrMobProcess` (new, `com.grmob.app`)

An `object` builds the bridge, runtime and store once per process, together
with SystemEvents and AppLifecycle. It is an object rather than a field on
`GrMobApplication`, as the plan proposed, for two reasons. An app that declares
its own Application class would otherwise lose the runtime. And a process
started only for a broadcast (the boot and alarm receivers) never builds one.

`MainActivity.onCreate` now:

1. fetches the runtime;
2. attaches Permissions and AppWindow, which genuinely need an Activity;
3. calls `setContent`;
4. holds the first frame until the tree has mounted.

`onDestroy` calls the new `Permissions.detach`, which clears the static
Activity reference only if it is still this Activity. The comments in
AppLifecycle, GomobileBridge (`setTimeZone` once per process again, as N-013
assumes) and SystemEvents now describe the per-process wiring.

### R6: the deep link on recreation

`recreated = savedInstanceState != null && GrMobProcess.started`, read before
the runtime is fetched. A rotation in a live process reports nothing. A process
restored after death has no runtime yet, so it still reports the link to a
fresh Go. Intent identity was considered and rejected: an Activity rebuilt
after being destroyed in the background gets the original launch intent back
from the system, not the one `setIntent` set. The `onNewIntent` comment
claimed that `setIntent` alone prevented a replay, which was never true; it is
corrected.

### P5: a reader of the runtime's own, and a decode thread

- `GrMobJson.kt` (imports nothing) holds two pieces.
  - `GrMobJsonReader` is a recursive-descent pull reader over the String.
    Numbers are typed as org.json typed them: Int, then Long, then Double.
  - `GrMobJsonFields` gives org.json-compatible `opt*` accessors over a
    decoded map, so `GrMobStyle`'s field decoder is textually unchanged.

  `android.util.JsonReader` was not used: a plain JVM cannot run it, so R9m
  could not have replayed the decoder the app actually runs.
- `GrMobRuntime` gains a serial `grmob-decode` executor. The events thread's
  returned payloads and Go's pushes both go into it, and each decoded batch is
  posted to the main thread, so arrival order is kept. `"[]"` is dropped before
  decoding. `start()` is asynchronous: it renders on the events thread, decodes
  on the decode thread, and then mounts and sets `mounted`. System events go
  through the same FIFO (`inOrder`), so a toast emitted after a navigation
  still appears after it.
- `MainActivity.holdFirstFrame` uses an `OnPreDrawListener`, returning false
  until `runtime.mounted`, so a cold launch never draws an empty frame. A
  failed mount also sets `mounted`, so an error is not hidden behind the
  starting window.
- `MountStats` is now `(chars, decodeNanos)`. Startup's line reads `bridge …
  decode …`.
- The org.json entry points (`GrMobNode.parse`, `parseProps`,
  `GrMobStyle.parse(JSONObject)`, and `TreeStore.mount(String)` /
  `applyPatches(String)`) are kept as thin paths, so an app whose shell has not
  been upgraded still compiles against the new runtime.

### R9m: `GrMobPatches.kt` and the replay

- **`GrMobPatches.kt`** (imports nothing) holds the protocol, generic over the
  node and style types:
  - `GrMobNodeCodec<N, S>`, which builds one host's nodes and styles;
  - `GrMobPatch`;
  - `GrMobPatches.readTree` and `readBatch`, which decode a payload into those
    types;
  - `GrMobPatchApplier<N, S>`, which owns path resolution, every patch type,
    `onDrift` and `resyncPending`, ported unchanged.

  `TreeStore` is now its Compose leaf: four overrides, plus
  `decodeTree`/`decodeBatch` with the shape guards. A payload that does not
  decode is found before anything is applied, so the tree stays whole and
  drift is reported. A root hook named `setRoot` clashed with the property's
  JVM setter and was renamed `replaceRoot`.
- **`internal/transcriptfixture`** (new) holds the bridge recording, moved out
  of `ios/verify/gen.go`, which now calls it.
  - `Record()` is that recording.
  - `Structural()` is new. It applies `reconcile.Diff` to a sequence of
    hand-built trees and encodes the patches as `render.Manager` does. It
    carries `After`, Go's tree after each step.
  - Tests hold the recording to moving the tree, and `Structural` to producing
    `add-child`, `remove-child`, `replace` (the root included) and
    `update-style {}`.
- **`android/verify`**:
  - `replay.go` emits both transcripts, as chunked Kotlin string literals
    (`klong`, to stay under the class-file constant limit). It also emits a
    table of 60 JSON documents with `encoding/json`'s reading of each, or a
    refusal that `json.Valid` confirms.
  - `Replay.kt` runs `checkJson` (the reader, the batch refusals, null child
    slots, and the `GrMobJsonFields` coercions), then `checkReplay` for both
    transcripts (per step for the structural one), `checkAdd`, and
    `checkResync`, a port of ios/verify's.
  - `run.sh` compiles `GrMobJson.kt`, `GrMobPatches.kt` and `Replay.kt`.

### Other edits

- `mobile/verify/payloadguard_test.go` now anchors on `decodeBatch` and
  `decodeTree`.
- `wasm/verify`'s tracked-Go-file count went from 784 to 788, as that test
  instructs, for the four new Go files.
- Plan doc: landed notes under R5, R6 and P5, and in R9's row m.
- `Startup.kt`: a "Since P5" section with the measurements below.

## 3. Checked

### Verify passes and tests

| Check | Result |
| --- | --- |
| `android/verify/run.sh` | green: 60 JSON docs, 9 bridge batches, 6 structural diffs, resync via a hole at `root/0`; lint still 0 errors, 68 warnings |
| `ios/verify/run.sh` | green, replaying the shared fixture |
| `go test ./...` | green, after the file-count fix |

### Mutations

The harness was run against mutated copies of the two new runtime files.

**Caught:**
- a `\u` escape off by one;
- every integer decoded as a Long;
- a trailing comma accepted;
- `add` inserting one slot late;
- `add-child` prepending;
- `remove-child` removing the previous sibling;
- a child `replace` ignored;
- the root replace ignored;
- `resyncPending` never cleared, and never set;
- `update-style` dropped, or ignored when `{}`;
- null child slots kept.

**Not caught:**
- "`remove-child` removes the next sibling" survives. It is equivalent for
  what Go sends, because removals are tail-only and highest index first.

**Two gaps this run found, both fixed:**
1. The bridge transcript only ever updates (13 update-props, 1 update-style).
   The demo app switches tabs by props. That gap is why `Structural` exists.
   iOS still replays only updates: N-159.
2. A later root replace hid an earlier step's mistake from the final-only
   comparison. That is why `Structural` carries `After` and is compared at
   every step.

### On the emulator (GrMob_Foldable, tutorial)

**The new shell:**
- A cold launch draws the contents screen. The process has one `grmob-events`
  and one `grmob-decode` thread.
- Deep link `grmob://lesson/1.2`, then ‹ Contents, then rotate twice: it stays
  on Contents. There was one startup line and two threads throughout.
- A warm link to 2.3. Typed "hello", rotated, typed " world": Go's echo reads
  "Hello, hello world!", and nothing was logged.
- A dark-mode switch recreates the Activity and redraws dark, with its state
  intact.

**The old shell,** built from HEAD in a scratch worktree with the same AAR, on
the same sequence:
- It went back to lesson 1.2 on rotation (R6 reproduced).
- It logged three startup lines, one render per recreation.
- Its thread count rose 2 → 3, an events thread leaked per rotation.

**Performance,** measured with temporary per-thread CPU-time logs on both
shells (reverted):

| | Old shell | New shell |
| --- | --- | --- |
| Main-thread time per payload | ~46 ms at launch; 13–50 ms per navigation | one root assignment |
| Decode CPU, warm navigation | 13–25 ms | 21–28 ms (most runs) |
| Decode at launch | ~46 ms CPU, on main | 68–225 ms CPU, overlapping Compose's startup |
| Time to first frame | ~3.15 s | ~3.15 s (within noise) |

AOT-compiling the app did not change the picture. Splitting the launch decode:
the bare tokenizer costs about 24 ms, on par with org.json, and building nodes
and styles costs what the old build did. So P5's gain is the main thread, not
CPU. The next lever, if a profile ever says it matters, is streaming the style
instead of reading it into a map first; this is noted in `Startup.kt` and
deliberately not raised as an item.

## 4. Cleanup

- The perf instrumentation was reverted from a saved copy; a grep shows no
  `GrMobPerf` lines.
- The scratch worktree was removed.
- The clean build is reinstalled on the emulator.
- `log.tag.GrMobStartup` is back to INFO.
- The emulator's `accelerometer_rotation` was left at 1. Its value before this
  session was not recorded.

## Next

Closed: N-134. Declined: None. Raised: N-159, N-160. Deferred: None.
Promoted: None. Moved: None. Updated: None. Full list:
`ai_docs/todo/next-list.md`.
