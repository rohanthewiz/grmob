package core

import "testing"

// core.Autocapitalize writes HTML's spelling of its kind, and the default
// writes nothing, so a tree that never asks is unchanged.
func TestAutocapitalizePropIsWrittenOnlyWhenAsked(t *testing.T) {
	ctx := NewContext()
	ctx.BeginRenderPass()
	for kind, want := range map[Capitalization]string{
		CapitalizeNone:       "none",
		CapitalizeSentences:  "sentences",
		CapitalizeWords:      "words",
		CapitalizeCharacters: "characters",
	} {
		n := Input("", "", func(string) {}, Autocapitalize(kind)).Render(ctx)
		if n.Props["autocapitalize"] != want {
			t.Errorf("Autocapitalize(%q): prop = %v, want %q", kind, n.Props["autocapitalize"], want)
		}
	}
	plain := Input("", "", func(string) {}, Autocapitalize(CapitalizeDefault)).Render(ctx)
	if _, ok := plain.Props["autocapitalize"]; ok {
		t.Error("the default capitalization should write no prop")
	}
}

// core.Autocorrect(false) writes "off", and true, the platform's default,
// writes nothing. The wire value is a string so a missing prop can never read
// as "off": see Autocorrect's doc.
func TestAutocorrectPropIsWrittenOnlyWhenOff(t *testing.T) {
	ctx := NewContext()
	ctx.BeginRenderPass()
	for _, n := range []*Node{
		Input("", "", func(string) {}, Autocorrect(false)).Render(ctx),
		InputPassword("", "", func(string) {}, Autocorrect(false)).Render(ctx),
		TextArea("", func(string) {}, 3, Autocorrect(false)).Render(ctx),
	} {
		if n.Props["autocorrect"] != "off" {
			t.Errorf("%s: autocorrect = %v, want off", n.Type, n.Props["autocorrect"])
		}
	}
	on := Input("", "", func(string) {}, Autocorrect(true)).Render(ctx)
	if _, ok := on.Props["autocorrect"]; ok {
		t.Error("Autocorrect(true) should write no prop")
	}
}

// The traits sit beside core.Keyboard on one field without disturbing it, in
// the combination a field for a URL or a host name asks for.
func TestTextTraitsComposeWithTheKeyboard(t *testing.T) {
	ctx := NewContext()
	ctx.BeginRenderPass()
	n := Input("", "", func(string) {},
		Keyboard(KeyboardURL), Autocapitalize(CapitalizeNone), Autocorrect(false)).Render(ctx)
	for key, want := range map[string]string{"keyboard": "url", "autocapitalize": "none", "autocorrect": "off"} {
		if n.Props[key] != want {
			t.Errorf("%s = %v, want %q", key, n.Props[key], want)
		}
	}
}
