# Tutorial 4.46: "Scanning a code", a lesson of its own for core.OnBarcode

Session: `392b3554-03b5-493c-8ee9-d626a1559ffb`
**Date:** 2026-12-05 ~16:00 → 16:26 · **Branch:** master (314ca72 → this commit)

## Ask

"Add barcode scanning to the GrMob tutorial." Scanning was already in the
tutorial, from 9ade5ad: a "Scan codes" switch in 4.45's viewfinder, with one
paragraph, one code block and one key point. The user was offered three
options: a dedicated lesson, expanding 4.45, or nothing. They chose a
**dedicated lesson**. Later they asked for a short README blurb as well.

## Lesson 4.46 (examples/tutorial/chapter4.go)

It was appended at the end of chapter 4, like 4.25 and 4.45, so lesson numbers
already in deep links do not move. `lessonScanCode()` is registered after
`lessonTakePhoto()`.

- **Pairing panel (one-shot)**: `scanPairPanel`.
  `OnBarcode(…, core.BarcodeQR)`. `pairingHost(text)` accepts both link shapes
  4.23 uses: `https://grmob.example/pair?t=…&host=…` (the route in the path)
  and `cats://pair?t=…&host=…` (the route as the URL host). Both need `t`
  and `host`. A QR that is not a pairing link is named ("… is not a pairing
  link. Still looking.") and the scan goes on. A valid link sets "Paired with
  <host>." and ends the scan. When OnError has reported anything, the panel
  shows a field to paste the link into. It survives Cancel, and the pasted
  link goes through the same `accept` function as a scanned one.
- **Counting panel (running)**: `scanCountPanel`. It asks for the retail
  formats only (`scanRetailFormats`: EAN-13, EAN-8, UPC-A and UPC-E), so a QR
  on a box is not counted. `addCount` returns a new slice each time and never
  writes to the one State holds. Rows are keyed `format:text`, so the same
  digits in another format are another row. Each row has a `×n` badge, the
  panel shows "N codes, M scans.", and there is a Clear button.
- **One camera**: a single `mode` state (`scanIdle` / `scanPair` /
  `scanCount`). Starting one scanner replaces the other's CameraView. Each
  view is **added and removed**, not kept with `CameraActive(false)`, because
  an inactive viewfinder is still a black box in the lesson's layout. The
  comment explains the trade-off against barcode.go's example.
- **Late reports**: both callbacks first check that their mode is still the
  current one. This is barcode.go's "a report may arrive from a frame in
  flight" warning, made concrete.
- Each panel keeps its own OnError reason, so a counting run that hit
  "unsupported" does not make the pairing panel offer to paste.
- `scanFrame(hint)`: the overlay is a 160px white rounded square plus a hint,
  centred in a full-size column. It sets `Padding(0)` because the theme's
  Column padding would pull the square off-centre.
- The prose covers why to name formats, checking Text before acting on it,
  the 1 s quiet window (`core.BarcodeQuietMs`), the "unsupported" fallback,
  and ignoring late reports. Six key points.
- 4.45's OnBarcode paragraph now ends "4.46 builds whole scanner screens on it."

## Tests (examples/tutorial/chapter4_test.go)

Six new tests. Helpers `scanCamera`, `scanReport` and `scanError` dispatch
through the CameraView's own `onBarcode` and `onCameraError` text callbacks,
so core's payload decoding and its refusal of formats the view did not ask
for are part of what is tested.

- `TestScanLessonPairsOnThePairingLinkAndNothingElse`: no camera when the
  lesson opens, `barcodes == "qr"`, an EAN-13 is dropped, a non-pairing QR is
  refused and the scan goes on, 4.23's payload pairs and removes the view,
  and Scan again and Cancel work.
- `TestScanLessonOffersPasteWhereTheHostCannotScan`
- `TestScanLessonCountsEachReportOfAProductCode`: `barcodes ==
  "ean13,ean8,upca,upce"`, ×2/×1, "2 codes, 3 scans.", the tally survives
  Stop, and Clear empties it.
- `TestScanLessonRunsOneScannerAtATime`
- `TestPairingHostReadsBothLinkShapesAndNothingElse`, a table test.
- `TestAddCountNeverWritesToTheSliceItWasGiven`

## Counts: 88 → 89 lessons, chapter 4 45 → 46

Updated: README (the intro sentence, the alt text, the "teaches GrMob, in …"
sentence and the chapter table row), `docs/tutorial-interactive.md`,
`wasm/index.html` (the meta description and the header meta line, held by
`TestPageHeaderCountsTheLessons`), and `internal/shotclaims` ("0 of 89
lessons opened", twice). `docs/images/tutorial-contents.png` was re-taken
with `wasm/shots/shoot.sh tutorial-contents` and read back: it shows 89. No
new Go files, so the tracked-file count prose in wasm/verify is unchanged.

## README blurb

A **Camera & code scanning** bullet was added to "What's in the box", which
until now mentioned the camera only under Permissions. It names TakePhoto,
CameraView and OnBarcode with each host's detector, points to lesson 4.46, and
links `docs/platforms/native.md#scanning-codes`.

## Verified

- `go test ./...`: exit 0, 49 packages ok. `go vet` and `gofmt` are clean on
  the touched packages.
- **Rendered in the real wasm build.** The shots host was built into the
  scratchpad, and `shot.mjs` ran two throwaway action scripts that opened 4.46
  and fired the view's `listener_onBarcode` with `{value: "format\ntext"}`,
  the payload the runtime itself sends. Headless Chrome has no camera, so both
  views reported "unavailable" and the paste fallback showed. The refused-QR
  caption, the overlay frame, the ×2/×1 badges and "2 codes, 3 scans." all
  rendered as intended. The scripts were not added to `wasm/shots/scripts`,
  because they are not doc shots.
- **Not run** with a real camera on any device (added to N-184).

## Next

Closed: None. Declined: None. Raised: None. Deferred: None. Promoted: None.
Moved: None. Updated: N-184 (tutorial 4.46 on a device with a real camera).
Full list: `ai_docs/todo/next-list.md`.
