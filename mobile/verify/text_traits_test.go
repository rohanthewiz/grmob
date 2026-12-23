package verify

import (
	"testing"

	"github.com/rohanthewiz/grmob/core"
)

// core.Autocapitalize and core.Autocorrect on both native shells.
//
// The two props are spelled in four places that never compile together: core's
// constants, Compose's KeyboardOptions in Renderer.kt, the UIKit traits in
// GrMobTextInput.swift, and the web runtime (wasm/verify/runtime_test.mjs
// drives that one). A native that misspelled a value would fall through to
// its default without a word, and the field would go on capitalizing, which
// is the bug the props exist to fix and the one nobody notices until a typed
// URL fails. So this holds each native's mapping to core's exported values,
// read out of the source, as codeeditor_test.go does for the editor's own
// substitutions; see switchlabels_test.go for why reading source is the
// technique and what it costs.
//
// It also pins that each native reads the props on *every* field it draws
// with them: the UIKit line field and text area are two representables, and
// one that skipped the call would leave TextArea or Input alone ignoring
// the prop.
func TestBothNativesMapTheTextTraits(t *testing.T) {
	q := func(c core.Capitalization) string { return `"` + string(c) + `"` }

	pinExprs(t, nativeFile("android", "app", "src", "main", "java", "com", "grmob", "runtime", "Renderer.kt"),
		[]struct{ expr, why string }{
			{`node.stringProp("autocapitalize")`, "core.Autocapitalize travels as the autocapitalize prop"},
			{q(core.CapitalizeNone) + ` -> KeyboardCapitalization.None`, "none is the literal field's capitalization"},
			{q(core.CapitalizeSentences) + ` -> KeyboardCapitalization.Sentences`, "core's spelling of sentences"},
			{q(core.CapitalizeWords) + ` -> KeyboardCapitalization.Words`, "core's spelling of words"},
			{q(core.CapitalizeCharacters) + ` -> KeyboardCapitalization.Characters`, "core's spelling of characters"},
			{`node.stringProp("autocorrect") == "off"`, `core.Autocorrect(false) travels as "autocorrect": "off"`},
			{`autoCorrectEnabled = if`, "the autocorrect flag is Compose's only switch for it"},
			{`GrMobLiteralKeyboard(literal = node.stringProp("autocorrect") == "off")`,
				"that switch alone does not stop Gboard replacing a word on space"},
		})
	// The half Compose has no option for (N-194): the input type that asks for
	// no corrections, on core's literal fields and on every code editor.
	pinExprs(t, nativeFile("android", "app", "src", "main", "java", "com", "grmob", "runtime", "GrMobLiteralKeyboard.kt"),
		[]struct{ expr, why string }{
			{`request.createInputConnection(info).also { info.addNoSuggestions() }`,
				"added before the field fills the EditorInfo in, the flag is overwritten"},
			{`inputType = inputType or InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS`,
				"the flag Gboard heeds; a missing AUTO_CORRECT is only a plain field"},
		})
	pinExprs(t, nativeFile("android", "app", "src", "main", "java", "com", "grmob", "runtime", "GrMobCodeEditor.kt"),
		[]struct{ expr, why string }{
			{`GrMobLiteralKeyboard(literal = true)`, "a keyboard that corrects source corrupts it"},
		})

	pinExprs(t, nativeFile("ios", "GrMob", "Runtime", "GrMobTextInput.swift"),
		[]struct{ expr, why string }{
			{`case ` + q(core.CapitalizeNone) + `: return .none`, "none is the literal field's capitalization"},
			{`case ` + q(core.CapitalizeWords) + `: return .words`, "core's spelling of words"},
			{`case ` + q(core.CapitalizeCharacters) + `: return .allCharacters`, "core's spelling of characters"},
			{`default: return .sentences`, "an absent prop is UIKit's own default, so a field that stops asking gets it back"},
			{`let literal = autocorrect == "off"`, `core.Autocorrect(false) travels as "autocorrect": "off"`},
			{`autocorrectionType = literal ? .no : .default`, "autocorrect is the rewrite the prop is named for"},
			{`spellCheckingType = literal ? .no : .default`, "the spell checker flags a literal string as a misspelling"},
			{`smartQuotesType = literal ? .no : .default`, "a smart quote is a character no URL or shell accepts"},
			{`smartDashesType = literal ? .no : .default`, "a smart dash turns -- into an em dash"},
			{`field.applyGrMobTextTraits(autocapitalize:`, "the line field (Input, InputPassword) applies the traits"},
			{`view.applyGrMobTextTraits(autocapitalize: node.stringProp("autocapitalize")`, "the text area applies the traits"},
		})
}
