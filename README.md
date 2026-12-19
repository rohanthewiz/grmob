# GrMob

**Native mobile apps in pure, idiomatic Go.**

You write views, state and logic as ordinary Go functions. GrMob renders them
as real native components — Jetpack Compose on Android, SwiftUI on iOS — and
the same code runs in the browser through WebAssembly. There is no template
language, no JavaScript, no manual bridge to wire up.

<p align="center">
  <img src="docs/images/hero.png" alt="Three GrMob screens: a todo list, a signup form with validation, and a tabbed feed" width="100%">
</p>

<p align="center">
  <em>Every screenshot in this README comes from a real GrMob app in this repository, captured from the browser build after tapping and typing through the same event path a finger would use. They're kept honest automatically: <code>wasm/shots</code> re-takes them, and <code>internal/shotclaims</code> checks that they still match the apps.</em>
</p>

> **Upgrading to v0.3.0?** The widget library moved from
> `github.com/rohanthewiz/grmob/components` to `github.com/rohanthewiz/grmob/comps`.
> See [Upgrading](#upgrading) for the one-line fix.

---

## A Simple Counter app

At its heart, a GrMob app is just a Go function: it receives a context and
returns a view describing what should appear on screen. When the app's state
changes, GrMob calls the function again and updates the screen to match.

The example below is a complete, working counter app — a title, a count, and
two buttons to change it. It isn't just a snippet: you'll find it as a real
package in this repository at [`examples/counter`](examples/counter), so you
can run it and experiment with it yourself.

```go
// examples/counter/app.go
package counter

import (
    "fmt"

    "github.com/rohanthewiz/grmob/core"
)

func App(ctx *core.Context) core.View {
    count := core.NewState(ctx, 0)

    return core.SafeArea(
        core.Column(
            core.Gap(12),
            core.Padding(24),
            core.Text("Counter", core.FontSize(28), core.FontWeight(core.Bold)),
            core.Text(fmt.Sprintf("Count: %d", count.Get())),
            core.Row(
                core.Gap(8),
                core.Button("−", func() { count.Set(count.Get() - 1) }),
                core.Button("+", func() { count.Set(count.Get() + 1) }),
            ),
        ),
    )
}
```

<p align="center">
  <img src="docs/images/counter.png" alt="The counter app after three taps of the plus button, showing Count: 3" width="420">
</p>

This small example shows three ideas that the rest of GrMob is built on:

1. **Views are ordinary values.** `core.Column(...)` simply returns a value, so
   building a screen is just calling functions. Want a section on screen? Call
   the function that builds it. Don't want it? Don't call it.
2. **`App` is called again whenever the screen needs updating.** Each time, it
   reads the current state, builds a fresh tree and returns it. It never
   changes the screen directly, and it shouldn't block or do slow work — for
   timers, side effects and background work, use
   [hooks](docs/concepts/state-and-hooks.md).
3. **Calling `count.Set` is all it takes to update the screen.** Setting state
   tells GrMob that something changed. GrMob then calls `App` again, compares
   the new tree with the previous one, and sends only the differences to the
   renderer — Android, iOS or the browser.

To run the screen on a device, the app registers it once, in an `init`
function. That's the only hookup GrMob needs: the Android and iOS shells and the
browser host all find your app this way. These two declarations complete
`examples/counter/app.go`:

```go
func init() {
    mobile.Register(core.NewContext(), App)
}

// AppName gives gomobile a bindable symbol so this package links in.
func AppName() string { return "Counter" }
```

---

## Getting started

GrMob is a Go module and needs **Go 1.26 or newer**. We recommend **Go 1.26.8**,
the version `go.mod` declares and CI tests against. If you have an older 1.26
release, that's fine too: with the default `GOTOOLCHAIN=auto`, the `go` command
downloads 1.26.8 for you the first time it builds GrMob.

### Create a new app

The `grmob` command sets up a new app in its own module. You can run it in the
browser right away — no simulator, device, mobile SDK or npm required — and
build it for Android and iOS whenever you've installed their SDKs:

```bash
go run github.com/rohanthewiz/grmob/cmd/grmob@latest new myapp
cd myapp
./dev.sh          # Start a dev server  http://localhost:8080 — rebuilds and hot-swaps on every save
go test ./app     # drive the app from a plain Go test
```

Your new app starts out as a counter like the one above, in `myapp/app/app.go`,
already registered for every target. When you're ready to try it on a phone,
these commands take it from there:

```bash
go tool grmob doctor    # what this machine can build, and what to install
go tool grmob android   # APK: Android SDK + NDK, JDK 17+ (-install puts it on a device, -fast binds one ABI)
go tool grmob ios       # simulator build: Xcode + xcodegen (-run launches it, -open opens Xcode)
go tool grmob web       # browser build; warns when wasm/index.html is not go.mod's grmob page (-refresh re-renders it)
go tool grmob upgrade   # bring android/ and ios/ up to go.mod's grmob, keeping your edits (-diff previews)
```

If `go tool grmob` says it doesn't know the tool, your app was probably created
by an older `grmob new` and its `go.mod` is missing the
`tool github.com/rohanthewiz/grmob/cmd/grmob` line. Add it once with
`go get -tool github.com/rohanthewiz/grmob/cmd/grmob`. Alternatively,
`go run github.com/rohanthewiz/grmob/cmd/grmob <command>` works in any app.

**Keeping up to date is simple.** Everything GrMob provides — the browser host
(`webhost`), the runtime JavaScript and the dev server — is taken from the
GrMob version in your app's `go.mod` at build time. Upgrade GrMob and you
upgrade all of it; there's no copied runtime to go stale or patch by hand.

The one exception is the native shells. The first native build copies them
into `android/` and `ios/`, because those are yours to customize (your app's
icon, its permissions, and so on). Their renderer sources still follow
`go.mod` on every build. For everything else, the build lets you know when
GrMob has changed something, and `go tool grmob upgrade` merges those changes
into your edited copy.

The [Getting Started guide](docs/getting-started.md#create-a-new-app) covers
all of this in more detail.

### Add GrMob to an existing project

Already have a Go module? Just add GrMob as a dependency:

```bash
go get github.com/rohanthewiz/grmob
```

### Try the apps in this repository

If you've cloned this repository, the quickest way to see GrMob in action is to
run the interactive tutorial in your browser — no simulator, device or npm
needed:

```bash
./build.sh        # compiles the app to wasm/main.wasm
go run ./serve    # serves it on http://localhost:8080
```

While you're writing code, use the dev server instead. Every time you save, it
rebuilds and swaps the new code into the open page without a reload, so you
keep your place on screen. If the build fails, the compile error appears as an
overlay until you fix it:

```bash
go run ./serve -dev
```

---

## How it fits together

Both your app and the GrMob engine are written in Go, and they're compiled into
every target. gomobile packages them as `grmob.aar` for Android and
`GrMob.xcframework` for iOS, the browser loads them as `main.wasm`, and the
HTML exporter is just an ordinary Go call. Each platform adds only a thin
runtime whose job is to apply GrMob's updates (called *patches*) to that
platform's own UI toolkit.

In the diagram below, ↑ is a call into Go and ↓ is what Go sends back.

```mermaid
%%{init: {"flowchart": {"nodeSpacing": 28, "rankSpacing": 42}}}%%
flowchart TB
    %% The same diagram is in docs/concepts/architecture.md; change both.
    subgraph GO["Go · compiled into each target"]
        APP["<b>Your app package</b><br/>App(ctx) → View<br/>on core · comps · hooks"]
        MGR["<b>render.Manager</b><br/>render pass, then<br/>reconcile.Diff → patches"]
        MOB["<b>mobile</b><br/>gomobile bridge"]
        WH["<b>webhost</b><br/>syscall/js bindings"]
        EXP["<b>htmlout</b><br/>tree exporter"]
        APP -->|"Node tree"| MGR
        MGR --> MOB
        MGR --> WH
        %% One extra dash drops htmlout a rank, level with mobile and webhost.
        APP ---> EXP
    end

    %% Lanes are declared right to left: Mermaid lays sibling subgraphs out
    %% in reverse, so they read Android, iOS, Browser, HTML export.
    subgraph SH["HTML export"]
        DOC["<b>static .html</b><br/>previews · tests"]
    end

    subgraph SW["Browser · main.wasm"]
        JS["<b>grmob-runtime.js</b><br/>applies patches"]
        DOM["<b>DOM</b>"]
        JS --> DOM
    end

    %% The invisible link (~~~) stacks the platform services under the UI
    %% framework, so each native lane stays one column wide.
    subgraph SI["iOS · GrMob.xcframework"]
        IK["<b>Swift runtime</b><br/>applies patches"]
        IC["<b>SwiftUI</b><br/>Renderer.swift"]
        IS["<b>iOS frameworks</b><br/>permissions · location<br/>audio · notifications"]
        IK --> IC
        IC ~~~ IS
        IK <--> IS
    end

    subgraph SA["Android · grmob.aar"]
        AK["<b>Kotlin runtime</b><br/>applies patches"]
        AC["<b>Jetpack Compose</b><br/>Renderer.kt"]
        AS["<b>Android APIs</b><br/>permissions · location<br/>audio · notifications"]
        AK --> AC
        AC ~~~ AS
        AK <--> AS
    end

    MOB <-->|"JNI<br/>↑ Trigger* · host events<br/>↓ patches · system events"| AK
    MOB <-->|"cgo<br/>↑ Trigger* · host events<br/>↓ patches · system events"| IK
    WH <-->|"↑ ReceiveEvent · HostEvent<br/>↓ patches · system events"| JS
    EXP --> DOC
```

The native shells talk to Go through the `mobile` package. gomobile can only
pass simple types across the language boundary (strings, ints, bools and
single-method interfaces), so trees, patches and event data all travel as JSON
text. Everything stays inside your app's process — over JNI on Android and cgo
on iOS — so there's no server and no inter-process communication involved.

| Direction | Call | What it carries |
| --- | --- | --- |
| shell → Go | `RenderInitial()` | the first tree, whole, to mount |
| shell → Go | `TriggerCallback(id)`, with `Text`, `TextEdit`, `Bool` and `Int` variants | a tap, keystroke, toggle or tab change, by callback ID |
| shell → Go | `ReportHostEvent(name, json)` | what the platform noticed: lifecycle, window size, location, heading, a permission answer, audio status, a notification tap |
| Go → shell | `PatchListener.ApplyPatches(json)` | every render pass's patches once it is attached, a tap's as well as a timer's |
| Go → shell | `SystemEventListener.OnSystemEvent(name, json)` | what the app asks of the platform: a toast, a URL to open, audio to play, a notification to post, the keystore |

Both shells send events to Go one at a time from a background thread, keeping
the UI thread free, and apply patches on the main thread in the order they
arrive. Every node is observable state (Compose snapshot state on Android, an
`@Observable` class on iOS), so a patch redraws only the views that actually
use the nodes it changed.

The browser host, `webhost`, speaks the same protocol through a `GrMobWASM`
global that `grmob-runtime.js` calls. `htmlout` doesn't need the protocol at
all: it simply writes one tree out as one HTML document.

To go deeper, [Architecture](docs/concepts/architecture.md) walks through the
whole pipeline, and [Native Android & iOS](docs/platforms/native.md) describes
the full bridge contract.

---

## Learn by doing: the interactive tutorial

The quickest way to learn GrMob is the
**[interactive tutorial](docs/tutorial-interactive.md)** — a GrMob app that
teaches GrMob in 89 live lessons across 8 chapters, each with the explanation,
the code, and a "TRY IT" panel wired to real state.
**[Open it in your browser](https://rohanthewiz.github.io/grmob/)**, or see
[Next: the full tutorial](#next-the-full-tutorial) for the chapter list and how
to run it locally.

---

## A tour in three screens

### Lists, filters and derived state

The todo app is where things start to look like a real app. All of its state
lives in the root view, and each row is simply a function of its data.

```go
// A controlled input: the value goes in, changes come out. The keyboard's
// return key and the Add button are two paths into the same handler.
comps.InputRow{
    Value:       draft.Get(),
    Placeholder: "What needs doing?",
    OnChange:    func(v string) { draft.Set(v) },
    OnSubmit:    addTodo,
    Button:      comps.Button{Label: "Add"},
},

// The list is virtualized — LazyColumn on Android, LazyVStack on iOS — so it
// stays cheap however long it grows. Rows are keyed by todo ID rather than by
// index, so inserting or deleting keeps the remaining rows intact.
core.List(
    core.FlexGrow(1),
    core.For(visible, func(t Todo, _ int) core.View {
        return todoRow(t, setDone, removeTodo)
    }),
)
```

<p align="center">
  <img src="docs/images/todo.png" alt="The todo app with four tasks, two completed, and a Clear completed button" width="420">
</p>

Notice that nothing here refreshes the UI by hand. `visible` and the "2 items
left" count aren't stored anywhere — they're recalculated from the todo list
every time the screen updates, so they can never fall out of sync with it. The
full app is
[`examples/todoapp`](examples/todoapp), and
[Building a Todo App](docs/tutorial-todo.md) walks through it line by line.

### Forms that validate themselves

Instead of scattering validation checks through your event handlers, you
describe them in one place. A form spec lists the fields, the rules for each
one, and *when* an error message should appear:

```go
form := forms.UseForm(ctx, forms.Spec{
    // Each field explains itself once the user is done with it, and every
    // field speaks up on a submit attempt.
    Reveal: forms.RevealOnBlur,
    Fields: []forms.Field{
        {Name: "email", Rules: []forms.Rule{
            forms.Required("We need an address to reach you"),
            forms.Email(""), // "" takes the rule's own default message
        }},
        {Name: "password", Rules: []forms.Rule{
            forms.Required(""),
            forms.MinLen(8, "Use at least 8 characters"),
        }},
        {Name: "confirm", Rules: []forms.Rule{forms.Required("")}},
        {Name: "terms", Rules: []forms.Rule{
            forms.Accepted("Please accept the terms to continue"),
        }},
    },
    // The one check no single field can make, because it has to see another.
    Validate: func(v forms.Values) map[string]string {
        if v["confirm"] != v["password"] {
            return map[string]string{"confirm": "The two passwords differ"}
        }
        return nil
    },
})
```

<p align="center">
  <img src="docs/images/signup.png" alt="A signup form showing the error 'The two passwords differ' under the confirm field" width="420">
</p>

The reveal policy (`Reveal`) makes a big difference to how the form feels.
`RevealOnTouch` would complain that an email address is invalid after just two
characters, while the default, `RevealOnSubmit`, would make someone fill in all
four fields before telling them about a problem with the first. `RevealOnBlur`
waits until the user leaves a field. See
[`examples/signup`](examples/signup) and
[Forms & Validation](docs/concepts/forms.md).

### Tabs, widgets and native lists

GrMob comes with `comps`, a widget library built on `core` — buttons, cards,
chips, tabs, accordions, form fields and more — so you don't have to build
every card and button yourself before you can make a screen.

```go
core.TabView(
    core.SelectedIndex(tab.Get()),
    core.OnTabChange(func(i int) { tab.Set(i) }),
    core.Tabs(
        core.Tab("Counter", ""),
        core.Tab("Form", ""),
        core.Tab("Feed", ""),
        core.Tab("Audio", ""),
    ),
    core.Content(counterTab(), formTab(), feedTab(), audioTab()),
)
```

<p align="center">
  <img src="docs/images/tabs-list.png" alt="A tabbed demo app on the Feed tab, showing a scrollable article list with one row selected" width="420">
</p>

The tab bar is drawn by each platform's renderer rather than by your code, so
it looks and behaves just like a native tab bar. This demo is
[`examples/mobileapp`](examples/mobileapp); the whole catalogue is in
[the widget library](docs/components.md).

---

## Conditional rendering

Because views are just values, you can use ordinary Go `if` statements to
decide what to show. But to keep your layout readable, GrMob also provides
`If`, `IfElse`, `Match` and `When`, which you can use right inside a tree:

```go
core.If(user.Get() != "", core.Text("Welcome, "+user.Get()))

core.IfElse(isLoading.Get(),
    core.Text("Loading..."),
    core.Text("Ready"),
)

core.Match(status.Get(),
    core.Case("success", core.Text("✅ Success")),
    core.Case("error", core.Text("❌ Error")),
    core.Default[string](core.Text("ℹ️ Idle")),
)

core.MatchBool(
    core.When(user.Get() == "", core.Text("👋 Welcome Guest")),
    core.When(user.Get() == "admin", core.Text("🛠️ Admin Panel")),
    core.Otherwise(core.Text("Logged in as "+user.Get())),
)
```

For a single optional child, style or handler inside a container, use
`MaybeProp`.

---

## Events

You can attach a callback to any element, using either the general-purpose `On`
helper or the `ButtonWithEvent` constructor:

```go
core.Column(
    core.Text("Tap the box"),
    core.On("Click", func() { fmt.Println("Column clicked") }),
)

core.ButtonWithEvent("Hold", "TouchStart", func() {
    fmt.Println("Button touched")
})
```

You don't need to write any bridge code for events or hardware access — GrMob
handles that for you. See [Events & Callbacks](docs/concepts/events.md) for
more.

---

## Your own components

Making your own building blocks is easy. A **component** is any Go value with a
`Render(ctx *core.Context) *core.Node` method, built entirely out of other
views. There's nothing to register, no lifecycle methods to implement, and no
Kotlin, Swift or JavaScript to write, because everything eventually comes down
to primitives (`Text`, `Row`, `Button`, …) that every platform already knows
how to draw.

You'll see these four terms throughout the docs, and they always mean the same
thing:

| Word | Means |
|---|---|
| **View** | the interface, `Render(ctx) *Node`. Each of the other three is a View. |
| **Primitive** | a `core` constructor whose node type a host draws itself |
| **Component** | a View written in Go from other Views, such as an app's screens |
| **Widget** | a reusable component: a struct with named fields, like everything in `comps` |

Here's a small widget — just a struct with a `Render` method:

```go
// Tally is a labelled count with the number in a pill. No hooks.
type Tally struct {
    Label   string
    Count   int
    Variant comps.Variant    // the pill's colour role; zero is the theme's primary
    Style   []core.StyleProp // applied after the widget's own props
}

func (w Tally) Render(ctx *core.Context) *core.Node {
    t := ctx.Theme() // every colour and size comes from the theme
    n := strconv.Itoa(w.Count)
    fill := w.Variant.Color(t)
    items := []core.PropsAndChildren{
        core.Padding(0), // a control clears the theme's screen inset
        core.Gap(float64(t.Spacing.SM)),
        core.AccessibilityLabel(w.Label + ", " + n), // read as one phrase
    }
    for _, sp := range w.Style { // the caller's Style last, so it wins
        items = append(items, sp)
    }
    items = append(items,
        core.Text(w.Label, core.UseStyle(t.Typography.Body), core.FlexGrow(1)),
        core.Text(n, core.UseStyle(t.Typography.Caption),
            core.BackgroundColor(fill), core.TextColor(w.Variant.Ink(t, fill)),
            core.PaddingHorizontal(t.Spacing.SM), core.BorderRadius(999)),
    )
    return core.Row(items...).Render(ctx)
}
```

To work correctly, every component follows three rules:

1. Build a fresh tree each time, and never change a node after returning it.
2. Either use no hooks at all, or call every hook before any `if` or other
   branch, and render the component every time.
3. Never register a nil callback.

A reusable widget follows three more:

4. Take its look from the theme, and apply the caller's `Style` last so it
   wins.
5. Tell screen readers its role, name and state.
6. Make sure every field's zero value means something sensible.

If you find something you can't build within these rules — because it needs a
node type, style field or role that core doesn't have yet — that's a gap in
core rather than something a component should work around.

The full contract is described on [`core.View`](docs/api/core-views.md), and
[Components](docs/concepts/components.md) walks through each rule with worked
examples and tests. If you use an AI coding agent,
[`ai_docs/SKILL-component.md`](ai_docs/SKILL-component.md) packages the same
material as a skill, including the full checklist for contributing a widget to
`comps`.

---

## How a tap becomes a pixel

Here's what happens between a user tapping a button (or a timer firing) and
the screen updating:

```mermaid
sequenceDiagram
    participant U as User / timer
    participant M as render.Manager
    participant A as App(ctx)
    participant R as Reconciler
    participant N as Native renderer

    U->>M: tap (callback ID)
    M->>M: run handler (state changes)
    M->>A: render pass
    A-->>M: new Node tree
    M->>R: Diff(old, new)
    R-->>M: patches
    M-->>N: patch JSON
    N->>N: apply to native views
```

Each step is explained in more detail in its own page:
[Architecture](docs/concepts/architecture.md) for the whole pipeline,
[Events & Callbacks](docs/concepts/events.md) for the dispatch path,
[Reconciliation](docs/concepts/reconciliation.md) for the diff.

---

## One app, four targets

The same Go app runs on four targets. On each one, a renderer turns GrMob's
`Node` tree into real UI, then applies each update (patch) to keep the screen
current.

| Target | Renderer |
| --- | --- |
| **Android** | Jetpack Compose (`android/`) |
| **iOS** | SwiftUI (`ios/`) |
| **Browser** | the DOM, via WebAssembly and `wasm/grmob-runtime.js` |
| **HTML export** | `htmlout`, for previews and byte-for-byte snapshot tests |

Within this repository, the native build scripts take the app package to build
as an argument. Any package whose `init` calls `mobile.Register` works, and all
the examples do:

```bash
go install golang.org/x/mobile/cmd/gomobile@latest golang.org/x/mobile/cmd/gobind@latest
gomobile init

android/build.sh ./examples/todoapp   # -> android/app/libs/grmob.aar
ios/build.sh ./examples/todoapp       # needs full Xcode; produces the xcframework
```

Then open `android/` in Android Studio, or the Xcode project under `ios/`.
[Native Android & iOS](docs/platforms/native.md) has the full walkthrough,
including the bridge contract the shells implement.

Those scripts are for working inside this repository. For an app you created
with `grmob new`, use `grmob android` and `grmob ios` from your app's own folder
instead (see [Getting started](#getting-started)). They take care of
everything for you — checking the SDKs, copying the shell into your app,
building gomobile from your app's dependencies, and running Gradle or Xcode —
so there's no need to install gomobile globally.

---

## What's in the box

- **Declarative views** — compose with pure functions and fluent props
- **State & hooks** — `NewState`, `UseInterval`, `UseTimeout`, `UseEffect`,
  `UseMemo`, `UseReducer`, `UsePermission`
- **Styling & theming** — functional styling, centralized design tokens,
  inheritance
- **Widget library** — `comps`: buttons, cards, chips, tabs, accordions,
  form fields
- **Your own components** — any struct with a `Render` method; no
  registration and no platform code
- **Forms** — validation rules, cross-field checks, reveal policies, server
  errors
- **Navigation** — a `Navigator` with modals and toasts
- **Permissions** — camera, microphone, location and the media store
- **Camera & code scanning** — `TakePhoto` for the platform's own camera, a
  live `CameraView` with your overlay on top, and `OnBarcode` to read QR and
  product codes with each platform's own detector (ML Kit, AVFoundation,
  `BarcodeDetector`). Tutorial lesson 4.46 builds a pairing scanner and a
  stock counter; see [Scanning codes](docs/platforms/native.md#scanning-codes)
- **Reactive runtime** — diffing engine with `patch` and `mount`, dirty-flag
  detection, cached subtrees
- **Robustness** — error boundaries and a zero-cost debug mode
- **WebAssembly** — the same app in the browser

### The source tree

- `core/` – Node, View, Context, State, Style, theming, navigation, focus, error boundaries, debug mode
- `hooks/` – `UseInterval`, `UseTimeout`, `UseEffect`, `UseMemo`, `UseReducer`
- `comps/` – the widget library built on `core`
- `forms/` – form state and validation
- `permission/` – ask the platform for the camera, the microphone, location or the media store
- `reconcile/` – the diff engine that turns two trees into a patch list
- `render/` – the render manager: passes, dirty tracking, callback dispatch, patch pumping
- `mobile/` – the gomobile-bindable bridge the native shells talk to
- `android/`, `ios/`, `wasm/` – the Compose, SwiftUI and WebAssembly hosts
- `htmlout/`, `jsonout/` – exporters for previews, snapshot tests and tooling
- `examples/` – complete apps, including the interactive tutorial and the todo app

---

## Developing with GrMob

GrMob is designed to be easy to test and debug:

- **Test your app with plain Go tests.** Create a test app with
  `grmobtest.New(t, App)`, then use `Tap`, `Type` and `HasText` to drive it
  through the same tree a real host receives. No simulator or browser needed.
- **Take HTML snapshots** of your views with `htmlout` and check them byte for
  byte.
- **See exactly what changed** on any update: `reconcile.Diff` returns plain
  `[]Patch` values, and `RenderAgain` / `TriggerCallback` return the same
  patches as JSON.
- **Turn on debug mode** in development builds. It flags cursor drift,
  duplicate keys, unknown items and panics, and costs nothing when it's off.

### Working on GrMob itself

Every renderer has a verification harness that replays the Go engine's own
patch transcripts against it, which keeps all the targets in step:

```bash
go test ./...            # the engine, the exporter and every source pin
wasm/verify/run.sh       # the JS runtime, replayed — plus a headless-Chrome
                         #   pass for the five keyboard facts a shimmed DOM
                         #   cannot answer
ios/verify/run.sh        # the Swift data layer, replayed and type-checked
android/verify/run.sh    # the Kotlin decomposition, on a plain JVM
```

None of them needs a simulator, a device, npm or the network. If a harness's
toolchain isn't installed, it skips instead of failing.

CI's Go job starts with `gofmt -l .`, and if that fails, nothing after it runs —
not even the tests. To catch this before you push, the repository includes a
pre-push hook that runs the same check. Git doesn't enable hooks in a fresh
clone automatically, so turn it on once per checkout:

```bash
git config core.hooksPath .githooks   # .githooks/pre-push: refuse a push CI would fail at gofmt
```

There's one optional step that does use the network, and nothing above depends
on it. The accessibility checks are all based on ARIA facts stored in a single
generated file, `aria/verify/testdata/aria.json`, which is produced from the
W3C specification's own machine-readable role definitions:

```bash
sh aria/fetch.sh         # the published spec — 1.4MB, deliberately not committed
go run ./aria/gen        # -> aria/verify/testdata/aria.json
```

The generated file is committed, so `go test ./...` just reads it and never
fetches anything; the test that compares it with the specification skips when
no download is present. (Generating it the first time corrected four facts
that had been copied by hand and that no test could have caught — see
`aria/verify/doc.go`.)

The API reference is generated in a similar way, from the packages' own doc
comments. It needs only the Go toolchain — no network:

```bash
go run ./internal/apidoc/gen   # -> docs/api/
```

It's committed too, and `go test ./...` fails if it no longer matches the code.
So if you change an exported signature and forget to regenerate the docs, you
get a failing build instead of documentation that's quietly wrong.

---

## Upgrading

### Apps created with v0.3.0: fixing horizontal scrolling

`grmob new` copies `wasm/index.html` into your app once, and later versions of
GrMob leave it alone unless you ask. Unfortunately, the page that shipped with
v0.3.0 gives every `Scroll` the rule `flex: 1 1 0; min-height: 0`. Inside a
column, that gives it zero height to start from, so a **horizontal** `Scroll`
(such as a scrollable `ChipStrip` or a `StepIndicator`) collapses to 0px tall
and its content spills out.

If you haven't edited the page, the easiest fix is to regenerate it from the
GrMob version in your `go.mod` (this overwrites the file, so commit first):

```bash
go run github.com/rohanthewiz/grmob/cmd/grmob web -refresh
```

If you have edited it, add these two rules after the existing
`#app [data-node-type="Scroll"]` rule in your app's `wasm/index.html`:

```css
#app [data-node-type="Scroll"][style*="flex-direction: row"] {
  flex: 0 0 auto;
}
#app [style*="flex-direction: row"] > [data-node-type="Scroll"][style*="flex-direction: row"] {
  flex: 1 1 0; min-width: 0;
}
```

The first rule keeps a horizontal `Scroll` as tall as its content. The second
lets one inside a row fill the row's width again. Both match the inline
`flex-direction: row` the runtime writes; see
[the WASM host page](docs/platforms/wasm.md) for the full rule set.

### v0.2.x → v0.3.0: `components` is now `comps`

The widget library's package, and its import path, were renamed. That's the
only change: every type, field, function and constant is spelled exactly as
before, and nothing sent to the renderers changed — including
`RichToolLink`'s value, `"components:link"`, so a toolbar configuration you
stored keeps working.

| v0.2.x | v0.3.0 |
|---|---|
| `import "github.com/rohanthewiz/grmob/components"` | `import "github.com/rohanthewiz/grmob/comps"` |
| `components.Button{Label: "Add"}` | `comps.Button{Label: "Add"}` |

To update your code, run these from your module's root:

```bash
go get github.com/rohanthewiz/grmob@v0.3.0
grep -rl --include='*.go' 'grmob/components' . | xargs perl -pi -e \
  's{grmob/components"}{grmob/comps"}; s{\bcomponents\.(?=[A-Z])}{comps.}g'
go build ./...
```

The second substitution only rewrites `components.` when it's followed by a
capitalised name (which is how exported symbols are spelled), and only in files
that import the package. If you imported it under an alias, only the path
changes and your alias keeps working.

One thing to watch for: if you have your own variable or field named
`components` and call exported methods on it (such as `components.Len()`), it
will have been rewritten too. Don't worry — the compiler will point it out.

---

## Next: the full tutorial

<p align="center">
  <img src="docs/images/tutorial-contents.png" alt="The tutorial's contents screen, showing 0 of 89 lessons opened and the Chapter 1 lesson list" width="360">
  &nbsp;&nbsp;
  <img src="docs/images/tutorial-lesson.png" alt="Tutorial lesson 1.1, with syntax-highlighted Go and a live TRY IT panel below it" width="360">
</p>

This README is just the short version. The best introduction is the
**[interactive tutorial](docs/tutorial-interactive.md)** — a GrMob app that
teaches GrMob, in 89 lessons across 8 chapters. Every lesson is a live screen:
the explanation, the code under discussion, and a "TRY IT" panel wired to real
state and callbacks, from your first `Column` through theming, navigation and
error boundaries.

**Run it in your browser, right now:** <https://rohanthewiz.github.io/grmob/>

Or run it locally from [`examples/tutorial`](examples/tutorial):

```bash
go run ./serve -dev
```

| Chapter | Lessons | |
| --- | --- | --- |
| 1 — Views & Layout | 5 | Views as plain Go values, and the flex layout system |
| 2 — State, Events & Lists | 6 | `NewState`, callbacks, keyed and virtualized lists |
| 3 — Hooks & Effects | 5 | Timers, effects, memos and reducers |
| 4 — The Widget Library | 46 | Everything in `comps`, screen by screen |
| 5 — Forms & Validation | 9 | Rules, cross-field checks and reveal policies |
| 6 — Navigation & Overlays | 8 | The `Navigator`, modals and toasts |
| 7 — Theming & Styling | 5 | Tokens, themes and style inheritance |
| 8 — Robustness | 5 | Error boundaries, debug mode and cached subtrees |

Once you've finished it, [Building a Todo App](docs/tutorial-todo.md) is an
in-depth, start-to-finish walkthrough covering the rules of hooks, controlled inputs with
Enter-to-submit, the virtualized keyed `List`, theming pitfalls, accessibility,
testing at three levels, and shipping the same Go code to the iOS simulator and
the Android emulator.

The rest of the documentation lives in [`docs/`](docs); a good place to start is
[Getting Started](docs/getting-started.md). For exact function signatures, see
the [API Reference](docs/api/index.md). It has one page per public package,
generated from the packages' own doc comments, so you can read it right here as
markdown and it always matches the source.

To browse all the docs as a website, with a sidebar, search-friendly URLs and
rendered diagrams, run:

```sh
./docs.sh            # http://localhost:8000/
```

This serves `mkdocs.yml` and `docs/` using
[gkdocs](https://github.com/rohanthewiz/gkdocs). The pages are ordinary
mkdocs-compatible markdown, so you can use mkdocs itself if you prefer.

---

## 📃 License

MIT License © 2026 Rohan Allison · © 2025 Ismael Matsinhe
