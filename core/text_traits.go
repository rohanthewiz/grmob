package core

// Capitalization is which letters the software keyboard capitalizes for the
// person typing: the shift it turns on by itself, not a rewrite of the value.
//
// # Why a prop
//
// Every platform capitalizes some typed text unless told otherwise, and the
// platforms disagree about which. iOS's UIKit fields and a mobile browser's
// text <input> start each sentence with a capital. Compose's text fields
// capitalize nothing. That is the right guess for a message and the wrong
// one for a URL, a host name, a user name or a code, where "Cats://pair"
// is a different string from "cats://pair" or no longer parses. Before this
// prop the only fields that turned it off were core.CodeEditor's, which
// hard-codes it; an Input had no way to ask.
//
// # Not a transform
//
// Like core.Keyboard, it is a hint to the keyboard. The person can still
// press shift, a hardware keyboard ignores it, and a paste arrives as it was
// copied. A field that needs a case (a code that must be upper case) changes
// the value in its OnChange. Lesson 2.3's capitalize-words field does exactly
// that, and it works with any keyboard.
type Capitalization string

const (
	// CapitalizeDefault leaves the platform's own behaviour: sentences on
	// iOS and in a mobile browser, none on Android. It writes no prop, so a
	// tree that never asks is unchanged.
	CapitalizeDefault Capitalization = ""
	// CapitalizeNone turns the automatic shift off: for URLs, host names,
	// user names, codes, anything typed literally.
	CapitalizeNone Capitalization = "none"
	// CapitalizeSentences shifts the first letter of each sentence.
	CapitalizeSentences Capitalization = "sentences"
	// CapitalizeWords shifts the first letter of each word: names, titles.
	CapitalizeWords Capitalization = "words"
	// CapitalizeCharacters shifts every letter: a licence plate, a postcode.
	CapitalizeCharacters Capitalization = "characters"
)

// Autocapitalize asks a text field (Input, InputPassword, TextArea) to have
// the keyboard capitalize as the kind says. It travels as the
// "autocapitalize" prop, whose values are HTML's own spellings, and
// NumericInput ignores it.
//
//	core.Input(host, "desk.example.ts.net", setHost,
//	    core.Keyboard(core.KeyboardURL),
//	    core.Autocapitalize(core.CapitalizeNone),
//	    core.Autocorrect(false))
//
// Each host maps it to its own control:
//
//	iOS       UITextInputTraits.autocapitalizationType   .none .sentences .words .allCharacters
//	Android   KeyboardOptions.capitalization             None Sentences Words Characters
//	web       the autocapitalize attribute               none sentences words characters
func Autocapitalize(kind Capitalization) BehaviorProp {
	return behaviorFunc(func(_ *Context, n *Node) {
		if kind == CapitalizeDefault {
			return
		}
		if n.Props == nil {
			n.Props = map[string]any{}
		}
		n.Props["autocapitalize"] = string(kind)
	})
}

// Autocorrect(false) asks a text field (Input, InputPassword, TextArea) to
// leave what is typed alone: no autocorrect, no spell-check suggestions, and
// on iOS no smart quotes or smart dashes. Autocorrect(true) is the platform's
// default and writes nothing, so a caller can pass a flag through:
//
//	core.Autocorrect(!literal)
//
// # Why one switch for four platform settings
//
// Autocorrect, the spell checker, smart quotes and smart dashes are separate
// settings on iOS, but all four change or flag a literal string the same
// way. Autocorrect can swap a host name it does not know for a dictionary
// word, the spell checker underlines one as a misspelling, smart quotes turn ' into a curly
// quote that no shell or URL accepts, and smart dashes turn "--" into an em
// dash. A field where one of them is wrong is a field where all of them are.
// That is the set core.CodeEditor turns off for the same reason.
//
// On the wire it is "autocorrect": "off", HTML's spelling, and nothing at
// all when on. A bool on the wire would make a missing prop read as false,
// so a host that checked it carelessly would turn autocorrect off on every
// field.
//
//	iOS       autocorrectionType, spellCheckingType, smartQuotesType, smartDashesType = .no
//	Android   KeyboardOptions.autoCorrectEnabled = false, and
//	          InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS
//	web       autocorrect="off" spellcheck="false"
//
// A Compose field has only the autocorrect flag: no spell-check or smart
// punctuation setting. Leaving that flag out is not a request to stop, and
// Gboard went on replacing words without it, so the Android shell adds the
// input type that is one. The suggestion strip goes with it, as it does on iOS.
func Autocorrect(on bool) BehaviorProp {
	return behaviorFunc(func(_ *Context, n *Node) {
		if on {
			return
		}
		if n.Props == nil {
			n.Props = map[string]any{}
		}
		n.Props["autocorrect"] = "off"
	})
}
