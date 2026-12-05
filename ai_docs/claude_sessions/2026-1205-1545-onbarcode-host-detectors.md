# Camera: core.OnBarcode, scanning codes with each host's own detector

Session: `df8c5295-198c-42d6-80b2-2d98cd930e85`
**Date:** 2026-12-05 ~14:50 → 15:45 · **Branch:** master (63a4f0f → 9ade5ad)

Run from the cats checkout for cats-mobile's pair screen (cats-mobile
`2026-1205-1545-pair-screen-qr-scanner`, its N-001), the first consumer.

## Ask

"GrMob now has camera support. Can we add a Cats pairing barcode scanner
directly to the cats-mobile pairing screen?" grmob had a viewfinder and stills,
but no detection. Three options were offered: a Go decoder over captured
stills, a one-shot TakePhoto, or native detection in grmob. The user chose
**native detection in grmob**. They also chose to have cats-mobile pin it as
a **pseudo-version**, not a tag.

## API (core/barcode.go)

- `core.OnBarcode(fn func(Barcode), formats ...BarcodeFormat) CameraProp`.
- `Barcode{Format, Text}`.
- 13 `BarcodeFormat`s, the set all three hosts can read: qr, aztec,
  datamatrix, pdf417, ean13, ean8, upca, upce, code128, code39, code93, itf,
  codabar. `BarcodeFormats()` lists them and is pinned by `requireExactEnum`.
- `BarcodeQuietMs = 1000`.
- **Reporting rule, kept by the hosts:** a code is reported when it comes into
  view, and again only after it has been out of view for the quiet window.
  Reports are keyed by format + text and pruned after 10× the window.
- **Wire:** `barcodes` is the formats in canonical order as one comma
  string. It is stable across passes, and the hosts compare it to decide
  whether to rebuild. `onBarcode` is a text callback whose payload is
  `"format\ntext"`, split on the first newline. Both props appear only on a
  scanner, so a plain viewfinder's props, and the 5-prop census, are
  unchanged.
- `parseBarcodePayload` refuses a payload with no separator, empty text, an
  unknown format, or a format the view did not ask for.
- `OnError` gains `"unsupported"`: the preview runs, but this host cannot scan.

**Why the host and not Go:** a still per attempt goes through the full photo
pipeline, and on iOS every one plays the shutter sound, which cannot be
turned off. The platform detectors read every frame. barcode.go's header has
the full argument.

| Host | Detector | Notes |
|---|---|---|
| Android | ML Kit `barcode-scanning:17.3.0`, **bundled** (works with no Play services and offline) | `ImageAnalysis` at 1280×720, keep-only-latest. A frame is closed only once ML Kit answers, so one is in flight. `bind()` is keyed on facing + formats. When three use cases cannot bind, it falls back to Preview + Analysis, and Capture answers `failed` with the reason. A late result from a replaced scanner is dropped. |
| iOS | `AVCaptureMetadataOutput`, delegate on main | Added, removed or re-typed by a configuration change, with no session restart. Types are filtered to `availableMetadataObjectTypes` and re-applied after each start, since the input sets what is available. An EAN-13 with a leading 0 is reported as `upca` when upca was asked for. |
| Browser | `BarcodeDetector`, about 4 a second, one `detect()` in flight | Built from `getSupportedFormats() ∩ wanted`. With no API, or no wanted format readable, it sends `"unsupported"` once (in a microtask, like startCamera). The timer is cleared on detach. |

## Fix on the way: ios/verify's macOS typecheck

`GrMobCameraView.swift` (from 63a4f0f) imported UIKit unguarded, so
`ios/verify/run.sh` failed at "view layer type-checks". It is now behind
`#if canImport(UIKit)`, with a `Color.black` `GrMobCameraPreview` in the
`#else`, the shape GrMobCodeEditor and GrMobMapView already use. run.sh
passes end to end. The Sendable warnings on the session-queue closures follow
the file's existing pattern.

## Tests and checks

- `core/barcode_test.go` (5 tests): the enum pin, no scanner props on a
  plain viewfinder, canonical formats, payload decoding and refusals, and
  stability across passes.
- `mobile/verify/barcode_test.go`: each host reads both props, has a
  format-table entry for every name, restates the quiet window at 1000, and
  builds `format + "\n" + text`. A second test checks that build.gradle
  depends on the bundled ML Kit and not the Play-services one.
- `wasm/verify/camera_test.mjs`: 5 new tests (12 in total) with a fake
  BarcodeDetector and a shadowed `Date`. They cover dedupe and re-report after
  the window, a second code, unknown or unasked formats, the detector rebuilt
  only when formats change, both unsupported paths, and no timer for a plain
  viewfinder or after the prop is dropped.
- `go test ./...` passes, including the repo-walk count, now **811**.
  `wasm/verify/run.sh` passes. `android/verify/sources.sh` compiles both
  stages. `lint.sh` reports 0 errors and no warnings in the camera file.
  `ios/verify/run.sh` passes, including the iOS SDK app-layer typecheck.
- Offline gradle needed one online `printVerifyClasspath` and one online
  `lintDebug` before ML Kit was cached (see N-185).
- **Live:** headless Chrome on macOS has BarcodeDetector without upc_a or
  codabar, and the filter handles that. Through cats-mobile's web build and
  Chrome's fake camera playing a Y4M of a pairing QR, the real detector read
  it in 0.3–1.5s. Not run on hardware or the emulator (N-184).

## Tutorial

4.45's viewfinder panel gains a **Scan codes** switch, which adds
`OnBarcode` (all formats) and shows "Scanned <format>: <text>", plus prose, a
code block and a key point. There is no new lesson, so no lesson counts or
shots moved.

## Docs

- `docs/platforms/native.md`: a new "Scanning codes" section.
- ROADMAP: a "[x] Barcode and QR scanning" line.
- `docs/api` regenerated, with barcode.go added to the device topic in
  `internal/apidoc/packages.go`.

## Next

Closed: None. Declined: None. Raised: None. Deferred: None. Promoted: None.
Moved: None. Updated: N-184 (OnBarcode on hardware), N-185 (ML Kit in
the cache). Full list: `ai_docs/todo/next-list.md`.

## Released as v0.9.0 (after the first save)

The user asked to "do a release of GrMob then use the new version tag".
v0.9.0 is a minor release, since there is new API and two incompatible
changes. It covers 130 commits since v0.8.1 (2026-10-23). The annotated tag
is on `c81bb65`, after N-185 was closed: CI run 47572686876 compiled and
linted the Kotlin with ML Kit, without the cache-miss skip. Before tagging,
apidiff was run locally with release.yml's pinned version. It found the two
incompatible changes (`core.SetFacing` and `CameraNode.Facing`, `string` →
`CameraFacing`; untyped literals still compile) and the rest were additions,
which the notes say. On the pushed tag, release.yml's apidiff job and its
publish job both passed. This was the workflow's first real tag (it landed
2026-11-14 under N-143 D3):
https://github.com/rohanthewiz/grmob/releases/tag/v0.9.0. cats-mobile now
pins `v0.9.0`.
