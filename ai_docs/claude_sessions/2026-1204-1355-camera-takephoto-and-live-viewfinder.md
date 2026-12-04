# Camera: core.TakePhoto (the system camera) and a working core.CameraView (live viewfinder)

Session: `be8c00ba-72ad-4254-9fc1-23141e5c1917`
**Date:** 2026-12-04 ~12:00 → 13:55 · **Branch:** master (21de68d → this commit)

## Ask

"We seem to have no camera support." Confirmed, then the user chose: start
with the system-camera call ("option 1"), then do the live viewfinder.

## What was there

`core.CameraView` existed and ROADMAP ticked "[x] Camera: CameraView,
capture event", but nothing captured anywhere:

- Android `Renderer.kt` and iOS `Renderer.swift` drew a styled empty box.
- The web runtime mapped CameraView to a `<div>`; `wasm/camera.js` defined a
  `getUserMedia` class that nothing instantiated (it is still loaded by every
  app page).
- No way to trigger a capture from Go; `WithFlash` read by no host; the
  theme's `Components.Camera` base read only by `core.Image`.

## 1. core.TakePhoto (phase 1)

`core/photo.go`: `TakePhoto(PhotoOptions{Facing, MaxSize}, func(Photo))`.
`Photo{Status, Src, Path, MimeType, Width, Height, Error}`, `OK()`,
`Bytes()` (reads Path, or decodes a data: URI). Statuses
`taken|cancelled|denied|unavailable|failed`, `CameraFront|CameraRear`, each
with an enumeration pinned by `requireExactEnum`.

The channel is ReadClipboard's/Share's mould: `"photo"` system event with an
`id`, answered by the `"photo"` host event. An unknown status or "taken"
without a src is decoded as `failed` with a reason.

| Host | Camera | File |
|---|---|---|
| Android | `ACTION_IMAGE_CAPTURE` via a custom contract (front extras), FileProvider `${applicationId}.grmob.photos` | `cacheDir/grmob-photos/` |
| iOS | `UIImagePickerController(.camera)` | `Caches/grmob-photos/` |
| Web | hidden `<input type=file accept=image/* capture>` | data: URI |

- Android must request CAMERA first: an app that *declares* CAMERA without
  holding it gets a SecurityException from the intent. `PhotoCapture.kt`
  registers both launchers per Activity (`attach`/`detach` beside
  Permissions); pending state is process-scoped. `Permissions.declared` made
  internal for reuse.
- MaxSize: Android decodes bounds + EXIF, power-of-two sample, the EXIF
  matrix table, then JPEG 90; iOS redraws through UIGraphicsImageRenderer;
  web uses createImageBitmap + canvas. Width/Height are always upright.
- Web: a second request while one is outstanding answers the first
  "cancelled" (a chooser is modal, so a new tap proves it closed), which
  covers browsers without the `cancel` event.
- iOS usage string changed from "Nothing is captured or stored" (now false);
  `cmd/grmob/native.go`'s comment quoting it updated.
- Tutorial **4.45 "Taking a photo"** (chapter 4 now 45 lessons, 88 total):
  README, wasm/index.html, docs/tutorial-interactive.md, shotclaims and
  `docs/images/tutorial-contents.png` (re-shot) updated.

## 2. core.CameraView live viewfinder (phase 2)

API (core/camera.go): `cam := core.UseCameraRef(ctx)` (stable id
`cam-N`, like UseFocusRef), `core.CameraView(cam, …)`, `cam.Capture(maxSize,
func(Photo))`. New props `CameraActive`, `CameraStyle(styleProps…)`; old ones
kept (`SetFacing` now takes `CameraFacing`, untyped "front" still compiles;
`OnCapture` fires with Src after a capture through the ref). The view now
starts from `Theme.Components.Camera` (black block). Wire props: `cameraId,
facing, active, flash, onCameraError` (not `onError`: the web runtime would
wire it to the DOM error event).

Design choice: Capture rides the **same** `"photo"` request with an extra
`camera` key; the host routes it to the preview registered under that id.
One reply, one decoder, one census. `TakePhoto` and Capture share
`requestPhoto`.

| Host | Preview | Capture |
|---|---|---|
| Android | `runtime/GrMobCameraView.kt`: CameraX 1.4.2 `Preview` + `ImageCapture` in a `PreviewView` (COMPATIBLE), bound to the Activity; permission via `rememberLauncherForActivityResult` | `GrMobCameras.capture` → file → `PhotoCapture.prepare` (same as phase 1) |
| iOS | `Runtime/GrMobCameraView.swift`: AVCaptureSession + preview layer, RotationCoordinator | `GrMobCameras.capture` → UIImage → `PhotoCapture.encode` |
| Web | camera section of grmob-runtime.js: `<video>` as leading `data-grmob-chrome` at z-index −1 in an isolated box (styleFromGrMob chassis: relative/isolate/hidden) | frame drawn to canvas, JPEG 0.9 |

Every host remembers a failure with its facing and does not retry until the
facing or `active` changes, so an app echoing OnError into state cannot loop.
CameraView joins Image/TextGrid/MapView as a node that clips content
(corner_clip census updated on both natives; opacity pin updated).

## Verification

- **Android (new GrMob_Camera AVD, virtualscene back / emulated front):**
  TakePhoto denied, cancelled, taken (900×1200 at cap 1200; 480×640 at 640),
  original deleted after scaling, empty cancelled file deleted; process
  killed with the camera in front → logged and discarded, no crash.
  Viewfinder: permission prompt, live preview with overlay and rounded clip,
  Shoot → 900×1200 upright, flip → camera 1 live, off → "Active Camera
  Clients: []", revoked + "Don't allow" → "The camera reports: denied" once.
  The emulator camera's capture is a mirror of its preview; its own DCIM file
  is mirrored the same way, so not ours.
- **Headless Chrome with `--use-fake-device-for-media-stream`** (scratch copy
  of wasm/shots/shot.mjs): 640×480 stream, Shoot → JPEG data URI, overlay
  painted over the video.
- **iOS Simulator:** `TutorialTakePhotoUITests` (2 tests) pass. They found
  that the Simulator passes `isSourceTypeAvailable(.camera)` and reports
  video access as refused, so both paths said "denied". Fixed by checking
  `AVCaptureDevice.default(for: .video)` first → "unavailable".
- Sandbox tests: `wasm/verify/photo_test.mjs` (10), `camera_test.mjs` (7;
  found a synchronous no-API failure reported before the listener existed,
  now deferred a microtask). Go: `core/photo_test.go`, `core/camera_test.go`,
  `mobile/verify/photo_test.go` (spellings, dispatch arms, preview props read
  from a rendered node).
- `go test ./...`, `wasm/verify/run.sh`, `android/verify/lint.sh` (0 errors),
  `android/verify/sources.sh`, the iOS simulator build: all pass.

## Housekeeping

- Tracked Go file count quoted in wasm/verify prose 804 → 808.
- GrMob_Foldable's /data is ~95% full; installs failed even after
  uninstalling com.grmob.app there (its Nov 6 quick-boot snapshot is intact
  and restores it). Created the GrMob_Camera AVD instead.
- CameraX needed one online gradle build before `--offline` works.
- ROADMAP: the false camera line replaced by "Taking a photo" and "Live
  camera viewfinder", both [x].

## Next

Closed: None. Declined: None. Raised: N-182, N-183, N-184, N-185.
Deferred: None. Promoted: None. Moved: None.
Updated: None. Full list: `ai_docs/todo/next-list.md`.
