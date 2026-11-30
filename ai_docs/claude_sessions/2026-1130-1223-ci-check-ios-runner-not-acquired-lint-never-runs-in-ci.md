# CI after the Compose 1.10 push: iOS never got a runner, lint never runs

Session: `e0bfb0c9-c676-419a-b3a5-8c69b582badc`
**Date:** 2026-11-30 12:23 · **Branch:** master (52fe17e → one commit with this doc)

This session also did N-047
(`2026-1130-1157-n047-compose-bom-1-10-secure-field-wrapper-gone`), in its
own doc and commits (`8911921`, `52fe17e`). This doc covers only the CI
check that followed the push.

## Ask

"Check the CI run" for the push of `242ea75..52fe17e`. That push was the
first CI run with `platforms;android-35` and Compose BOM `2025.12.01`.

## What CI said (run 46479183030, `52fe17e`)

| Job | Result |
|---|---|
| Go, WASM and the JS runtime | success |
| Android AAR and Compose renderer | success |
| Docs site builds strictly | success |
| iOS runtime conformance | cancelled, so the run failed |

- **Android, the job the bump could break.**
  - The `platforms;android-35` install worked.
  - "Populate the gradle cache" fetched
    `foundation-layout-android-1.10.0-sources.jar`.
  - `android/verify` printed "OK: the Compose census's claims were read out
    of foundation-layout's sources".
  - Both packages compiled ("com.grmob.runtime and com.grmob.app compile
    against the classpath gradle resolves").
  - The JUnit agreement checks were all OK.
- **iOS was infrastructure, not code.**
  - The job queued for 15 minutes (17:58:28 → 18:13:30) and ran no step.
  - Its annotations read: "The job was not acquired by Runner of type
    hosted even after multiple attempts", plus GitHub's notice that macOS
    arm64 jobs "may experience longer queue times" due to capacity.
  - The push touched no iOS file.
- **Site.** `site.yml` runs on `workflow_run` of CI and deploys only after a
  successful run, so it was skipped. The `native.md` edit from N-047 is not
  deployed yet. The `site` run on `242ea75` had already failed, before this
  session's push, and was not looked into.

Nothing was re-run. The user was offered a re-run of the iOS job, which
would also deploy the site.

## Found: lint has never run in CI (N-157)

- The Android job prints `SKIP: Android lint (gradle could not run it
  offline; see above)`.
- The cause is `:app:lintAnalyzeDebug` → "Could not resolve all files for
  configuration ':app:androidLintTool'". The lint tool itself is not in
  the offline cache.
- The previous commit's run (46465301668, `242ea75`) skipped the same way,
  so the Compose bump did not cause it.
- CI's cache step runs only `printVerifyClasspath`, `fetchKotlinCompiler`
  and `fetchComposeLayoutSources`.
- Locally, lint also skipped offline until an online `assembleDebug` had
  cached `debugRuntimeClasspath`'s jars (lifecycle 2.9.4 after N-047). A
  fix probably has to fetch both.
- The other gate skips name a remedy command that `remedy.sh` drills; this
  one says only "see above".

## Pitfalls

- A red CI run can be a job that never started. `gh run view <id> --json
  jobs` shows a cancelled job with no steps, and the check-run annotations
  (`gh api repos/<owner>/<repo>/check-runs/<job>/annotations`) say why.
- A green Android job is not a run lint: `lint.sh` skipping is not a
  failure, by design, so only the log shows it.

## Next

Closed: None. Declined: None. Raised: N-157. Deferred: None.
Promoted: None. Moved: None. Updated: None.
Full list: `ai_docs/todo/next-list.md`.
