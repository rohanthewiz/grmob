package canvasfixture

import "testing"

// The table is not vacuous: every case draws something, and the two ending
// cases stop where they should.
func TestCasesDrawAndStop(t *testing.T) {
	stops := map[string]int{"truncated operation": 1, "unknown opcode": 1}
	for _, c := range Cases() {
		w := WantFor(c)
		if len(w.Calls) == 0 {
			t.Errorf("%s draws nothing", c.Name)
		}
		if n, ok := stops[c.Name]; ok && len(w.Calls) != n {
			t.Errorf("%s: %d calls, want %d", c.Name, len(w.Calls), n)
		}
	}
}

// The text table reaches both verdicts, with and without a mirror, and a
// mirrored case agrees with its unmirrored twin: same verdict, reflected
// left edge.
func TestTextCasesReachBothPlaces(t *testing.T) {
	seen := map[[2]bool]bool{}
	byName := map[string]TextCase{}
	for _, c := range TextCases() {
		byName[c.Name] = c
		w := TextWantFor(c)
		seen[[2]bool{c.Mirror, w.Fallback}] = true
	}
	for _, k := range [][2]bool{{false, false}, {false, true}, {true, false}, {true, true}} {
		if !seen[k] {
			t.Errorf("no case with mirror=%v, fallback=%v", k[0], k[1])
		}
	}
	for _, pair := range [][2]string{
		{"room past the tip", "room past the tip, mirrored"},
		{"no room past the tip: inside", "no room past the tip, mirrored"},
		{"negative: no room before the tip, inside", "negative, mirrored: inside"},
		{"fit, the letterbox is room", "fit, mirrored"},
	} {
		a, b := byName[pair[0]], byName[pair[1]]
		wa, wb := TextWantFor(a), TextWantFor(b)
		if wa.Fallback != wb.Fallback || wb.Left != a.BoxW-(wa.Left+a.Width) {
			t.Errorf("%s vs %s: %+v and %+v are not mirror images", pair[0], pair[1], wa, wb)
		}
	}
	// The cases the comments name.
	for name, want := range map[string]bool{
		"room past the tip":                        false,
		"no room past the tip: inside":             true,
		"exactly fits past the tip":                false,
		"wider than the bar and the room past it":  false,
		"negative: room before the tip":            false,
		"negative: no room before the tip, inside": true,
		"no fallback overruns":                     false,
		"middle, falls back to start, no span":     true,
		"fit, the letterbox is room":               false,
	} {
		if got := TextWantFor(byName[name]).Fallback; got != want {
			t.Errorf("%s: fallback = %v, want %v", name, got, want)
		}
	}
}
