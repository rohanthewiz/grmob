package core

import (
	"testing"
)

// The format list is the vocabulary every host is held to, so it must name
// exactly the constants barcode.go declares: a constant left out of
// BarcodeFormats would be accepted by OnBarcode yet never asked of any host.
func TestBarcodeFormatsMatchTheDeclaredConstants(t *testing.T) {
	requireExactEnum(t, "barcode.go", "BarcodeFormat", "BarcodeFormats()", BarcodeFormats())
}

// A plain viewfinder carries no scanner props, so its wire shape (and every
// host's work) is unchanged by the feature existing.
func TestCameraViewWithoutOnBarcodeCarriesNoScannerProps(t *testing.T) {
	_, n := cameraPass(NewContext())
	for _, k := range []string{"barcodes", "onBarcode"} {
		if _, ok := n.Props[k]; ok {
			t.Errorf("a viewfinder with no OnBarcode carries %q", k)
		}
	}
}

// The formats travel as one stable string: canonical order whatever order
// the caller named them in, repeats folded, unknown names dropped, and no
// names at all meaning every format.
func TestBarcodeFormatsPropIsCanonical(t *testing.T) {
	for _, c := range []struct {
		in   []BarcodeFormat
		want string
	}{
		{[]BarcodeFormat{BarcodeQR}, "qr"},
		{[]BarcodeFormat{BarcodeEAN13, BarcodeQR, BarcodeQR}, "qr,ean13"},
		{[]BarcodeFormat{"hologram", BarcodeCode128}, "code128"},
		{nil, "qr,aztec,datamatrix,pdf417,ean13,ean8,upca,upce,code128,code39,code93,itf,codabar"},
	} {
		if got := barcodeFormatsProp(c.in); got != c.want {
			t.Errorf("barcodeFormatsProp(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

// A host's report reaches the callback decoded; a malformed one, an unknown
// format and a format the view did not ask for never do.
func TestOnBarcodeDecodesTheHostsReport(t *testing.T) {
	ctx := NewContext()
	var got []Barcode
	_, n := cameraPass(ctx, OnBarcode(func(b Barcode) { got = append(got, b) }, BarcodeQR))
	if n.Props["barcodes"] != "qr" {
		t.Fatalf("barcodes = %v, want \"qr\"", n.Props["barcodes"])
	}
	id, ok := n.Props["onBarcode"].(string)
	if !ok || id == "" {
		t.Fatalf("onBarcode = %v, want a callback id", n.Props["onBarcode"])
	}

	// The text keeps its own newlines: only the first one splits.
	ctx.TriggerTextCallback(id, "qr\ncats://pair?u=x\nsecond line")
	ctx.TriggerTextCallback(id, "qr")               // no separator
	ctx.TriggerTextCallback(id, "qr\n")             // nothing scanned
	ctx.TriggerTextCallback(id, "hologram\nwhat")   // a format core does not know
	ctx.TriggerTextCallback(id, "ean13\n012345678") // known, but not asked for

	if len(got) != 1 {
		t.Fatalf("callback ran %d times (%v), want once", len(got), got)
	}
	if got[0].Format != BarcodeQR || got[0].Text != "cats://pair?u=x\nsecond line" {
		t.Errorf("got %+v", got[0])
	}
}

// The callback id is re-registered every pass (ids are positional), and the
// formats prop stays the same string, so a re-render sends the host nothing
// new to rebuild its detector over.
func TestOnBarcodeIsStableAcrossPasses(t *testing.T) {
	ctx := NewContext()
	scan := OnBarcode(func(Barcode) {}, BarcodeEAN13, BarcodeQR)
	_, first := cameraPass(ctx, scan)
	_, second := cameraPass(ctx, scan)
	if first.Props["barcodes"] != second.Props["barcodes"] {
		t.Errorf("barcodes moved between passes: %v → %v", first.Props["barcodes"], second.Props["barcodes"])
	}
	if _, ok := second.Props["onBarcode"].(string); !ok {
		t.Error("the second pass lost its onBarcode id")
	}
}
