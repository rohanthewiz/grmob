# N-181, N-180, N-183: an Image's default fit on the web, dp-sized bitmaps on Compose, no camera on iOS

Session: `5bfa2c80-4b78-4988-9c70-67b3faf69ef3`
**Date:** 2026-12-08 ~00:20 → 00:55 · **Branch:** master (710e021 → this commit)

## Ask

`/work-next-list`, unattended: work every Open and Validate item that does not
need the user, commit and push after each, and wrap every 2–3 items. This is
the first wrap of the run.

## Triage (printed at the start of the run)

Doable: N-181, N-180, N-183, N-182, N-153, N-170 (the Row half, last).
Skipped because they need the user:

- N-051: needs the Mi Max 3 (Android 10). N-139: only P8b is left, and it
  waits on a 10,000-row table.
- N-142 and N-175: marked as the user's call. N-149: marked as the user's
  decision. A recommendation is written down, but the change alters what
  `UseAlarms` reports, and an earlier run left it for the user.
- N-172: a new core gesture API on four targets that nobody has asked for.
- Every other Validate item needs hardware, VoiceOver, a browser screen
  reader, an iPad keyboard, an iOS 17 runtime or the Fold6.

## N-181: a mode-less Image is Fit on the web (a0faa16)

core.Image documents ContentModeFit as its default and omits the prop for it.
Both natives fold a missing mode into Fit. Both DOM targets left `object-fit`
unset, so the browser's `fill` stretched the bitmap.

- htmlout's `objectFitDecl` falls back to `object-fit:contain`. The shared
  table keeps "" as "no row", because the runtime's parsed copy must stay
  comparable row for row (`TestRuntimeObjectFitsMatchGo`).
- The runtime gained `imageObjectFit` (the table's answer or Fit's) and
  `applyImageFit`. The latter is total, so it runs on create and on every
  update-props patch, like `applyCameraProps`. This also fixed a second bug:
  a patch that removed `contentMode` used to leave the last mode standing,
  because an absent key never reaches the per-key loop. The per-key arms
  still exist and go through the same fallback.
- `comps.Avatar` now uses `ImageWithMode(…, ContentModeFill, …)`, the item's
  "probably wants" (a minor decision: a face cropped to a circle is the
  convention). Its doc and docs/components.md now say so.
- Checks:
  - New `wasm/verify/objectfit_test.mjs`: each half of the fix, removed on its
    own, fails it.
  - htmlout tests renamed to say Fit.
  - A headless-Chrome screenshot of an htmlout export: a 200×100 red/blue PNG
    letterboxes in a 120×120 Image and is cropped in a 120 Avatar.
  - run.sh (browser checks included) and `go test ./...` passed.
  - Regenerating docs/api was needed, because objectfit.go's line numbers
    moved.

## N-180: Compose measures a downloaded bitmap in dp (fd98220)

Coil 2.6's singleton `AsyncImage` has a `transform: (State) -> State`. The
Image arm now passes one that swaps a Success state's painter for
`GrMobDpPainter` (Renderer.kt, beside `contentScaleFor`). That painter reports
the inner painter's intrinsic size times the density, scaling each finite
side only. It forwards alpha and colour filter, and draws the inner painter
into whatever size it is given. Every natural-size read goes through that one
value: the unsized measure, a single stated side's ratio,
ContentScale.None's drawn size, and Row intrinsics.

Coil's inexact downsampling only shrinks a bitmap by powers of two, and it
keeps the decode at least as large as the constraint in pixels. The dp size is
then at least the constraint, so the constraint binds, as on the web.

- Checked on the GrMob_Camera emulator (420 dpi) with a temporary probe in
  lesson 1.1 (reverted):
  - The unsized 200×100 PNG in a Row is 525×263 px, which is 200×100 dp.
    N-178 had seen 200×100 px.
  - A Center-mode copy in a 300×150 box drew its bitmap at 525×263 px,
    centred.
  - Lesson 4.41's Fill pictures were unchanged.
- Pin: `TestComposeMeasuresAnImageInDp` in mobile/verify/contentmode_test.go,
  an existing file, so the tracked Go-file count did not change. It must read
  through `codeIn`, not `readNative`:
  `TestEveryNativeReadNamesItsQuestion` caps raw reads. With the transform
  line commented out, the pin fails.
- android/verify/run.sh and `go test ./...` passed.
- core.Image's doc now states the unit on each host.

## N-183: iOS permission.Camera says "unavailable" with no camera (a03c6ec)

Permissions.swift has `hasCamera` (`AVCaptureDevice.default(for: .video) !=
nil`, asked each time). The check answers "unavailable" without a camera. The
request does too, and never calls requestAccess, which would have answered
false and so read as "denied".

- permission.Camera's Go doc names the case, and docs/api was regenerated.
- Probe on the iOS 26.5 simulator (lesson 1.1, reverted). permission.On only
  notifies on a change, so the probe works like this:
  1. Check.
  2. On the first answer, `permission.Receive(Camera, Prompt)`.
  3. Request.
- The probe logged "denied prompt denied" with HEAD's Swift file and
  "unavailable prompt unavailable" with the fix. Only the app was rebuilt
  between the two runs, not the Go framework.
- Pin: `TestIOSCameraWithNoDeviceIsUnavailable` in
  mobile/verify/permission_test.go. It finds three misses against the old
  file.
- ios/verify and `go test ./...` passed.

## State left behind

- The GrMob_Camera emulator is running (started with `-no-window`). Its
  installed tutorial is the N-180 build, which still has the lesson-1.1 image
  probe.
- The iPhone 17 Pro simulator is booted. Its installed app is the "before"
  build: HEAD's Permissions.swift plus the camera probe.
- The next item that needs either device rebuilds from HEAD.

## Next

Closed: N-181, N-180, N-183. Declined: None. Raised: None.
Deferred: None. Promoted: None. Moved: None.
Updated: None. Full list: `ai_docs/todo/next-list.md`.
