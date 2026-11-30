# N-141: `grmob dev`, doctor's new checks, a one-ABI bind that skips when unchanged, shell upgrades that keep the app's edits

Session: `b3f21429-c427-4302-b173-150b12af5d48`
**Date:** 2026-11-30 13:49 · **Branch:** master (5b7e165 → one commit with this doc)

## Ask

Work N-141, plan C3-C5 (`ai_docs/plans/reliability-performance-convenience.md`).
C3's core (`go tool grmob`, `grmob version`) had landed on 2026-11-14. Still to
do: C3's `grmob dev` and doctor checks; C4's `-fast` and skipping an unchanged
bind; C5's runtime sync, pristine copy and content hash. The user then ran
`/sess-wrap`.

## 1. Baseline first

C4 asks for the loop to be timed before and after. To keep my edits out of the
"before" numbers, I added a detached worktree of HEAD to the scratchpad,
scaffolded `tapp` with `grmob new -replace <worktree> -no-build`, and ran each
native build twice. M3, warm second run:

| Target | HEAD, warm |
|---|---|
| Android | 9 s (Gradle 1 s; the rest is `go get -tool`, `go build` of gomobile, and a 4-ABI bind) |
| iOS | 39 s |

The first try failed because `go run ./base/cmd/grmob` ran outside any
module. Running it from inside the worktree fixed that.

## 2. What landed (all in `cmd/grmob`, standard library only)

### C5: the shell split, `shell.go` and `upgrade.go`

```
android/                                   owner     follows go.mod's grmob by
├── app/src/main/java/com/grmob/runtime/   grmob     a sync on every native build (mirror:
│   (ios/GrMob/Runtime/)                             add, update, delete)
├── every other file grmob copied          the app   `grmob upgrade` (three-way)
├── .grmob-shell                           grmob     record: line 1 version, line 2 sha256
└── .grmob-base/                           grmob     pristine app-owned files: the merge base
```

- `shellSpec.runtime` names the runtime directory. The shell is now rendered
  in memory (`renderShell`: copy, skip, then the identity patches), and every
  later step compares against that render.
- `appOwnedHash` hashes path, mode and content of the app-owned files. The
  runtime is left out, because the next build fixes it anyway. Since the hash
  is of the render, it also changes when `grmob.json` changes.
- `vendorShell` and `followShell` work like this:
  - no record: leave the shell alone, as before.
  - otherwise: sync the runtime and name each file touched.
  - an old one-line record at go.mod's release: `migrateStamp` writes the
    base and the hash.
  - files that already equal the render: write a fresh record (and a base).
    Without this, an old record under a replace printed "0 files differ" on
    every build. I caught it before running end to end.
  - anything else: a note listing the changed files and the `upgrade`
    commands, and the build carries on.
- `installShell` stages the pristine copy and the record along with the
  files. A `-refresh` now deletes the files the old base lists that the new
  render does not have, then runs a runtime sync.
- `grmob upgrade [-diff] [android|ios]` compares the base, your file and
  grmob's file. The result per file is current, update, remove, keep, merge,
  or "differs" when there is no base. Files the app added are never listed.
  - Merges go through `git merge-file -p` with labels. All merges are worked
    out in memory before anything is written, so an upgrade lands whole or
    not at all.
  - If there is no `.grmob-base` but the record names a release,
    `reconstructBase` fetches it (`go mod download -json`, run from
    `os.TempDir()` so the app's go.sum is untouched) and renders it with
    lenient patches.
  - With no base at all (the shell came from a replace), apply refuses and
    points at `-diff` and `-refresh`.
  - With no arguments, a shell without a record is skipped with a note
    instead of stopping the run.
- `linediff.go` is a small unified diff (trim the common prefix and suffix,
  then an LCS table capped at 4M cells). The standard library's diff is
  internal, and calling out to diff(1) would make the output depend on the
  machine.

### C4: `bind.go`, `device.go`

- `runBind` skips gomobile when `<out>.inputs` equals the newly computed key
  and the output exists. The key covers:
  - the bind args
  - NDK or Xcode
  - `GOVERSION`, `GOFLAGS`, `GOEXPERIMENT` and `CGO_*`
  - the x/mobile version
  - one line per non-standard package from `go list -deps -json`, run with
    gomobile's GOOS and tags. A package in the module cache is keyed by
    `module@version`. A main-module or replace-directory package is keyed by
    a hash of every non-test file in its directory plus its embeds.

  Any error means bind. `-rebind` forces one. I didn't use Go build IDs:
  `go list -export` compiles the package, and for GOOS=android that means cgo
  with the NDK set up.
- `ensureGomobileTools` skips `go get -tool` when go.mod already has both tool
  lines. It skips `go build` when `.grmob/bin/tools.inputs` (x/mobile version
  plus Go version) matches. It never skips if x/mobile is replaced by a
  directory.
- `-fast`:
  - Android binds `android/<arch>`: the `-install` device's ABI from
    `getprop ro.product.cpu.abi`, else arm64.
  - iOS binds `iossimulator/<host arch>` and passes `ARCHS=` to xcodebuild,
    because a generic simulator destination otherwise tries x86_64 too.
  - `-open -fast` reminds you that the framework has no device slice.
- `-install` reads `adb devices -l` before any slow step. It takes `-s` (or
  `ANDROID_SERIAL`) and errors for no device, an unauthorized one, or two
  with none named. `adb install` and `am start` then get `-s`. Passing `-s`
  without `-install` is an error.

### C3: `dev.go`, doctor

- `grmob dev [serve flags]` runs `devServerCheck` (stopping with its fix if it
  fails) and `syncHostPage` (no refresh), then `go run grmob/serve -dev …`
  from the app root. It catches SIGINT so that Ctrl-C exits 0. `build.sh`
  still runs under `sh`; it is the app's own build recipe.
- Doctor now has:
  - `Android 35 platform`, with compileSdk read from the app's
    build.gradle, else go.mod's grmob, else `defaultCompileSdk`. A test
    holds that constant to the shell. A missing platform is a note when the
    licences are accepted (AGP downloads it) and a blocker when they are not.
  - `SDK licences`, a note.
  - `device` (doctor only, so builds don't start adb's server) and
    `booted simulator`.
  - an app table when run inside an app: the `go tool grmob` line,
    `go.work`, the host page (`hostPageStatus`, split out of
    `syncHostPage`), and `android/` and `ios/` shell rows (`shellCheck`,
    which writes nothing).

### Docs and scaffold

README, getting-started, native.md (a new "Keeping a copied shell current"
section and "A faster native loop" with the timings), SKILL.md, the scaffold's
Done message, `README.md.tmpl` and `dev.sh.tmpl`. In `wasm/verify`
(repowalks, timings), five sentences that quote the repo's Go-file count went
from 777 to 784 for the seven new files, as that census test instructs.

## 3. Checked end to end

I made a second scratch worktree with these changes, so a fake upstream shell
change could go there, and pointed `tapp` (shells vendored by HEAD, old record
format) at it.

- Doctor showed the new rows. The device row found `emulator-5554`.
- Android timings: `-fast` 5 s (the first build, which also migrated the
  record) → 0 s skipped → 4 s after an `app.go` edit → full 5 s → 1 s
  skipped → `-fast -install` 4 s, installed and launched on the emulator. A
  screenshot showed the Tapp counter, and the app was uninstalled afterwards.
- iOS timings: `-fast` 18 s → 2 s skipped → full 23 s → 2 s skipped. A
  forced full `-rebind` took Android 5 s and iOS 32 s, which are the numbers
  quoted in native.md.
- Upgrade: the app set `versionCode = 2`. Upstream changed `build.gradle`
  and the manifest and renamed `GrMobProgress.kt` → `GrMobProgressBar.kt`.
  - The build synced the runtime (added / removed) and the Gradle build
    passed.
  - `-diff` showed build.gradle as merge (with both diffs) and the manifest
    as update.
  - Apply merged cleanly, and a re-plan showed only `keep`.
  - A same-line change on both sides (`versionName`) left a marked conflict
    (1). Resolving it as "mine" and rebuilding passed, and doctor said
    current.
- An old app: `.grmob-base` deleted and the record set to `v0.8.1`. Upgrade
  rebuilt the base from the cached v0.8.1 and correctly showed only
  build.gradle as merge (compileSdk 34→35 upstream, versionCode locally).
- `-install -s nope` failed in 0.15 s with adb's list. `-s` without `-install`
  was refused.
- `grmob dev -addr :18471` served the page with the dev client, and SIGINT
  to its process group exited 0.

`go vet ./...` and `go test ./... -count=1` pass. New tests in
`shell_test.go`:

- runtime dirs are real and no patch lands in them
- stamp formats
- what the hash covers
- runtime mirror
- migrate
- followShell re-recording
- the classify table
- the full three-way apply, and refusing without a base
- refresh deleting what grmob dropped
- unified diff
- device picking and ABI mapping
- compileSdk constant
- package hash
- bindKey over the repo

## 4. Cleanup

The scratch worktrees are removed (`git worktree list` shows only master). A
stray `grmob` binary from `go build ./cmd/grmob` in the repo root was deleted
before anything was staged.

## Next

Closed: N-141. Declined: None. Raised: N-158. Deferred: None. Promoted:
None. Moved: None. Updated: None. Full list: `ai_docs/todo/next-list.md`.
