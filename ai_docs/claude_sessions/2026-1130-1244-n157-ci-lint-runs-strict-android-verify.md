# N-157: CI's Android lint runs, and android/verify is strict in CI

Session: `ba03b9f4-0e4c-4ac4-8778-932f86d6a9d8`
**Date:** 2026-11-30 12:44 · **Branch:** master (d73bdb1 → one commit with this doc)

## Ask

Do N-157. CI's `android/verify/lint.sh` always printed `SKIP: Android lint
(gradle could not run it offline; see above)` on `:app:androidLintTool`, and
the job stayed green. The item proposed fetching `androidLintTool` and the
runtime classpath in CI's populate step, and noted that this skip names no
remedy and `remedy.sh` does not drill it.

## 1. Measuring what lint lacks

Each measurement used a scratch `GRADLE_USER_HOME` in the scratchpad (since
deleted) and the real tree's `app/libs/grmob.aar`.

- **Cold cache plus CI's three fetches, no assembleDebug.** Offline
  `lintDebug` missed `debugRuntimeClasspath` first (core-ktx, emoji2,
  lifecycle-common-java8 2.9.4, …). After that and `androidLintTool` were
  resolved, it missed `kotlinBuildToolsApiClasspath` (kotlin-build-tools-impl
  and -compat 2.4.10). Next it missed `com.android.tools.build:aapt2:9.4.0-15978811`,
  through `:app:detachedConfiguration1` (AarResourcesCompilerTransform in
  `processDebugResources`). Lint compiles the app first, so a cold cache
  needs the whole build toolchain. aapt2's coordinate carries AGP's build
  number and a host-OS classifier, and no configuration name reaches it.
- **CI's own order.** Cold cache, the three fetches, then an online
  `assembleDebug` (54s). Offline lint missed only
  `com.android.tools.lint:lint-gradle:32.4.0` (`androidLintTool`), which
  matches CI's log. After resolving that one configuration, offline lint
  ran: 0 errors, 60 warnings, 3 hints, in 29s.

So the item's guess (lint tool plus runtime classpath) was enough for CI and
not for a cold desk machine. The two cases got different answers. CI fetches
the one missing piece. A reader is told to run lint itself once online, which
fetches everything the offline run will ask for.

## 2. The change

- **`android/app/build.gradle`**: `fetchLintTool` resolves `androidLintTool`
  through a file collection filled in `afterEvaluate` (the configuration
  doesn't exist at evaluation time), and prints a count. The comment records
  the measurement and why it fetches only this.
- **`android/verify/lint.sh`**: a new arm before the generic gradle-failure
  skip. When the log has Gradle's phrase "available for offline mode", it
  prints up to three `No cached version of …` lines and skips with "the
  gradle cache lacks something lintDebug needs, and this runs --offline; run
  android/gradlew -p android :app:lintDebug once with a network". Every other
  gradle failure still gets the old skip.
- **`android/verify/remedy.sh`**: a third drill, after the two sources.sh
  sentences, on the same cold cache. lint.sh must skip with that sentence;
  the drill then runs `:app:lintDebug` online and requires lint.sh to stop
  skipping and print `OK: Android lint found no errors`. A non-zero exit from
  the remedy run is tolerated and its tail printed. If lint.sh reports lint
  errors (FAIL rather than SKIP), the drill doesn't count that against the
  sentence, since lint ran. Without the aar the lint half prints its own SKIP
  and the verdict says lint's sentence wasn't drilled.
- **`.github/workflows/ci.yml`** (android job):
  - The populate step also runs `:app:fetchLintTool`.
  - "Run android/verify against the built AAR" sets `GRMOB_VERIFY_STRICT=1`,
    so any skip in that step exits 3. In run 46479183030, lint was the only
    SKIP in that step.
  - The drill step moved from before the populate step to the end of the
    job. Its lint half needs the aar. Running it last also means a broken
    tree is reported by the real passes first.
  - The header table and the timeout comment were updated to match.

## 3. Verification

- **CI's sequence, from an empty cache:** four fetches, online
  `assembleDebug`, then `GRMOB_VERIFY_STRICT=1 sh android/verify/run.sh`.
  It exited 0 with no SKIP. It printed `OK: Android lint found no errors (0
  errors, 60 warnings, 3 hints)`, and both sources.sh stages, the census and
  every harness line were OK.
- **`sh android/verify/remedy.sh`:** `OK: all three of android/verify's
  gradle-cache skips name a command that clears them, run on a cache that
  has never been filled`, in 125s locally.
- **The new skip, on a partly filled cache:** it printed the aapt2 line and
  the new sentence. It exited 0, and 3 under `GRMOB_VERIFY_STRICT`.
- **Strict `run.sh` against the real cache:** exited 0, with lint at 0
  errors and 68 warnings. The warning count differs from the fresh cache's
  60, probably from the version-check lints that read cached metadata. Not
  looked into.
- **Other checks:**
  - `go test ./android/... ./internal/gateharness/... ./mobile/verify/` is
    green.
  - `sh -n` passes on both scripts.
  - The workflow parses, with Android steps in the intended order.
- **Not yet seen in CI.** That is N-157's remaining check.

## Pitfalls

- **lintDebug compiles the app**, so "what lint needs offline" is the whole
  compile and resources toolchain plus the lint tool. Only CI's online
  `assembleDebug` makes the lint tool alone enough.
- **aapt2 comes through a detached configuration**
  (`com.android.tools.build:aapt2:<agp>-<build>:<os>`). A fetch task listing
  configuration names can't reach it.
- **Iterating on missing configurations:** grepping `configuration
  ':app:<name>'` out of the log stalls on `detachedConfiguration1`. Read the
  module line under it instead.
- **`lint.sh` and `sources.sh` start a gradle daemon** under whatever
  `GRADLE_USER_HOME` is set. Run `./gradlew --stop` with the same home before
  deleting a scratch one.

## Next

Closed: None. Declined: None. Raised: None. Deferred: None.
Promoted: None. Moved: N-157 → Validate. Updated: N-157.
Full list: `ai_docs/todo/next-list.md`.
