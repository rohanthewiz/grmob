package verify

import (
	"strings"
	"testing"
)

// core.CodeEditor's host contract, on both native shells.
//
// # Why this file exists at all
//
// The editor is the node whose correctness is least in Go. Go decides the
// colours and nothing else: the buffer belongs to the host, the caret belongs
// to the host, and the three rules that make a controlled editor usable — the
// echo guard, the per-line stale rule, the command epoch — are decisions each
// host makes in its own language against its own text control.
//
// The web half has a real test (wasm/verify/codeeditor_test.mjs, which drives
// the runtime against the harness DOM). The iOS half type-checks under
// ios/verify against the real iOS SDK, which says the calls exist and not that
// they are made in the right order. The Kotlin half compiles under
//
// android/verify/sources.sh, which type-checks the whole com.grmob.runtime
// package against the classpath gradle resolves, with the Compose compiler
// plugin. That needs an Android SDK and a populated gradle cache but no NDK and
// no gomobile — the runtime package imports nothing from the bound .aar — so it
// runs on an ordinary checkout, and it is not part of `go test ./...` only
// because it is a shell script over a JVM toolchain.
//
// So what is held here is the shape of the contract, read out of the source. It
// is a weaker instrument than a test that drives the code, and it is the
// strongest one available for the claim "all four hosts implement the same
// rule". mapview_test.go carries the same argument at length; see
// switchlabels_test.go for why reading source is the technique and what it
// costs.

var (
	swiftCodeEditor  = nativeFile("ios", "GrMob", "Runtime", "GrMobCodeEditor.swift")
	kotlinCodeEditor = nativeFile("android", "app", "src", "main", "java", "com",
		"grmob", "runtime", "GrMobCodeEditor.kt")
)

// pinExprs asserts that each expression appears in the file, naming why.
//
// valuesIn rather than codeIn: most of what is pinned below is a call with a
// *prop name* in it — `node.boolProp("readOnly")`, `if text == "\n"` — and the
// literal is as much the subject as the call is. Blanking literals would leave
// several of these matching a call to the same function about some other prop.
// Comments are still blanked, which is the part that matters: a note saying a
// host guards its echoes must not satisfy a check that it does.
func pinExprs(t *testing.T, file string, pins []struct{ expr, why string }) {
	t.Helper()
	src := valuesIn(t, file)
	for _, pin := range pins {
		if !strings.Contains(src, pin.expr) {
			t.Errorf("%s: %q not found — %s", file, pin.expr, pin.why)
		}
	}
}

// Rule 1: the echo guard, which is what makes a controlled buffer typeable.
//
// Every host keeps a TextEditLedger (GrMobTextEdits) of the edits it has sent
// Go, each under a sequence number and the rewrite epoch it had adopted, and
// reads Go's editSeq/editEpoch stamps (core/text_edit.go) to tell its own
// edit coming back from Go speaking for itself. An echo must be dropped —
// applying it would move the caret to the end mid-typing. A rewrite must land
// even mid-typing, with the typing still in flight replayed onto it. And the
// buffer is Go's outright while the editor is not focused.
//
// This is the contract core.TextArea's field lives under; the point of
// pinning it here is that a new node type had to restate it. It restated the
// value queue until the editors joined the protocol, and a host that still
// sent through textChanged would put edits on the wire with no sequence, so
// Go could not drop the stale ones.
func TestBothNativeCodeEditorsGuardTheirEchoes(t *testing.T) {
	pinExprs(t, swiftCodeEditor, []struct{ expr, why string }{
		{"private var ledger = TextEditLedger()",
			"the edits sent upstream and not yet acknowledged"},
		{`editSeq: node.intProp("editSeq")`,
			"Go's ack reaches the coordinator"},
		{"ledger.upstream(value, ack: editSeq, goEpoch: editEpoch, local: local,",
			"Go's stamps, not the value, decide echo versus rewrite"},
		{"ledger.sent(runtime.textEdited(onChange, value, epoch: ledger.epoch), value)",
			"every edit leaves sequenced and at the adopted epoch"},
		{"guard textView.isFirstResponder else {",
			"the buffer is the host's while focused and Go's otherwise"},
	})
	pinExprs(t, kotlinCodeEditor, []struct{ expr, why string }{
		{"val ledger = remember { TextEditLedger(upstream, editEpoch) }",
			"the edits sent upstream and not yet acknowledged"},
		{"ledger.upstream(upstream, editSeq, editEpoch, local.text, stamped)",
			"Go's stamps, not the value, decide echo versus rewrite"},
		{"ledger.sent(runtime.textEdited(onChange, next.text, ledger.epoch), next.text)",
			"every edit leaves sequenced and at the adopted epoch"},
		{"if (!focused) {",
			"the buffer is the host's while focused and Go's otherwise"},
	})
}

// Rule 2: decoration is advisory and PER LINE.
//
// Each host compares a row's concatenated text with the line under it and
// paints only where the two agree. The comparison is the whole rule, and the
// failure it prevents is specific: Go is a keystroke behind for a few
// milliseconds after every keypress, so its rows describe the text as it was
// *before* the key. A host that painted them anyway would show the user the
// previous line while they type the current one.
//
// The other half is that decoration never runs the other way. Nothing here may
// write a row's text into the buffer, which is why each host's paint path is an
// attribute or span operation rather than an assignment of text.
func TestBothNativeCodeEditorsSkipAStaleRow(t *testing.T) {
	pinExprs(t, swiftCodeEditor, []struct{ expr, why string }{
		{"guard decorated == lineText else { return }",
			"a row that no longer describes its line is skipped, not painted"},
		{"storage.setAttributes(",
			"the colours are attributes over the existing characters; assigning " +
				"attributedText would rebuild the storage and move the caret"},
	})
	pinExprs(t, kotlinCodeEditor, []struct{ expr, why string }{
		{"if (runs == null || runsText(runs) != line) {",
			"a row that no longer describes its line is skipped, not painted"},
		{"OffsetMapping.Identity",
			"the transformation is a colouring: it adds spans and never a " +
				"character, so visual offset N is buffer offset N"},
		{"if ('\\t' !in text.text) return TransformedText(styled, OffsetMapping.Identity)",
			"Identity is kept for every buffer without a literal tab; only a tab, " +
				"which Compose draws one space wide, earns characters and a mapping"},
		{"return GrMobTabStops.expand(styled, tabStops)",
			"a buffer with a tab is drawn to its tab stops through a real offset " +
				"mapping, so caret and selection stay in buffer units"},
		{"visualTransformation = transformation",
			"the colours go through the transformation, never through the " +
				"TextFieldValue — which is what keeps an IME composition alive"},
	})
}

// Rule 3: commands are epoch-stamped props, and an editor that was not there
// when one was issued missed it.
//
// The epoch guard has two arms and they are different failures. Re-running on
// an unchanged epoch is the ordinary one — an update-props patch carries the
// whole props map, so an editor re-rendered for its value would re-run whatever
// command was last issued. Running on *first sight* is the subtle one, and it
// is where an editor deliberately differs from a focus command: a focus command
// re-fires on a field that mounts while it is the target (that is what makes
// "push a screen and put the cursor in its search box" work), and an editor
// command must not, or returning to a screen would re-indent its buffer.
func TestBothNativeCodeEditorsAdoptAStandingEpochWithoutRunningIt(t *testing.T) {
	pinExprs(t, swiftCodeEditor, []struct{ expr, why string }{
		{"guard let last = lastEpoch else {",
			"the first pass records the epoch and runs nothing"},
		{"guard epoch != 0, epoch != last else { return }",
			"epoch 0 is Go's 'never issued' sentinel, and an unchanged epoch is not news"},
	})
	pinExprs(t, kotlinCodeEditor, []struct{ expr, why string }{
		{"if (previous == null || editorEpoch == 0 || editorEpoch == previous) {",
			"the first pass records the epoch and runs nothing, epoch 0 is the " +
				"'never issued' sentinel, and an unchanged epoch is not news"},
	})
}

// The four settings that corrupt source, refused on both hosts.
//
// Each one of these rewrites what the user typed: autocorrect changes
// identifiers, capitalization capitalises the first keyword of every line,
// smart quotes turn " into a curly quote that no compiler accepts, and smart
// dashes turn -- into an em dash. They are on by default in both platforms'
// text controls, so every one of them has to be turned off by name.
//
// Compose has two of the four rather than four: KeyboardOptions carries
// autoCorrect and capitalization, and Android's IME has no smart-quote or
// smart-dash substitution to refuse.
func TestBothNativeCodeEditorsRefuseTheSubstitutions(t *testing.T) {
	pinExprs(t, swiftCodeEditor, []struct{ expr, why string }{
		{"textView.autocorrectionType = .no", "autocorrect rewrites identifiers"},
		{"textView.autocapitalizationType = .none", "every line would start with a capital"},
		{"textView.smartQuotesType = .no", `" would become a curly quote no compiler accepts`},
		{"textView.smartDashesType = .no", "-- would become an em dash"},
	})
	pinExprs(t, kotlinCodeEditor, []struct{ expr, why string }{
		{"autoCorrectEnabled = false", "autocorrect rewrites identifiers"},
		{"capitalization = KeyboardCapitalization.None", "every line would start with a capital"},
	})
}

// Tab and Return, the two keys a programmer's editor takes away from the
// platform, and the one place the two hosts legitimately differ about *where*.
//
// Tab would otherwise move focus out of the editor, which makes indenting
// impossible. Return would insert a bare newline at column zero, which
// un-indents every block as it is written.
//
// iOS catches both in shouldChangeTextIn, because UIKit routes a hardware Tab
// and every Return through it. Compose does not: an IME inserts a newline
// through the text input session and never as a key event, so a key handler
// would auto-indent on a tablet with a keyboard and nowhere else. The Compose
// host therefore catches Tab as a key and Return on the value.
func TestBothNativeCodeEditorsOwnTabAndReturn(t *testing.T) {
	pinExprs(t, swiftCodeEditor, []struct{ expr, why string }{
		{`if text == "\n" {`, "Return copies the previous line's indentation"},
		{`if text == "\t" {`, "Tab inserts an indent rather than moving focus"},
		{"private func leadingWhitespace(before location: Int",
			"what Return copies: the indentation of the line the caret is in"},
	})
	pinExprs(t, kotlinCodeEditor, []struct{ expr, why string }{
		{"commit(autoIndent(buffer, next, indentUnit(tabSize)))",
			"Return is caught on the value, so a soft keyboard's newline is " +
				"auto-indented too"},
		{"event.key != Key.Tab", "Tab is caught as a key: no soft keyboard has one"},
		{"if (caret <= 0 || next.text[caret - 1] != '\\n') return next",
			"the narrow test for 'a newline was just inserted'"},
	})
}

// The selection crosses as UTF-8 byte offsets, which is the unit
// core.OnSelectionChange promises and the one thing all four hosts can agree
// on. Each host counts something else natively — UTF-16 on Android, UTF-16 on
// the DOM, String.Index on iOS — so each has to convert, and a host that
// skipped the conversion would report offsets that are right for ASCII and
// silently wrong for every accented character on screen.
func TestBothNativeCodeEditorsReportSelectionInBytes(t *testing.T) {
	pinExprs(t, swiftCodeEditor, []struct{ expr, why string }{
		{"private func utf8Offset(in text: String, utf16Offset: Int) -> Int",
			"UIKit counts UTF-16 code units; the wire carries bytes"},
		{"text.utf8.distance(from: text.utf8.startIndex, to: index)", "the conversion itself"},
	})
	pinExprs(t, kotlinCodeEditor, []struct{ expr, why string }{
		{"internal fun utf8Offset(text: String, offset: Int): Int",
			"Compose counts UTF-16 chars; the wire carries bytes"},
		{"toByteArray(Charsets.UTF_8).size", "the conversion itself"},
	})
}

// readOnly is not disabled, on either host.
//
// A disabled control is inert and greyed and is skipped by assistive
// technology's traversal; a read-only code block is *content* — the user is
// meant to read it, select it and copy out of it. core.ReadOnly's doc says so
// and this is the pair of lines that make it true on the phones. A host that
// implemented readOnly as disabled would ship a code block nobody can copy from,
// which is a screenshot.
func TestBothNativeCodeEditorsTreatReadOnlyAsNotDisabled(t *testing.T) {
	pinExprs(t, swiftCodeEditor, []struct{ expr, why string }{
		{`view.textView.isEditable = !node.boolProp("readOnly")`,
			"isEditable, not isUserInteractionEnabled: a read-only buffer still selects"},
	})
	pinExprs(t, kotlinCodeEditor, []struct{ expr, why string }{
		{"readOnly = readOnly", "BasicTextField's own read-only state"},
		{"enabled = !node.isDisabled()",
			"enabled tracks core.Disabled alone, so a read-only editor is still focusable"},
	})
}

// A read-only buffer is not a Tab stop and does not read as a field.
//
// The web takes a read-only textarea out of the Tab order (tabindex="-1") and
// iOS's non-editable UITextView reads as static text. Compose has neither
// spelling. Its canFocus is all or nothing, so a gate that a pointer press or
// Go's focus command opens stands in for tabindex. Compose 1.7 also reports
// every BasicTextField as editable (it tests IsEditable for presence, not
// value), so TalkBack said "Editing" on every tutorial code block; the field's
// semantics are replaced with its text when read-only.
func TestReadOnlyCodeEditorLeavesTheTabOrderOnCompose(t *testing.T) {
	pinExprs(t, kotlinCodeEditor, []struct{ expr, why string }{
		{".focusProperties { canFocus = !inert && (!readOnly || gate.open) }",
			"Tab and Shift+Tab skip a read-only buffer, as tabindex=-1 does"},
		{"if (initial.changes.any { it.pressed }) gate.open = true",
			"a press still focuses it, so it can still be selected and copied"},
		{"if (!state.isFocused) gate.open = false",
			"the gate shuts when focus leaves, so the next Tab skips it again"},
		{"if (readOnly) Modifier.clearAndSetSemantics { text = AnnotatedString(buffer.text) }",
			"TalkBack reads a code block as text, not as an edit box"},
		{"if (readOnly) return@onPreviewKeyEvent false",
			"Tab inside a read-only buffer is the platform's, or the buffer is a keyboard trap"},
	})
}

// Neither host may wrap. A wrapped code line restarts at column zero, which
// reads as a new statement at the outermost indent — so wrapping destroys
// exactly the structure indentation exists to show. Both hosts therefore give
// the buffer unbounded width and pan it sideways instead.
func TestNeitherNativeCodeEditorWraps(t *testing.T) {
	pinExprs(t, swiftCodeEditor, []struct{ expr, why string }{
		{"textView.textContainer.widthTracksTextView = false",
			"the container must not be sized to the view, or the text wraps to it"},
		{"textView.textContainer.lineBreakMode = .byClipping", "and must not break lines"},
	})
	pinExprs(t, kotlinCodeEditor, []struct{ expr, why string }{
		{"Modifier.horizontalScrollWhenBounded(horizontal).then(",
			"the field sits in an unbounded-width scroll, so a long line pans " +
				"rather than wrapping"},
	})
}

// The gutter is chrome, not content, on both hosts: a sibling view rather than
// characters in the buffer. Numbers inside the text would be selectable,
// copyable and editable, and a buffer whose first columns are not the user's is
// not the buffer.
func TestBothNativeCodeEditorsDrawTheGutterBesideTheBuffer(t *testing.T) {
	pinExprs(t, swiftCodeEditor, []struct{ expr, why string }{
		{"private let gutter = UILabel()", "a sibling view, not text in the buffer"},
		{"gutter.isUserInteractionEnabled = false",
			"a drag over the numbers must reach the buffer behind them"},
		{"gutter.isAccessibilityElement = false",
			"VoiceOver skips the numbers, as the web's aria-hidden gutter"},
	})
	pinExprs(t, kotlinCodeEditor, []struct{ expr, why string }{
		{"if (lineNumbers) {", "the gutter is a sibling composable, not text in the field"},
		{"Modifier.width(gutterWidth).padding(end = 4.dp).clearAndSetSemantics { }",
			"TalkBack skips the numbers, as the web's aria-hidden gutter"},
		{"Row(s.boxModifier(extra, clipContent = true).verticalScrollWhenBounded(vertical))",
			"the gutter and the field share one vertical scroll, so number N " +
				"stays beside line N"},
	})
}

// Focus commands, on the two hosts that had to resolve them.
//
// core.Focus and core.DismissKeyboard reach a CodeEditor now (core/focus.go's
// focusableLeafTypes), and the node they are stamped on is a *box* — a scroll
// container holding a gutter and a buffer — where every other focusable leaf is
// the control itself. So each host has to point the command at the buffer, and
// the failure of pointing it at the container is the quiet one: Compose gives
// focus to the wrapper and no keyboard comes up; UIKit's becomeFirstResponder
// on a plain UIView returns false and nothing happens at all. Neither logs.
//
// What is pinned is therefore the *destination* as much as the mechanism.
func TestBothNativeCodeEditorsTakeFocusCommands(t *testing.T) {
	pinExprs(t, swiftCodeEditor, []struct{ expr, why string }{
		{`node.intProp("focusEpoch")`,
			"the command's generation, which is what makes a repeat observable"},
		{`node.stringProp("focusAction")`,
			"focus / blur / \"\" — what to do, where the epoch says when"},
		{"focus.apply(epoch: epoch, action: action, to: view?.textView)",
			"the buffer, not the editor's own UIView, which holds the gutter too"},
	})
	pinExprs(t, kotlinCodeEditor, []struct{ expr, why string }{
		{`node.intProp("focusEpoch")`, "same generation counter"},
		{`node.stringProp("focusAction")`, "same three-valued action"},
		{"LaunchedEffect(focusEpoch)",
			"keyed on the epoch alone: a second core.Focus on the focused editor" +
				" has to re-fire, which only a changed value can express"},
		{".focusRequester(focusRequester).onPreviewKeyEvent",
			"the requester on the field, not on the Row that also holds the gutter"},
		{`"blur" -> if (focused) focusManager.clearFocus()`,
			"one dismiss reaches every leaf; only the one holding focus acts"},
	})
}
