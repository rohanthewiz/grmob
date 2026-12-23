package tutorial

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/rohanthewiz/grmob/comps"
	"github.com/rohanthewiz/grmob/core"
)

// chapter2 — State, Events & Lists: the interactive half of the framework.
// Chapter 1's demos borrowed core.NewState on credit; this chapter pays the
// debt. The through-line across all six lessons is one loop: state is the
// source of truth, the tree is a pure function of it, and events are the only
// place state changes — every demo is a different face of that loop.
//
// The last lesson turns that loop a quarter turn to ask a question the loop
// cannot answer: two controls report the same bool, so which one a screen uses
// is about *when the change takes effect*, which is a promise to the reader
// rather than a fact about state.
func chapter2() Chapter {
	return Chapter{
		Title:   "State, Events & Lists",
		Icon:    "⚡",
		Summary: "NewState slots, event handlers, controlled inputs, and keyed lists — how screens change.",
		Lessons: []Lesson{
			lessonCounter(),
			lessonEvents(),
			lessonInputs(),
			lessonConditionals(),
			lessonLists(),
			lessonBooleans(),
		},
	}
}

// --- 2.1 -----------------------------------------------------------------

func lessonCounter() Lesson {
	return Lesson{
		Title:   "State: the counter",
		Summary: "NewState claims a slot; Set writes it and the screen re-renders itself.",
		Body: func(ctx *core.Context) core.View {
			count := core.NewState(ctx, 0)

			return core.Column(
				core.Gap(14),
				prose("core.NewState is the primitive under every demo you have poked so far. "+
					"It hands back typed Get/Set accessors over one slot of the component's state:"),
				codeBlock(`count := core.NewState(ctx, 0) // slot 0, seeded once

core.Text(fmt.Sprintf("%d", count.Get()))
comps.Button{Label: "+1", OnTap: func() {
    count.Set(count.Get() + 1) // write → dirty → re-render
}}`),
				prose("There is no update call to make afterwards: Set marks the tree dirty and "+
					"requests a render, the render function re-runs, and the reconciler ships only "+
					"the difference to the screen. Slots are claimed by call order — the same "+
					"NewState call site reads the same slot every pass — which is why hooks must be "+
					"called unconditionally, in the same order, every render."),
				demoPanel("The whole loop: read state, render, write state in a handler.",
					core.Row(
						core.Gap(12),
						core.AlignItemsProp(core.AlignItemsCenter),
						core.ComponentFunc(func(ctx *core.Context) *core.Node {
							return core.Text(fmt.Sprintf("%d", count.Get()),
								core.FontSize(40),
								core.FontWeight(core.Bold),
								core.TextColor(ctx.Theme().Colors.Primary),
							).Render(ctx)
						}),
						caption("← a pure function of the slot"),
					),
					core.Row(
						core.Gap(8),
						comps.Button{Label: "−1", Emphasis: comps.EmphasisOutlined,
							OnTap: func() { count.Set(count.Get() - 1) }},
						comps.Button{Label: "+1",
							OnTap: func() { count.Set(count.Get() + 1) }},
						comps.Button{Label: "Reset", Emphasis: comps.EmphasisGhost,
							OnTap: func() { count.Set(0) }},
					),
				),
				keyPoints(
					"NewState allocates by call position: same call order every pass, or slots silently shift — debug mode catches the drift.",
					"Set writes the slot, marks the tree dirty, and requests a render; the UI is a pure function of state.",
					"Set is safe from any goroutine — timers, network callbacks — and a burst of writes coalesces into one render.",
					"The initial value is evaluated every pass but only the first render's is kept.",
				),
			)
		},
	}
}

// --- 2.2 -----------------------------------------------------------------

// eventLogCap bounds the demo's log so a reader mashing the card cannot grow
// the tree without limit — and trimming on write shows the immutable-update
// idiom on both ends of the slice.
const eventLogCap = 5

func lessonEvents() Lesson {
	return Lesson{
		Title:   "Events & handlers",
		Summary: "Behavior props attach handlers to any container; handlers are where state changes.",
		Body: func(ctx *core.Context) core.View {
			log := core.NewState(ctx, []string{})
			total := core.NewState(ctx, 0)

			// One append helper for both gestures. The slice is replaced, never
			// mutated: earlier renders still hold the old backing array, and the
			// reconciler diffs old tree against new — shared mutable state would
			// let a handler rewrite what the previous pass already captured.
			record := func(kind string) {
				n := total.Get() + 1
				total.Set(n)
				next := append([]string{fmt.Sprintf("%d · %s", n, kind)}, log.Get()...)
				if len(next) > eventLogCap {
					next = next[:eventLogCap]
				}
				log.Set(next)
			}

			return core.Column(
				core.Gap(14),
				prose("Widgets expose typed events — Button.OnTap, Checkbox's onToggle — but "+
					"events are not reserved for widgets. Behavior props attach a handler to any "+
					"container, turning a plain Card or Row into a touch target:"),
				codeBlock(`core.Card(
    core.OnClick(func() { record("tap") }),
    core.OnLongPress(func() { record("long press") }),
    core.Text("Tap or long-press me"),
)`),
				prose("A control can be pressed from a hardware keyboard too. "+
					"core.AccessibilityKeyShortcuts declares the keys in ARIA's spelling, and a chord "+
					"that holds Control, Alt or Meta, or a bare F-key, presses the control from "+
					"anywhere on the screen. A bare letter or arrow stays with the widget that has focus, "+
					"so a page-wide shortcut can never steal typing:"),
				codeBlock(`comps.Button{
    Label: "Log from the keyboard",
    OnTap: func() { record("button") },
    Style: []core.StyleProp{
        core.AccessibilityKeyShortcuts("Control+Alt+K F6"),  // either chord presses it
    },
}`),
				prose("A handler is ordinary Go running outside the render pass — that is where "+
					"state writes belong. The render function itself must stay pure: it reads state "+
					"and returns a tree, and calling Set during it would request renders from inside "+
					"a render."),
				demoPanel("Both gestures land on one card; each handler prepends to the log.",
					core.ComponentFunc(func(ctx *core.Context) *core.Node {
						t := ctx.Theme()
						return core.Card(
							core.OnClick(func() { record("tap") }),
							core.OnLongPress(func() { record("long press") }),
							// A card is not a Button, and a chord presses it all
							// the same: the web and Compose click any node with
							// an onClick, and iOS gives a tappable box an
							// invisible Button per chord (GrMobGestures).
							core.AccessibilityKeyShortcuts("Control+Alt+J"),
							core.Text("Tap or long-press me",
								core.FontWeight(core.Bold),
								core.TextColor(t.Colors.Primary),
								core.Align(core.AlignCenter),
							),
						).Render(ctx)
					}),
					core.IfElse(len(log.Get()) == 0,
						caption("No events yet — try the card above."),
						core.Column(
							core.Gap(4),
							caption(fmt.Sprintf("Last %d of %d events, newest first:", len(log.Get()), total.Get())),
							core.For(log.Get(), func(entry string, i int) core.View {
								return core.Text(entry, core.FontSize(13))
							}),
						),
					),
					// The shortcut demo. Control+Alt+K rather than a Meta chord,
					// because Meta chords belong to the browser on the web
					// (Cmd+K focuses its search bar), and F6 as the bare-F-key
					// form. Both are pressed from anywhere on the screen: web
					// and Compose walk the tree for the chord, and SwiftUI turns
					// the first usable one into the button's keyboardShortcut.
					comps.Button{Label: "Log from the keyboard",
						OnTap: func() { record("button") },
						Style: []core.StyleProp{core.AccessibilityKeyShortcuts("Control+Alt+K F6")}},
					comps.Button{Label: "Clear log", Emphasis: comps.EmphasisGhost,
						OnTap: func() { log.Set([]string{}); total.Set(0) }},
				),
				keyPoints(
					"Behavior props (OnClick, OnLongPress, OnTouch…) make any container a touch target; widgets wrap them as typed fields.",
					"Handlers run off the render pass — write state there, never while rendering.",
					"Update slices and maps immutably: build a fresh value and Set it; previous renders still hold the old one.",
					"One node may carry OnClick and OnLongPress — the renderers wire one gesture recognizer, so a long press never also fires the click.",
					"core.AccessibilityKeyShortcuts presses a control from a keyboard: chords holding Control, Alt or Meta, and bare F-keys, work screen-wide; bare keys stay with the focused widget.",
				),
			)
		},
	}
}

// --- 2.3 -----------------------------------------------------------------

func lessonInputs() Lesson {
	return Lesson{
		Title:   "Controlled inputs",
		Summary: "Inputs render your value and report intent; state stays the single source of truth.",
		Body: func(ctx *core.Context) core.View {
			name := core.NewState(ctx, "")
			upper := core.NewState(ctx, false)
			// A second transform, and a different kind of one: UPPERCASE
			// only ever changes the key just typed, while capitalizing words
			// can change text on both sides of the caret (typing "x" into
			// "hello| world" rewrites the h before it and the w after it).
			// That is the case a host must land without moving the caret.
			words := core.NewState(ctx, false)
			// The multiline demo's value. Seeded with two lines so the first
			// thing a reader sees is that a TextArea holds newlines as
			// ordinary characters of the one string.
			notes := core.NewState(ctx, "Milk\nEggs  ")
			// The keyboard demo's value and the two hints it is typed under.
			// It starts literal (no capitals, no corrections), since that is
			// the case the hints exist for; the other settings are there to
			// feel the difference against.
			typed := core.NewState(ctx, "")
			shift := core.NewState(ctx, 1) // index into capitalizations: None
			correct := core.NewState(ctx, false)

			return core.Column(
				core.Gap(14),
				prose("Every GrMob input is controlled: it displays exactly the value you pass "+
					"and reports keystrokes through a callback. The field never keeps text of its "+
					"own — if the callback doesn't Set, the character doesn't appear."),
				codeBlock(`name := core.NewState(ctx, "")

core.Input(name.Get(), "Your name", func(v string) {
    name.Set(v) // the value round-trips through state
})`),
				prose("That round-trip is the point, not a tax. Because the app owns the value, "+
					"transforming it is one line in the callback, and clearing it is a Set from "+
					"anywhere — no reaching into a widget to ask what it holds."),
				demoPanel("The field, a transform on the way in, and a write from outside it.",
					core.Input(name.Get(), "Type your name…", func(v string) {
						if upper.Get() {
							v = strings.ToUpper(v)
						}
						if words.Get() {
							v = capitalizeWords(v)
						}
						name.Set(v)
					}),
					checkRow("UPPERCASE on the way in", upper),
					checkRow("Capitalize each word", words),
					core.IfElse(name.Get() == "",
						caption("Nothing typed yet — the state slot is empty, so the field is too."),
						core.Column(
							core.Gap(4),
							core.Text(fmt.Sprintf("Hello, %s!", name.Get()), core.FontWeight(core.Bold)),
							caption(fmt.Sprintf("%d characters, straight from state", utf8.RuneCountInString(name.Get()))),
						),
					),
					comps.Button{Label: "Clear", Emphasis: comps.EmphasisOutlined,
						OnTap: func() { name.Set("") }},
				),
				prose("A TextArea is the same contract over several lines. Return inserts a "+
					"newline rather than submitting, and the newline is just a character of the "+
					"string you hold, so counting lines is strings.Split and tidying them is a "+
					"loop that Sets the result."),
				codeBlock(`core.TextArea(notes.Get(), notes.Set, 4) // 4 rows tall at rest`),
				demoPanel("Several lines, one string: type, press return, then tidy from outside the field.",
					core.TextArea(notes.Get(), notes.Set, 4,
						core.Placeholder("One item per line…"),
						core.AccessibilityLabel("Shopping list")),
					caption(lineSummary(notes.Get())),
					comps.Button{Label: "Tidy lines", Emphasis: comps.EmphasisOutlined,
						OnTap: func() { notes.Set(tidyLines(notes.Get())) }},
				),
				prose("Some capitals are not yours or the reader's. A phone's keyboard shifts "+
					"the first letter of a sentence and swaps a word it does not know for one it "+
					"does, which is right for a message and wrong for a web address, a user name "+
					"or a code. Two props ask it not to. They are hints about the keyboard, not "+
					"transforms: shift still works, and a paste arrives as it was copied."),
				codeBlock(`core.Input(host.Get(), "desk.example.net", host.Set,
    core.Keyboard(core.KeyboardURL),
    core.Autocapitalize(core.CapitalizeNone),
    core.Autocorrect(false))`),
				demoPanel("Type teh cat's -- on a phone's own keyboard, then change a setting and type it again.",
					core.Input(typed.Get(), "Typed exactly…", typed.Set,
						core.AccessibilityLabel("Typed text"),
						core.Autocapitalize(capitalizations[shift.Get()].Kind),
						core.Autocorrect(correct.Get())),
					comps.SegmentedControl{
						Style:     segWrap,
						Labels:    capitalizationLabels(),
						Selected:  shift.Get(),
						OnSelect:  func(i int) { shift.Set(i) },
						KeyPrefix: "capitalize-",
					},
					checkRow("Autocorrect", correct),
					// Quoted, so a curly quote, an em dash or a space the
					// keyboard added is there to be seen.
					caption(fmt.Sprintf("Received: %q", typed.Get())),
				),
				keyPoints(
					"Inputs are controlled: value in, intent out — state is the single source of truth.",
					"Transform or validate in the onChange callback; what you Set is what the field shows.",
					"Writes from elsewhere (the Clear button) reach the field like any other render — it has no private copy to get stale.",
					"Checkbox, Switch, TextArea, NumericInput, and InputWithSubmit (keyboard submit) all follow the same contract.",
					"Autocapitalize and Autocorrect tell the keyboard how to help; for anything typed literally, ask for none and false.",
				),
			)
		},
	}
}

// capitalizations are the keyboard demo's segments, every kind core has.
// Default is first and is not the same as Sentences: it writes no prop, so it
// is whatever the platform does, which is sentences on iOS and in a mobile
// browser and nothing on Android.
var capitalizations = []struct {
	Label string
	Kind  core.Capitalization
}{
	{"Default", core.CapitalizeDefault},
	{"None", core.CapitalizeNone},
	{"Sentences", core.CapitalizeSentences},
	{"Words", core.CapitalizeWords},
	{"All", core.CapitalizeCharacters},
}

// capitalizationLabels is the labels alone, as SegmentedControl takes them.
func capitalizationLabels() []string {
	labels := make([]string, len(capitalizations))
	for i, c := range capitalizations {
		labels[i] = c.Label
	}
	return labels
}

// lineSummary is the TextArea demo's caption: how many lines and characters
// the value holds, read straight from state. An empty value is zero lines, not
// the one empty line strings.Split would report, because that is what a reader
// looking at an empty box would say.
func lineSummary(v string) string {
	if v == "" {
		return "Empty: zero lines."
	}
	lines := strings.Count(v, "\n") + 1
	noun := "lines"
	if lines == 1 {
		noun = "line"
	}
	return fmt.Sprintf("%d %s, %d characters, straight from state", lines, noun, utf8.RuneCountInString(v))
}

// capitalizeWords is 2.3's second transform: the first letter of every word
// upper-cased, the rest left as typed, so "hello mcGrMob" reads "Hello
// McGrMob". Only letters that start a word change, and never the length
// (ToUpper of one rune is one rune for every letter this demo will see), which
// is what makes it a length-kept rewrite on both sides of the caret.
func capitalizeWords(v string) string {
	out := []rune(v)
	start := true
	for i, r := range out {
		if unicode.IsSpace(r) {
			start = true
			continue
		}
		if start {
			out[i] = unicode.ToUpper(r)
		}
		start = false
	}
	return string(out)
}

// tidyLines is the TextArea demo's write from outside the field: trailing
// spaces trimmed from every line and blank lines dropped. It exists to put a
// multi-line rewrite through the echo guard, the case a single-line field
// never produces: Go's value differs from the field's in the middle of the
// string, not only at its end.
func tidyLines(v string) string {
	var kept []string
	for _, line := range strings.Split(v, "\n") {
		line = strings.TrimRight(line, " \t")
		if line != "" {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// --- 2.4 -----------------------------------------------------------------

// The status demo's segments map index → phase, the same index-is-the-value
// contract the chapter-1 alignment demos used.
var statusLabels = []string{"Loading", "Ready", "Error"}

func lessonConditionals() Lesson {
	return Lesson{
		Title:   "Conditional rendering",
		Summary: "If, IfElse, and Match choose views with plain Go — no template syntax to learn.",
		Body: func(ctx *core.Context) core.View {
			status := core.NewState(ctx, 0)
			showRaw := core.NewState(ctx, false)

			return core.Column(
				core.Gap(14),
				prose("Because views are values, showing and hiding is ordinary control flow. "+
					"Three helpers cover the shapes an if statement can't express inline:"),
				codeBlock(`core.If(loggedIn, adminPanel)      // view, or an empty Fragment

core.IfElse(busy, spinner, content)

core.Match(status,                 // a switch over the tree
    core.Case(loading, spinnerView),
    core.Case(failed,  errorView),
    core.Default[phase](listView),
)`),
				prose("Match picks the first Case equal to its input, falling through to "+
					"Default — the screen below re-renders through it every time the segmented "+
					"control writes the status state. Keep hooks out of the branches, though: "+
					"condition the views, never the NewState calls, or slots shift between passes."),
				demoPanel("One Match over a status value; the checkbox drives a separate If.",
					comps.SegmentedControl{
						Style:     segWrap,
						Labels:    statusLabels,
						Selected:  status.Get(),
						OnSelect:  func(i int) { status.Set(i) },
						KeyPrefix: "status-",
					},
					core.Match(status.Get(),
						core.Case(0, core.Column(
							core.Gap(8),
							caption("Fetching gophers…"),
							comps.ProgressBar{Value: 0.4, AccessibilityLabel: "Loading"},
						)),
						core.Case(1, core.Card(
							core.Gap(6),
							core.Row(
								core.Gap(8),
								core.AlignItemsProp(core.AlignItemsCenter),
								comps.Badge{Text: "ready", Variant: comps.VariantSuccess},
								core.Text("All systems go", core.FontWeight(core.Bold)),
							),
							caption("42 gophers loaded."),
						)),
						core.Default[int](core.ComponentFunc(func(ctx *core.Context) *core.Node {
							t := ctx.Theme()
							return core.Card(
								core.Gap(4),
								core.BorderColor(t.Colors.Error),
								core.BorderWidth(1),
								core.Text("Something went wrong",
									core.FontWeight(core.Bold),
									core.TextColor(t.Colors.Error),
								),
								caption("burrow not found — try again."),
							).Render(ctx)
						})),
					),
					checkRow("Show the raw status value (a core.If branch)", showRaw),
					core.If(showRaw.Get(),
						caption(fmt.Sprintf("status = %d (%s)", status.Get(), statusLabels[status.Get()])),
					),
				),
				keyPoints(
					"Conditionals return values: If yields the view or an empty Fragment, Match is a switch over one comparable input.",
					"A false If still leaves a Fragment child; a plain nil child is skipped entirely, and MaybeProp conditionally contributes one container item.",
					"Condition views, not hooks — every NewState must run on every pass regardless of which branch shows.",
					"Both arms of IfElse are built eagerly, like any Go arguments; branches are cheap values, not deferred work.",
				),
			)
		},
	}
}

// --- 2.5 -----------------------------------------------------------------

// demoTask is the keyed-list demo's row data. The id is the row's identity —
// stable for the item's whole life — while its slice index changes every time
// something is inserted above it; the demo exists to make that distinction
// visible.
type demoTask struct {
	id    int
	title string
}

func lessonLists() Lesson {
	return Lesson{
		Title:   "Lists & keys",
		Summary: "For maps data to rows; Keyed gives each row an identity that survives change.",
		Body: func(ctx *core.Context) core.View {
			tasks := core.NewState(ctx, []demoTask{
				{1, "Feed the gopher"},
				{2, "Write some Go"},
				{3, "Ship the app"},
			})
			nextID := core.NewState(ctx, 4)

			addToTop := func() {
				id := nextID.Get()
				nextID.Set(id + 1)
				tasks.Set(append(
					[]demoTask{{id, fmt.Sprintf("Task %d", id)}},
					tasks.Get()...,
				))
			}
			// removeTask builds the fresh slice a keyed update wants — filter,
			// don't splice in place (the immutability rule from 2.2 again).
			removeTask := func(id int) func() {
				return func() {
					cur := tasks.Get()
					next := make([]demoTask, 0, len(cur))
					for _, t := range cur {
						if t.id != id {
							next = append(next, t)
						}
					}
					tasks.Set(next)
				}
			}

			return core.Column(
				core.Gap(14),
				prose("core.For maps a slice to children — ordinary iteration, not a template "+
					"directive. Wrap each row in core.Keyed with a stable ID from the data:"),
				codeBlock(`core.For(tasks, func(t Task, i int) core.View {
    return core.Keyed(fmt.Sprintf("task-%d", t.ID),
        taskRow(t, remove))
})`),
				prose("Keys are what \"same row\" means to the reconciler. Adding at the top "+
					"shifts every index; without keys each row would diff against its old "+
					"neighbor's content, and native row state would stay at the old position. "+
					"With keys, patches and row state stay attached to the item. Keep rows pure "+
					"functions of their item — per-row NewState in a list that grows or reorders "+
					"would read a neighbor's slot after any structural change."),
				demoPanel("Insert at the top and remove anywhere; the ids don't renumber.",
					comps.Button{Label: "＋ Add to top", Emphasis: comps.EmphasisOutlined,
						OnTap: addToTop},
					core.IfElse(len(tasks.Get()) == 0,
						caption("All done — add a task to refill the list."),
						core.Column(
							core.Gap(6),
							core.For(tasks.Get(), func(t demoTask, i int) core.View {
								return core.Keyed(fmt.Sprintf("task-%d", t.id), taskRow(t, removeTask(t.id)))
							}),
						),
					),
					caption("The left number is the item's id — its key — not its position."),
				),
				keyPoints(
					"For is plain iteration producing children; order in the slice is order on screen.",
					"Key every row with a stable ID from the data — never the slice index, which is what keys exist to outlive.",
					"Handlers update the slice immutably: build a fresh slice and Set it.",
					"Column + For suits short lists; core.List virtualizes long ones (same keyed rows, lazy layout).",
				),
			)
		},
	}
}

// taskRow is one line of the keyed-list demo: id, title, and a remove button.
// A pure function of its arguments — the shape every row of a changing list
// must keep (state stays with the list owner above).
func taskRow(t demoTask, remove func()) core.View {
	return core.ComponentFunc(func(ctx *core.Context) *core.Node {
		th := ctx.Theme()
		return core.Row(
			core.Gap(10),
			core.AlignItemsProp(core.AlignItemsCenter),
			core.Text(fmt.Sprintf("%d", t.id),
				core.TextColor(th.Colors.Primary),
				core.FontWeight(core.Bold),
			),
			core.Text(t.title, core.FlexGrow(1)),
			comps.Button{Label: "✕", Emphasis: comps.EmphasisGhost, OnTap: remove},
		).Render(ctx)
	})
}

// --- 2.6 -----------------------------------------------------------------

func lessonBooleans() Lesson {
	return Lesson{
		Title:   "Two booleans: checkbox and switch",
		Summary: "Both report a bool. What differs is when the change takes effect — and that is a promise to the reader.",
		Body: func(ctx *core.Context) core.View {
			// The switch's state is the setting itself: nothing else commits
			// it, which is the whole affordance.
			notify := core.NewState(ctx, true)
			// The checkbox's is a value waiting for the button below it, which
			// is the other affordance — and the reason the demo needs two
			// slots for the one box (what is ticked, and what was saved).
			terms := core.NewState(ctx, false)
			saved := core.NewState(ctx, false)

			return core.Column(
				core.Gap(14),
				prose("core.Checkbox and core.Switch both render a bool and report a bool "+
					"through the same controlled contract as every other input. They are "+
					"separate node types because they make different promises: a checkbox "+
					"collects a value something else will act on, and a switch acts on the tap."),
				codeBlock(`// A value this screen will submit later:
core.Checkbox(terms.Get(), func(v bool) { terms.Set(v) })

// A setting that has already changed:
core.Switch(notify.Get(), func(v bool) { notify.Set(v) })`),
				prose("A switch with a Save button beside it reads as broken, and a terms box "+
					"that took effect on the tick would be a contract nobody agreed to. "+
					"Each platform draws its own — Material's Switch, SwiftUI's Toggle, and "+
					"an <input type=\"checkbox\" switch role=\"switch\"> on the web, which "+
					"announces itself as a switch in every browser and is drawn as one where "+
					"the engine supports the attribute."),
				demoPanel("The switch changes the line under it; the checkbox changes nothing until Save.",
					// The trailing slot is where a switch belongs: it is the
					// row's setting, not a value being collected at its head.
					comps.ListRow{
						Title:    "Notifications",
						Subtitle: notifyState(notify.Get()),
						Trailing: core.Switch(notify.Get(), func(v bool) {
							notify.Set(v)
						}),
					},
					caption(notifyEffect(notify.Get())),
					// And the head is where this checkbox belongs, with the
					// thing that commits it below: the row is the sentence
					// being agreed to, so the mark is read first. A checkbox
					// that is a named option instead (a filter, "also do X")
					// trails, which is comps.CheckboxRow and the key point
					// below.
					comps.ListRow{
						Leading: core.Checkbox(terms.Get(), func(v bool) {
							terms.Set(v)
							// A tick revokes a save rather than keeping it: the
							// saved value and the ticked one are two different
							// facts, and the demo is about the gap between them.
							saved.Set(false)
						}),
						Title: "I accept the terms",
					},
					core.Row(
						core.Gap(10),
						core.AlignItemsProp(core.AlignItemsCenter),
						comps.Button{Label: "Save", OnTap: func() { saved.Set(terms.Get()) }},
						caption(termsState(terms.Get(), saved.Get())),
					),
				),
				keyPoints(
					"Both controls are controlled inputs: the state you pass is what shows, and the toggle is intent.",
					"Switch means the tap was the action — a settings row, a preference, a mode. There is no Submit behind it.",
					"Checkbox means a value something else will act on — a form field, a selection, a terms box.",
					"The node types are separate so the reconciler can exchange one platform control for another: a changed type is a replace.",
					"On the wire both carry `checked`, so the difference is the node type rather than the payload.",
					"A checkbox leads a row that is the thing being marked, like this terms box; it trails a row that is a named option, which is comps.CheckboxRow — the demo toggles elsewhere in this tutorial.",
				),
			)
		},
	}
}

// The three little sentence-builders the boolean demo reads its copy from.
// Split out for the reason taskRow is: a lesson body is long enough already,
// and each of these is a pure function of one or two bools.
func notifyState(on bool) string {
	if on {
		return "Sending you a push when something happens"
	}
	return "Silent — nothing will be pushed"
}

func notifyEffect(on bool) string {
	if on {
		return "The switch is on and so is the setting. Nothing had to confirm it."
	}
	return "The switch is off and so is the setting — off the moment it was tapped."
}

func termsState(ticked, saved bool) string {
	switch {
	case saved:
		return "Saved: accepted."
	case ticked:
		return "Ticked, not saved — the value is waiting for the button."
	default:
		return "Not ticked. Save would store a refusal."
	}
}
