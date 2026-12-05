package verify

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/rohanthewiz/grmob/core"
)

// core.OnBarcode is implemented three times, in files that never compile with
// Go: a Kotlin analyzer over ML Kit, a Swift metadata output, and the browser
// runtime's BarcodeDetector loop. Each one restates, by hand:
//
//   - the two props a scanner carries, read by name;
//   - every format name in core.BarcodeFormats(), as the key of its table
//     from core's names to the platform's — a name missing there is a format
//     that a Go caller can ask for and that host silently never scans;
//   - the quiet window, core.BarcodeQuietMs, which decides when a code still
//     in view is reported again. Hosts that disagree would make the same app
//     fire its callback at different rates on different phones.
//
// The props are taken from a rendered scanner rather than restated, so a
// rename in camera.go fails this until every host follows.
func TestEveryHostScansTheFormatsCoreNames(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	n := core.CameraView(core.OnBarcode(func(core.Barcode) {})).Render(ctx)
	var scannerProps []string
	for _, k := range []string{"barcodes", "onBarcode"} {
		if _, ok := n.Props[k]; !ok {
			t.Fatalf("a scanner no longer carries %q; update this census and the hosts together", k)
		}
		scannerProps = append(scannerProps, k)
	}

	quiet := strconv.Itoa(core.BarcodeQuietMs)
	for _, host := range []struct {
		name string
		file string
		// quietRe matches the host's restatement of the quiet window with
		// its value as the first group.
		quietRe *regexp.Regexp
		// propsQuoted: the natives read props by quoted name. The browser
		// reads props.barcodes (unquoted) and the listener as
		// dataset.listener_onBarcode, which camera_test.mjs pins by driving
		// it; here it is held to the listener spelling.
		propsQuoted bool
	}{
		{"android", nativeFile("android", "app", "src", "main", "java", "com", "grmob", "runtime", "GrMobCameraView.kt"),
			regexp.MustCompile(`BARCODE_QUIET_MS = (\d+)L`), true},
		{"ios", nativeFile("ios", "GrMob", "Runtime", "GrMobCameraView.swift"),
			regexp.MustCompile(`barcodeQuietMs: Double = (\d+)`), true},
		{"web", nativeFile("wasm", "grmob-runtime.js"),
			regexp.MustCompile(`BARCODE_QUIET_MS = (\d+);`), false},
	} {
		raw, err := os.ReadFile(host.file)
		if err != nil {
			t.Fatalf("reading %s: %v", host.file, err)
		}
		src := string(raw)

		if host.propsQuoted {
			for _, k := range scannerProps {
				if !strings.Contains(src, strconv.Quote(k)) {
					t.Errorf("%s never reads the scanner prop %q", host.name, k)
				}
			}
		} else {
			for _, lit := range []string{"props.barcodes", "listener_onBarcode"} {
				if !strings.Contains(src, lit) {
					t.Errorf("%s never spells %s", host.name, lit)
				}
			}
		}

		// Each format as a table key: `"qr" to` (Kotlin), `"qr": [` (Swift),
		// `"qr": "` (the runtime's object literal). A key spelled anywhere
		// else in the file (a comment, say) would not scan anything.
		for _, f := range core.BarcodeFormats() {
			q := strconv.Quote(string(f))
			var key string
			switch host.name {
			case "android":
				key = q + " to "
			case "ios":
				key = q + ": ["
			default:
				key = q + ": \""
			}
			if !strings.Contains(src, key) {
				t.Errorf("%s's format table has no entry for %s (looked for %s)", host.name, q, key)
			}
		}

		m := host.quietRe.FindStringSubmatch(src)
		switch {
		case m == nil:
			t.Errorf("%s does not restate the quiet window as %s", host.name, host.quietRe)
		case m[1] != quiet:
			t.Errorf("%s's quiet window is %sms; core.BarcodeQuietMs is %s", host.name, m[1], quiet)
		}

		// The report every host sends is "format\ntext", which
		// parseBarcodePayload splits on the first newline.
		if !strings.Contains(src, `format + "\n" + text`) {
			t.Errorf("%s does not build its report as format + \"\\n\" + text", host.name)
		}
	}
}

// The bundled ML Kit artifact is what lets a scanner work with no Google Play
// services and offline on first launch; the unbundled one would build and
// then find nothing until a model download finished. See build.gradle.
func TestAndroidBundlesTheBarcodeModel(t *testing.T) {
	raw, err := os.ReadFile(nativeFile("android", "app", "build.gradle"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	if !strings.Contains(src, "'com.google.mlkit:barcode-scanning:") {
		t.Error("build.gradle does not depend on the bundled com.google.mlkit:barcode-scanning")
	}
	if strings.Contains(src, "'com.google.android.gms:play-services-mlkit-barcode-scanning") {
		t.Error("build.gradle depends on the unbundled scanner, whose model is a Play services download")
	}
}
