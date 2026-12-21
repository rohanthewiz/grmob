package core

import (
	"math"
	"sync"
)

// Window metrics: how much room the app has, and whether a fold runs through
// it. This is what lets one tree serve a phone, a tablet and a foldable that
// is both at different moments.
//
// A foldable changes shape under a running app in three ways a fixed-size
// phone never does, and each needs something different from the framework:
//
//	unfold / fold      the window jumps from ~360dp wide to ~840dp or back —
//	                   a size change, answered by size classes
//	half-open          the hinge bends: the device stands like a laptop
//	                   (tabletop) or is held like a book — a posture change,
//	                   answered by Posture
//	hinge / seam       a physical line crosses the window that content
//	                   should not straddle — a geometry fact, answered by
//	                   Fold.Bounds (and laid out by comps.TwoPane)
//
// # Where the numbers come from
//
//	Android   Jetpack WindowManager: WindowMetricsCalculator for the size,
//	          WindowInfoTracker's FoldingFeature for the fold
//	iOS       the root view's size (Split View and Stage Manager resize an
//	          iPad window); no iPhone or iPad folds, so no fold ever
//	Browser   innerWidth/innerHeight; the Viewport Segments API
//	          (window.viewport.segments) for the seam and the Device
//	          Posture API (navigator.devicePosture) for folded vs flat
//	Headless  nothing — the record stays zero and Received stays false
//
// Every length is in the unit the tree is laid out in — dp on Android,
// points on iOS, CSS pixels in a browser — and in *window* coordinates, with
// the origin at the window's top-left corner including the area under the
// system bars. That is the space Android's FoldingFeature reports in and the
// one the viewport segments report in, so the shells convert units and
// nothing else. A component that is not at the window's origin has to know
// its own offset to line up with the hinge; comps.TwoPane takes it as Origin,
// and Insets (see SafeInsets) is where the system-bar part of that offset
// comes from.
//
// # How it arrives
//
// The "window" host event, consumed here the way lifecycle.go consumes
// "lifecycle": the record is updated, then app subscribers to the raw event
// run. Apps read CurrentWindow, subscribe with OnWindow, or call
// hooks.UseWindow from a component.
//
// Hosts report whenever their platform says the window changed, and on
// Android that is often: every Activity recreation (a fold is a
// configuration change) re-emits the same layout. The record dedupes by value
// so subscribers hear changes only.
//
// # Why a record and not a layout primitive
//
// The fold could have been a node the natives lay out themselves, which
// would know its own on-screen position and need no Origin. It is a record
// instead because the decision a foldable forces is almost never "put a gap
// here" — it is "show the list and the detail side by side now", "move the
// video above the hinge", "switch the nav rail on". Those are tree changes,
// which is what Go components already do on a state change, and a record
// every component can read keeps them in Go rather than spread across four
// renderers.

// SizeClass buckets a window dimension into Material's three window size
// classes. The buckets, not the raw width, are what a layout should branch on:
// a Z Fold's inner screen and a small tablet differ by 100dp and want the same
// layout, and a breakpoint shared across apps is one users learn.
type SizeClass string

const (
	// SizeCompact is a phone held upright, or a folded foldable.
	SizeCompact SizeClass = "compact"
	// SizeMedium is an unfolded book-style foldable or a small tablet
	// upright: room for a list beside a narrow detail, not for three panes.
	SizeMedium SizeClass = "medium"
	// SizeExpanded is a tablet in landscape, a desktop browser, or a
	// foldable unfolded in landscape.
	SizeExpanded SizeClass = "expanded"
)

// The breakpoints, in dp, from Material 3's window size classes. Width and
// height use different ones: phones are tall, so a height of 480dp is already
// a landscape phone, while a width of 600dp is already more than any phone.
const (
	widthMediumMin    = 600
	widthExpandedMin  = 840
	heightMediumMin   = 480
	heightExpandedMin = 900
)

// FoldState is how far the hinge is bent.
type FoldState string

const (
	// FoldFlat is fully open — 180°. A hinge that is flat can still separate
	// content (a dual-screen device's seam), which is why Separating is its
	// own field.
	FoldFlat FoldState = "flat"
	// FoldHalfOpened is bent partway, somewhere around a right angle: the
	// device is standing on its own or being held like a book.
	FoldHalfOpened FoldState = "half_opened"
)

// FoldOrientation is the direction the hinge *line* runs across the window.
// A vertical hinge splits the window into left and right; a horizontal one
// into top and bottom.
type FoldOrientation string

const (
	FoldVertical   FoldOrientation = "vertical"
	FoldHorizontal FoldOrientation = "horizontal"
)

// Posture names the two half-opened shapes a layout designs for, derived from
// FoldState and FoldOrientation rather than reported, because every platform
// reports the two underlying facts and none reports these words.
type Posture string

const (
	// PostureNormal is everything that is not half-opened: a phone, a
	// tablet, a foldable fully open or fully closed.
	PostureNormal Posture = "normal"
	// PostureTabletop is half-opened with a horizontal hinge — the device
	// stands like a small laptop. Content goes above the hinge, controls
	// below it.
	PostureTabletop Posture = "tabletop"
	// PostureBook is half-opened with a vertical hinge — held like an open
	// book. Two pages, one each side.
	PostureBook Posture = "book"
)

// WindowRect is an axis-aligned rectangle in window coordinates. Not "Rect":
// that name is the canvas shape constructor (canvas.go).
type WindowRect struct {
	X, Y, Width, Height float64
}

// SafeInsets is how far in from each window edge the content area starts:
// the status bar, the navigation bar or home indicator, and the display
// cutout. A browser reports none (see the table below).
//
// # Why the record has it when SafeArea already handles it
//
// core.SafeArea insets a subtree, and that covers the ordinary case
// completely — a screen does not need to know the numbers to keep its
// content out from under the bars, and comps.Screen builds one so most apps
// never think about it. What a subtree cannot do is answer a question about
// *position*, and a foldable asks one: comps.TwoPane aligns its split with a
// hinge reported in window coordinates, so a TwoPane that starts below the
// status bar has to subtract that bar's height to find the hinge in its own
// coordinates. That is TwoPane.Origin, and Top is the value it wants.
//
//	window top ─────────────────────  y = 0      ← fold bounds are measured here
//	  status bar        Insets.Top
//	content top ─────────────────────  y = Insets.Top   ← a SafeArea's child starts here
//
// The same numbers answer "how tall is the bar I am drawing my own colour
// behind" and "may I put a control this close to the home indicator", which
// are the other two reasons an app reaches for them.
//
// # What each host can report
//
//	Android   WindowInsets.safeDrawing minus the IME, in dp — the same
//	          insets the SafeArea node applies, so the two agree
//	iOS       the key window's safeAreaInsets (UIKit), in points. Not the
//	          size reader's proxy: that reader ignores the safe area to
//	          measure the whole window, which zeroes the insets it would
//	          report, and every iOS report said zero until N-103
//	Browser   zero: there is no JS reading of env(safe-area-inset-*), and a
//	          page in a normal browser window has no system bars anyway
//
// The browser's zero is wrong in one case: a page drawn behind a notch or a
// home indicator (viewport-fit=cover, as an installed PWA usually is), where
// the bars do cover it. The numbers exist there only as CSS env() values,
// and reading them back would cost a probe element and a getComputedStyle —
// a forced layout — on every report. A non-goal (N-061), not a gap: the
// page that opts into cover owns its HTML, and keeping its content clear is
// one CSS padding of env(safe-area-inset-*) on the element that hosts the
// app, with no number crossing into Go. The reasoning also sits beside the
// report in wasm/grmob-runtime.js (windowMetrics).
//
// Left and Right are physical edges, not leading and trailing: a cutout is
// where it is whatever the writing direction is, and the fold bounds beside
// them are physical too.
type SafeInsets struct {
	Top, Bottom, Left, Right float64
}

// ColorScheme is the system's light or dark mode: what the user chose for
// the device, as the platform currently reports it.
//
// It is a fact for the app to act on, not a description of what is on
// screen. The native shells draw their surface and system bars from the Go
// tree rather than from this (N-085): the window behind a root that states
// no Background is the light page core.DefaultTheme describes, and the
// status bar's style follows the colour under it — the innermost painted
// SafeArea, else the root's Background, else that page. The platform's own
// controls follow the same colour where the tree leaves them uncoloured — a
// TabView's strip, a menu's surface, text with no TextColor — light over a
// light one and dark over a dark one, on both natives (N-086). So an app that
// ignores the scheme renders as it states on a dark phone, and one that
// follows it paints its root (or its comps.Screen) in the dark palette's
// Background and gets light bar icons with it. iOS reads this value from the
// window scene for that reason: the window itself carries the shell's
// override. The web's surface is the host page's CSS.
//
// # Why the record carries it
//
// Following the system's dark mode needs two things: the host saying which
// mode is on, and the app picking a palette for it. The second is the app's
// (core.DarkTheme is one it can pick), so what the framework owes is the
// first, and
// the window record is where a host already reports a fact about its window
// whenever the platform says it changed. On Android a dark-mode switch is a
// configuration change that recreates the Activity and re-reports the
// window; on iOS it is a trait of the window's scene; in a browser it is a
// media query. Riding the record means one payload, one dedupe and
// hooks.UseWindow, rather than a second event and a second subscription API
// for one string.
//
//	app ◀──"window" {…, scheme: "dark"}── host
//	w := hooks.UseWindow(ctx)
//	if w.Dark() { ctx = ctx.WithTheme(myDark) }
//
// The empty value means no host has said: a headless run, a shell older than
// the field. Treat it as light, which is what DefaultTheme and the shells'
// own surface assume.
type ColorScheme string

const (
	ColorSchemeLight ColorScheme = "light"
	ColorSchemeDark  ColorScheme = "dark"
)

// Fold is one hinge or seam crossing the window.
type Fold struct {
	State       FoldState
	Orientation FoldOrientation

	// Separating reports whether the platform thinks content should not
	// straddle the fold: always for a half-opened hinge, and for a flat
	// one only when it is a physical seam between two screens. A flat
	// Galaxy Fold's inner display is one continuous panel, so its fold is
	// not separating and a layout may run straight across it.
	Separating bool

	// Occluding reports whether the fold hides pixels — a seam between two
	// panels with real width, like the Surface Duo's. Nothing should be
	// drawn in Bounds when it is true. A folding OLED panel hides nothing and
	// reports a zero-width Bounds on the fold line.
	Occluding bool

	// Bounds is the fold's rectangle in window coordinates. For a
	// non-occluding hinge one dimension is zero: it is a line, and the value
	// that matters is where it sits (X for a vertical hinge, Y for a
	// horizontal one).
	Bounds WindowRect
}

// Window is the last report of the app window's size and fold.
//
// # The keyboard
//
// KeyboardUp is there because focus and the keyboard are two facts, and an
// app that has only the first gets one case wrong. A field that takes focus
// brings the keyboard up, but Android's Back and the keyboard's own hide key
// put it away *without* taking focus from the field: the caret stays. A
// layout that gives the keyboard room while a field is focused (OnFocus /
// OnBlur) then keeps that room with no keyboard in it, until focus leaves
// some other way.
//
// It is a bool and not a height on purpose. Laying out around the keyboard
// is KeyboardAware's job, and the natives do it a frame at a time as the
// keyboard slides; a Go layout sized from a reported height would trail
// that animation by a bridge round trip. A height would also change on
// every frame of the slide on Android, each one a window report and a render
// pass, where a bool changes twice per show and hide and dedupes like the
// rest of the record. What a Go layout decides from the keyboard is an
// arrangement ("step the tabletop split aside while it is up"), and that
// needs only up or down.
//
//	Android   WindowInsetsCompat.isVisible(ime) on the root view, read with
//	          the insets on every layout pass (an IME showing or hiding
//	          is one). A floating keyboard counts as up; a hardware keyboard
//	          with the soft one suppressed does not
//	iOS       UIKit's keyboardWillShow and keyboardWillHide
//	          notifications. An iPad's shortcut bar over a hardware
//	          keyboard is announced as a show, and counts as up
//	Browser   always false. A page cannot tell its software keyboard from a
//	          viewport resize without the VirtualKeyboard API's opt-in,
//	          which changes how the page itself lays out, and KeyboardAware
//	          does nothing there either
//
// A shell built before the field sends no "keyboard" key, which decodes as
// false, the browser's answer. So false alone does not mean the host can see
// a keyboard: an app that needs "down" rather than "not reported" waits until
// it has seen KeyboardUp true once, which proves the host reports it.
type Window struct {
	// Width and Height are the window's size in layout units (see the file
	// comment). Zero before the host reports.
	Width, Height float64

	// HasFold reports whether a fold crosses the window. A foldable that is
	// folded shut reports none — the outer screen is a plain phone — and so
	// does an app in a split-screen half that the hinge does not cross.
	//
	// A bool beside a value rather than a *Fold so that Window stays
	// comparable with ==, which is what lets the record dedupe repeats.
	HasFold bool
	Fold    Fold

	// Insets is the content area's distance from each window edge. Zero
	// before the host reports, and zero from a host that has no such
	// concept, which reads the same as "the whole window is usable" — the
	// right answer in both cases.
	//
	// A plain four-float struct rather than a pointer or a bool-and-value
	// pair for the same reason HasFold is a bool: Window must stay
	// comparable with ==, which is what lets the record dedupe repeats.
	Insets SafeInsets

	// ColorScheme is the system's light or dark mode, or empty from a host
	// that does not report one. See ColorScheme.
	ColorScheme ColorScheme

	// KeyboardUp reports whether the software keyboard is on screen. False
	// before a report, and always false from a browser or a shell older
	// than the field. See "The keyboard" above.
	KeyboardUp bool

	// Received is true once any host has reported. Before that the size is
	// unknown rather than zero, and WidthClass answers compact — a phone is
	// the safest layout to draw into a window of unknown size.
	Received bool
}

// WidthClass is the window's width bucketed into a SizeClass. See the
// breakpoint constants above.
func (w Window) WidthClass() SizeClass {
	switch {
	case w.Width >= widthExpandedMin:
		return SizeExpanded
	case w.Width >= widthMediumMin:
		return SizeMedium
	}
	return SizeCompact
}

// HeightClass is the window's height bucketed into a SizeClass. Most layouts
// only need WidthClass; height is what tells a landscape phone (compact
// height) from a tablet in landscape, which a bottom sheet or a video player
// cares about.
func (w Window) HeightClass() SizeClass {
	switch {
	case w.Height >= heightExpandedMin:
		return SizeExpanded
	case w.Height >= heightMediumMin:
		return SizeMedium
	}
	return SizeCompact
}

// Posture derives the named posture from the fold. See Posture's constants.
func (w Window) Posture() Posture {
	if !w.HasFold || w.Fold.State != FoldHalfOpened {
		return PostureNormal
	}
	if w.Fold.Orientation == FoldHorizontal {
		return PostureTabletop
	}
	return PostureBook
}

// Dark reports whether the host says the system is in dark mode. False
// before a report and from a host that sends no scheme.
func (w Window) Dark() bool {
	return w.ColorScheme == ColorSchemeDark
}

// SeparatingFold returns the fold when content should be laid out around it,
// which is the one question a two-pane layout asks. A non-separating fold
// (a flat, continuous panel) is reported as none, since there is nothing to
// avoid.
func (w Window) SeparatingFold() (Fold, bool) {
	if w.HasFold && w.Fold.Separating {
		return w.Fold, true
	}
	return Fold{}, false
}

// hostEventWindow is the host event core consumes into the record below.
// Held to the shells by mobile/verify's TestWindowEventSpellingsAgree.
const hostEventWindow = "window"

var (
	windowMu     sync.RWMutex
	windowRecord Window
	windowSubs   = map[int]func(Window){}
	windowNext   int
)

// CurrentWindow reports the last window the host announced; the zero Window
// (Received false) until it has announced one.
func CurrentWindow() Window {
	windowMu.RLock()
	defer windowMu.RUnlock()
	return windowRecord
}

// OnWindow subscribes fn to window changes. The returned function cancels the
// subscription; calling it more than once is harmless.
//
// Process-wide like OnLifecycle, and for the same reason: one app, one
// window. fn runs on whichever goroutine delivered the event and must not
// block; writing State and calling RequestRender are fine from there.
func OnWindow(fn func(Window)) (cancel func()) {
	windowMu.Lock()
	defer windowMu.Unlock()
	id := windowNext
	windowNext++
	windowSubs[id] = fn
	return func() {
		windowMu.Lock()
		defer windowMu.Unlock()
		delete(windowSubs, id)
	}
}

// ReceiveWindow is the typed entry point for a host that reports in Go (a
// test, an embedder). The JSON hosts arrive through
// ReceiveHostEvent("window", ...), which decodes into this.
//
// Validation is split by what a bad value would do downstream:
//
//   - A negative, NaN or infinite size drops the whole report. A layout that
//     divides by the width or sizes a pane from it would otherwise produce
//     nonsense, and the previous report is a better guess than garbage.
//   - A fold whose state or orientation is not one core knows is dropped on
//     its own and the size kept, the same forward-compatibility stance as
//     ReceiveLifecycle: a newer shell's fifth posture must not reach a
//     switch in an older app that has no arm for it, but the window it
//     measured is still true.
//
// Received is set here, whatever the caller passed, since arriving through
// this function is what receiving means. A repeat of the current window is
// absorbed silently. Subscribers are notified outside the lock.
func ReceiveWindow(w Window) {
	if !validLength(w.Width) || !validLength(w.Height) {
		return
	}
	if w.HasFold && !validFold(w.Fold) {
		w.HasFold = false
	}
	if !w.HasFold {
		// Normalized so two reports that differ only in a stale Fold behind
		// HasFold=false compare equal and dedupe.
		w.Fold = Fold{}
	}
	if !validInsets(w.Insets) {
		// Dropped on their own, like an unknown fold: a nonsense inset is no
		// reason to throw away a window that was measured correctly, and zero
		// is the same value a host with no system bars sends.
		w.Insets = SafeInsets{}
	}
	w.Received = true

	windowMu.Lock()
	if w == windowRecord {
		windowMu.Unlock()
		return
	}
	windowRecord = w
	fns := make([]func(Window), 0, len(windowSubs))
	for _, fn := range windowSubs {
		fns = append(fns, fn)
	}
	windowMu.Unlock()

	for _, fn := range fns {
		fn(w)
	}
}

func validLength(v float64) bool {
	return v >= 0 && !math.IsNaN(v) && !math.IsInf(v, 0)
}

// validInsets rejects a set with any negative, NaN or infinite edge. Unlike
// the fold there is no vocabulary to check — an inset is only a length —
// and a negative one is the giveaway of a unit conversion that divided by a
// zero density.
func validInsets(in SafeInsets) bool {
	return validLength(in.Top) && validLength(in.Bottom) &&
		validLength(in.Left) && validLength(in.Right)
}

func validFold(f Fold) bool {
	switch f.State {
	case FoldFlat, FoldHalfOpened:
	default:
		return false
	}
	switch f.Orientation {
	case FoldVertical, FoldHorizontal:
	default:
		return false
	}
	b := f.Bounds
	return validLength(b.Width) && validLength(b.Height) &&
		!math.IsNaN(b.X) && !math.IsInf(b.X, 0) &&
		!math.IsNaN(b.Y) && !math.IsInf(b.Y, 0)
}

// receiveWindow decodes the "window" host event. The payload every host
// writes:
//
//	width   number   window width in layout units
//	height  number   window height in layout units
//	fold    object   absent when no fold crosses the window, else:
//	  state        string   "flat" | "half_opened"
//	  orientation  string   "vertical" | "horizontal"
//	  separating   bool
//	  occluding    bool
//	  x, y, width, height   number   the fold's bounds, window coordinates
//	insets  object   absent from a host with no system bars, else:
//	  top, bottom, left, right   number   layout units
//	scheme  string   "light" | "dark"; absent, or any other value, leaves
//	                 ColorScheme empty
//	keyboard bool    whether the software keyboard is on screen; absent (a
//	                 browser, an older shell) or not a bool reads as false
//
// A report with no width or height is dropped: a host that measured nothing
// has nothing to say, and a zero default would read as a zero-sized window.
//
// Both objects are optional and every key inside them defaults to zero, so a
// shell built before either was added decodes without error — which is the
// point of a JSON payload rather than a positional one.
func receiveWindow(data map[string]any) {
	width, okW := numberProp(data, "width")
	height, okH := numberProp(data, "height")
	if !okW || !okH {
		return
	}
	w := Window{Width: width, Height: height}
	if f, ok := data["fold"].(map[string]any); ok {
		state, _ := f["state"].(string)
		orient, _ := f["orientation"].(string)
		sep, _ := f["separating"].(bool)
		occ, _ := f["occluding"].(bool)
		x, _ := numberProp(f, "x")
		y, _ := numberProp(f, "y")
		fw, _ := numberProp(f, "width")
		fh, _ := numberProp(f, "height")
		w.HasFold = true
		w.Fold = Fold{
			State:       FoldState(state),
			Orientation: FoldOrientation(orient),
			Separating:  sep,
			Occluding:   occ,
			Bounds:      WindowRect{X: x, Y: y, Width: fw, Height: fh},
		}
	}
	if in, ok := data["insets"].(map[string]any); ok {
		top, _ := numberProp(in, "top")
		bottom, _ := numberProp(in, "bottom")
		left, _ := numberProp(in, "left")
		right, _ := numberProp(in, "right")
		w.Insets = SafeInsets{Top: top, Bottom: bottom, Left: left, Right: right}
	}
	// Only the two words: an unknown value is from a host this core does not
	// understand, and "not reported" is the honest reading of it.
	if scheme, _ := data["scheme"].(string); scheme == string(ColorSchemeLight) || scheme == string(ColorSchemeDark) {
		w.ColorScheme = ColorScheme(scheme)
	}
	// A JSON bool or nothing. A number or a string here is a shell this core
	// does not understand, and "no keyboard" is the reading that changes no
	// layout, the same stance as an unknown scheme.
	w.KeyboardUp, _ = data["keyboard"].(bool)
	ReceiveWindow(w)
}

// resetWindowForTest returns the record and subscriptions to their initial
// state so one test's reports cannot leak into the next.
func resetWindowForTest() {
	windowMu.Lock()
	defer windowMu.Unlock()
	windowRecord = Window{}
	windowSubs = map[int]func(Window){}
}
