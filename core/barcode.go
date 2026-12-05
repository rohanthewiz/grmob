package core

import (
	"slices"
	"strings"
)

// Scanning codes from a live viewfinder: OnBarcode turns a CameraView into a
// barcode and QR scanner. The host's own detector reads the preview's frames
// and reports each code it finds; nothing crosses into Go until there is a
// code to report.
//
//	core.CameraView(cam,
//	    core.OnBarcode(func(code core.Barcode) {
//	        link.Set(code.Text)
//	        scanning.Set(false) // done: release the camera
//	    }, core.BarcodeQR),
//	    core.CameraActive(scanning.Get()),
//	)
//
// Each host runs its platform's detector, on the frames the preview is
// already drawing:
//
//	host     detector                                  frames
//	Android  ML Kit barcode scanning (bundled model)   a CameraX ImageAnalysis
//	                                                   use case beside Preview
//	iOS      AVCaptureMetadataOutput                   the preview's session
//	Browser  the Shape Detection API's BarcodeDetector the <video>, ~4 a second
//	htmlout  none: a static document has no camera
//
// # Why on the host, and not a Go decoder over captured stills
//
// The alternative was always available: Capture a still every so often and
// decode it in Go (a pure-Go reader such as gozxing). It was not taken because
// every cost of it lands on the person holding the phone. A still is a full
// photo pipeline per attempt (on iOS each one plays the shutter sound, which
// cannot be turned off), so the loop runs at one or two attempts a second at
// best, and a code the camera has not quite focused on is missed until the
// next attempt. The platform detectors run on every preview frame, against
// the raw image rather than a re-encoded JPEG, and are what the system camera
// apps themselves use. Go hears about a code and nothing else.
//
// # When a code is reported
//
// A code is reported when it comes into view. One that stays in view is not
// reported again; it is reported anew only after it has been out of view for
// a second (BarcodeQuietMs), so pointing at a code once is one callback, and
// pointing away and back is two. That rule is the hosts', applied before
// anything crosses the bridge: a detector sees the same code on every frame,
// and a render pass per frame would be thirty passes a second for nothing.
// Two different codes in view at once are two reports.
//
// A screen that wants one code — a pairing link, a ticket — turns the view
// inactive (or takes it out of the layout) in the callback. A report may
// still arrive from a frame the host had in flight; the callback should not
// assume it runs once.
//
// # Formats
//
// The formats are the intersection every host can read; BarcodeFormats lists
// them. OnBarcode with no formats scans for all of them, but naming the ones
// wanted is both faster (a detector checks fewer symbologies per frame) and
// safer (a QR-only screen cannot be fed a product barcode by accident). A
// host spells a format it read in a way this list does not know only if its
// platform added one, and such a code is dropped rather than misnamed.
//
// # When a host cannot scan
//
// A browser without BarcodeDetector (Firefox, desktop Safari) shows the
// preview and reports "unsupported" once through OnError; nothing else on the
// screen changes, so the overlay can say to type or paste instead. The
// natives always can scan when their preview runs.

// BarcodeFormat names a barcode symbology.
type BarcodeFormat string

const (
	// BarcodeQR is a QR code: the square, two-dimensional code a link or a
	// pairing token travels in.
	BarcodeQR BarcodeFormat = "qr"
	// BarcodeAztec is the two-dimensional code on boarding passes and
	// transit tickets.
	BarcodeAztec BarcodeFormat = "aztec"
	// BarcodeDataMatrix is the small square code on parts and packaging.
	BarcodeDataMatrix BarcodeFormat = "datamatrix"
	// BarcodePDF417 is the stacked code on driving licences and shipping
	// labels.
	BarcodePDF417 BarcodeFormat = "pdf417"
	// BarcodeEAN13 is the retail product code outside North America (and
	// UPC-A with a leading zero, which some hosts report it as).
	BarcodeEAN13 BarcodeFormat = "ean13"
	// BarcodeEAN8 is EAN-13's short form, for small packages.
	BarcodeEAN8 BarcodeFormat = "ean8"
	// BarcodeUPCA is the North American retail product code.
	BarcodeUPCA BarcodeFormat = "upca"
	// BarcodeUPCE is UPC-A's compressed form.
	BarcodeUPCE BarcodeFormat = "upce"
	// BarcodeCode128 is the dense alphanumeric code on shipping labels.
	BarcodeCode128 BarcodeFormat = "code128"
	// BarcodeCode39 is the older alphanumeric code on badges and parts.
	BarcodeCode39 BarcodeFormat = "code39"
	// BarcodeCode93 is Code 39's denser successor.
	BarcodeCode93 BarcodeFormat = "code93"
	// BarcodeITF is Interleaved 2 of 5, numeric, on cartons.
	BarcodeITF BarcodeFormat = "itf"
	// BarcodeCodabar is the numeric code on library books and blood bags.
	BarcodeCodabar BarcodeFormat = "codabar"
)

// BarcodeFormats lists every BarcodeFormat, for OnBarcode's "all" and for the
// census that holds each host to the vocabulary (mobile/verify, wasm/verify).
func BarcodeFormats() []BarcodeFormat {
	return []BarcodeFormat{
		BarcodeQR, BarcodeAztec, BarcodeDataMatrix, BarcodePDF417,
		BarcodeEAN13, BarcodeEAN8, BarcodeUPCA, BarcodeUPCE,
		BarcodeCode128, BarcodeCode39, BarcodeCode93, BarcodeITF, BarcodeCodabar,
	}
}

// BarcodeQuietMs is how long a code must be out of view before the hosts
// report it again. Restated by each host (they never compile with Go); the
// census in mobile/verify holds them to this value.
const BarcodeQuietMs = 1000

// Barcode is one code a CameraView found.
type Barcode struct {
	// Format is the symbology the host read it as.
	Format BarcodeFormat
	// Text is the code's content as text: a URL, a product number, a
	// pairing link. A code whose bytes are not text (rare: a binary QR) is
	// reported with whatever text the platform's detector made of it.
	Text string
}

// OnBarcode makes the viewfinder a scanner: fn runs with each code the host
// finds in the preview, in the formats named (all of BarcodeFormats when none
// are). See the top of barcode.go for when a code is reported, and why the
// detection runs on the host.
//
// fn runs on the event path like any other handler, so it may Set state; the
// pass that follows renders the result.
func OnBarcode(fn func(Barcode), formats ...BarcodeFormat) CameraProp {
	return cameraFunc(func(c *CameraNode) {
		c.OnBarcode = fn
		c.BarcodeFormats = formats
	})
}

// barcodeFormatsProp spells the formats for the wire: a comma-separated list
// in BarcodeFormats order, unknown names dropped and repeats folded. A fixed
// order keeps the prop's value stable across passes (so the diff sends no
// update when nothing changed) and lets the hosts compare it as a string to
// decide whether to rebuild their detector.
func barcodeFormatsProp(formats []BarcodeFormat) string {
	all := BarcodeFormats()
	if len(formats) == 0 {
		formats = all
	}
	var out []string
	for _, f := range all {
		if slices.Contains(formats, f) {
			out = append(out, string(f))
		}
	}
	return strings.Join(out, ",")
}

// parseBarcodePayload decodes a host's report: the format, a newline, then
// the text. A newline rather than JSON because every host builds the string
// by concatenation with nothing to escape, and the format can never contain
// one; the text keeps any newlines of its own, since only the first one
// splits. A report with an unknown format, or one the view did not ask for,
// is refused, so a callback never sees a format it cannot name.
func parseBarcodePayload(payload string, wanted string) (Barcode, bool) {
	format, text, ok := strings.Cut(payload, "\n")
	if !ok || text == "" {
		return Barcode{}, false
	}
	f := BarcodeFormat(format)
	if !slices.Contains(BarcodeFormats(), f) {
		return Barcode{}, false
	}
	if !slices.Contains(strings.Split(wanted, ","), format) {
		return Barcode{}, false
	}
	return Barcode{Format: f, Text: text}, true
}
