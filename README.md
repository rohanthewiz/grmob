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
  <em>Every screenshot in this README is a real GrMob app — the examples in this repository, driven through the same event path a finger takes and captured from the browser build. <code>wasm/shots</code> re-takes them; <code>internal/shotclaims</code> is what holds them to still being true.</em>
</p>

> **Upgrading to v0.3.0?** The widget library moved from
> `github.com/rohanthewiz/grmob/components` to `github.com/rohanthewiz/grmob/comps`.
> See [Upgrading](#upgrading) for the one-line fix.

---

## Your first app

A GrMob app is a function from a context to a view. That is the whole idea —
here is a complete, working screen, and it is a real package in this
repository rather than a snippet: [`examples/counter`](examples/counter).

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

Three things are worth noticing, and they carry most of the framework:

1. **Views are values.** `core.Column(...)` returns a value; composing a screen
   is calling functions. To include a subtree, call the function that builds
   it; to leave it out, don't.
2. **`App` runs again on every render pass.** It reads state, builds a tree and
   returns. It never mutates the screen directly and must not block — that is
   what [hooks](docs/concepts/state-and-hooks.md) are for.
3. **`count.Set` is the entire update path.** Setting state marks the tree
   dirty; GrMob re-renders, diffs the new tree against the old, and sends only
   the differences to whichever renderer is attached.

To put that screen on a phone, one `init` registers it — that is the whole
integration contract, and the native shells and the browser host both use it.
The rest of `examples/counter/app.go` is these two declarations:

```go
func init() {
    mobile.Register(core.NewContext(), App)
}

// AppName gives gomobile a bindable symbol so this package links in.
func AppName() string { return "Counter" }
```
---

## Running Apps

### Start your own app

#### Create New
The `grmob` command creates an app in its own module. It runs in the browser
from the first command — no simulator, no device, no SDKs, no npm — and builds
for Android and iOS once their SDKs are installed:

```bash
go run github.com/rohanthewiz/grmob/cmd/grmob@latest new myapp
cd myapp
./dev.sh          # Start a dev server  http://localhost:8080 — rebuilds and hot-swaps on every save
go test ./app     # drive the app from a plain Go test
```

`myapp/app/app.go` starts as a counter like the one above, already registered
for every target. When you want it on a phone:

```bash
go tool grmob doctor    # what this machine can build, and what to install
go tool grmob android   # APK: Android SDK + NDK, JDK 17+ (-install puts it on a device, -fast binds one ABI)
go tool grmob ios       # simulator build: Xcode + xcodegen (-run launches it, -open opens Xcode)
go tool grmob web       # browser build; warns when wasm/index.html is not go.mod's grmob page (-refresh re-renders it)
go tool grmob upgrade   # bring android/ and ios/ up to go.mod's grmob, keeping your edits (-diff previews)
```

GrMob is a Go module and needs Go 1.26+. The recommended version is
**Go 1.26.8**, the version `go.mod` declares and CI tests against. An older
1.26 release still works: with the default `GOTOOLCHAIN=auto`, the `go`
command downloads 1.26.8 the first time it builds GrMob.

An app whose `go.mod` has no `tool github.com/rohanthewiz/grmob/cmd/grmob` line
(one made by an older `grmob new`) adds it once with
`go get -tool github.com/rohanthewiz/grmob/cmd/grmob`; `go run
github.com/rohanthewiz/grmob/cmd/grmob <command>` also works in any app.

Everything GrMob owns — the browser host (`webhost`), the runtime JavaScript,
the dev server — comes from the GrMob version in the app's `go.mod`, at build
time. Upgrading GrMob upgrades all of it, and there is no copied runtime to go
stale or hand-patch. The one exception is the native shells: the first native
build copies them into `android/` and `ios/`, because an app edits them (its
icon, its permissions). Their renderer sources still follow `go.mod` on every
build; for the rest, a build notes when GrMob has changed it and
`go tool grmob upgrade` merges the changes into your edited copy.
[Getting Started](docs/getting-started.md#start-your-own-app) has the rest.

#### Existing App
To add GrMob to a module you already have do:

```bash
go get github.com/rohanthewiz/grmob
```

### Run this repository's apps

Inside a checkout, the fastest way to see a GrMob app is the browser build of
the interactive tutorial — no simulator, no device, no npm:

```bash
./build.sh        # compiles the app to wasm/main.wasm
go run ./serve    # serves it on http://localhost:8080
```

While you are writing code, use the dev server instead. It rebuilds on every
save and hot-swaps the new module into the open page without a reload, keeping
your place on screen; a compile error shows as an overlay until the next good
build:

```bash
go run ./serve -dev
```

---

## How it fits together

Your app and the whole engine are Go, compiled into every target: gomobile
builds them into `grmob.aar` for Android and `GrMob.xcframework` for iOS, the
browser loads them as `main.wasm`, and the HTML exporter is an ordinary Go
call. Each platform keeps only a thin runtime that applies patches to its own
UI framework. In the diagram, ↑ is a call into Go and ↓ is what Go sends back.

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

The native shells reach Go through the `mobile` package. It narrows the
framework to what gomobile can bind (strings, ints, bools and single-method
interfaces), so trees, patches and event payloads all cross as JSON text. The
calls stay inside the app's process, over JNI on Android and cgo on iOS:
there is no server and no IPC.

| Direction | Call | What it carries |
| --- | --- | --- |
| shell → Go | `RenderInitial()` | the first tree, whole, to mount |
| shell → Go | `TriggerCallback(id)`, with `Text`, `TextEdit`, `Bool` and `Int` variants | a tap, keystroke, toggle or tab change, by callback ID |
| shell → Go | `ReportHostEvent(name, json)` | what the platform noticed: lifecycle, window size, location, heading, a permission answer, audio status, a notification tap |
| Go → shell | `PatchListener.ApplyPatches(json)` | every render pass's patches once it is attached, a tap's as well as a timer's |
| Go → shell | `SystemEventListener.OnSystemEvent(name, json)` | what the app asks of the platform: a toast, a URL to open, audio to play, a notification to post, the keystore |

Both shells send events to Go from one serial thread, off the UI thread, and
apply patches on the main thread in arrival order. Every node is observable
state (Compose snapshot state on Android, an `@Observable` class on iOS), so a
patch redraws only the views that read the nodes it changed. The browser host,
`webhost`, speaks the same protocol through a `GrMobWASM` global that
`grmob-runtime.js` calls, and `htmlout` skips the protocol: it writes one tree
as one HTML document. [Architecture](docs/concepts/architecture.md) walks the
whole pipeline, and [Native Android & iOS](docs/platforms/native.md) has the
full bridge contract.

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

The todo app is the first one that looks like a real app. State lives in the
root view; rows are pure functions of their data.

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

Nothing here refreshes the UI by hand. `visible` and the "2 items left" count
are recomputed from the todo list on every pass instead of being stored, so
they cannot drift out of sync with it. The full app is
[`examples/todoapp`](examples/todoapp), and
[Building a Todo App](docs/tutorial-todo.md) walks through it line by line.

### Forms that validate themselves

Validation is declared, not scattered through handlers. A form spec names its
fields, their rules, and *when* a complaint is allowed to appear:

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

The reveal policy is the part worth dwelling on: `RevealOnTouch` would call an
address invalid two characters in, and the default `RevealOnSubmit` makes
someone fill in four fields before hearing about the first. See
[`examples/signup`](examples/signup) and
[Forms & Validation](docs/concepts/forms.md).

### Tabs, widgets and native lists

`comps` is a widget library built on `core` — buttons, cards, chips,
tabs, accordions, form fields and more — so you are not hand-rolling a card
before you can build a screen.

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

The tab strip is drawn by the renderer, not by your tree, so it looks and
behaves like the platform's own. This demo is
[`examples/mobileapp`](examples/mobileapp); the whole catalogue is in
[the widget library](docs/components.md).

---

## Conditional rendering

Because views are values, showing one thing or another is ordinary Go — but
`If`, `IfElse`, `Match` and `When` say it without breaking the flow of a tree:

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

`MaybeProp` does the same job for a single optional child, style prop or
handler inside a container's argument list.

---

## Events

Any element can carry a callback, through the generic `On` helper or the
`ButtonWithEvent` constructor:

```go
core.Column(
    core.Text("Tap the box"),
    core.On("Click", func() { fmt.Println("Column clicked") }),
)

core.ButtonWithEvent("Hold", "TouchStart", func() {
    fmt.Println("Button touched")
})
```

Events and hardware calls need no manual bridge setup. See
[Events & Callbacks](docs/concepts/events.md).

---

## Your own components

A **component** is any Go value with `Render(ctx *core.Context) *core.Node`,
built entirely out of other views. You don't register it, it has no
lifecycle interface, and it needs no Kotlin, Swift or JavaScript, because it
ends in primitives (`Text`, `Row`, `Button`, …) that every host already
draws. The docs use four words, always in these senses:

| Word | Means |
|---|---|
| **View** | the interface, `Render(ctx) *Node`. Each of the other three is a View. |
| **Primitive** | a `core` constructor whose node type a host draws itself |
| **Component** | a View written in Go from other Views, such as an app's screens |
| **Widget** | a reusable component: a struct with named fields, like everything in `comps` |

A widget is a struct with a `Render` method:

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

Every component keeps three correctness rules:

1. Build a fresh tree, and never change a node after returning it.
2. Use no hooks, or take every hook before any branch and render the
   component on every pass.
3. Never register a nil callback.

A widget keeps three more:

4. Take its look from the theme, and apply the caller's `Style` last.
5. State its role, name and state for screen readers.
6. Give every field a zero value that means something sensible.

If something can't be written under these rules because it needs a node
type, style field or role that core lacks, it is a gap in core, not a
component. The contract is stated on [`core.View`](docs/api/core-views.md),
and [Components](docs/concepts/components.md) walks through each rule with
worked examples and tests. For AI coding agents,
[`ai_docs/SKILL-component.md`](ai_docs/SKILL-component.md) is the same
material as a skill, with the full checklist for contributing a widget to
`comps`.

---

## How a tap becomes a pixel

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

Every arrow has a page of its own:
[Architecture](docs/concepts/architecture.md) for the whole pipeline,
[Events & Callbacks](docs/concepts/events.md) for the dispatch path,
[Reconciliation](docs/concepts/reconciliation.md) for the diff.

---

## One app, four targets

Renderers turn the abstract `Node` tree into real UI and apply the
reconciler's patches to keep it current.

| Target | Renderer |
| --- | --- |
| **Android** | Jetpack Compose (`android/`) |
| **iOS** | SwiftUI (`ios/`) |
| **Browser** | the DOM, via WebAssembly and `wasm/grmob-runtime.js` |
| **HTML export** | `htmlout`, for previews and byte-for-byte snapshot tests |

Both native shells take an app package as their argument — any package whose
`init` calls `mobile.Register` drops in, and the examples all do:

```bash
go install golang.org/x/mobile/cmd/gomobile@latest golang.org/x/mobile/cmd/gobind@latest
gomobile init

android/build.sh ./examples/todoapp   # -> android/app/libs/grmob.aar
ios/build.sh ./examples/todoapp       # needs full Xcode; produces the xcframework
```

Then open `android/` in Android Studio, or the Xcode project under `ios/`.
The full walkthrough, including the bridge contract the shells implement, is
in [Native Android & iOS](docs/platforms/native.md).

Those scripts bind from this repository's root. An app made with `grmob new`
uses `grmob android` and `grmob ios` from its own root instead (see
[Start your own app](#start-your-own-app)): they check the SDKs, copy the
shell into the app, build gomobile from the app's module graph, bind, and run
Gradle or Xcode — no global gomobile install.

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

- Drive the whole engine from a plain Go test: `grmobtest.New(t, App)`, then
  `Tap`, `Type` and `HasText` over the tree a host receives. No simulator, no
  browser.
- Snapshot views as HTML with `htmlout` and pin them byte for byte.
- Inspect any render's patch set directly: `reconcile.Diff` returns plain
  `[]Patch` values, and `RenderAgain` / `TriggerCallback` hand the same set
  back as JSON.
- Turn on debug mode in development builds: it flags cursor drift, duplicate
  keys, unknown items and panics, and costs nothing when off.

Every renderer has a verify harness that replays the Go engine's own patch
transcripts against it, so all the targets stay in step:

```bash
go test ./...            # the engine, the exporter and every source pin
wasm/verify/run.sh       # the JS runtime, replayed — plus a headless-Chrome
                         #   pass for the five keyboard facts a shimmed DOM
                         #   cannot answer
ios/verify/run.sh        # the Swift data layer, replayed and type-checked
android/verify/run.sh    # the Kotlin decomposition, on a plain JVM
```

None of them needs a simulator, a device, npm or the network; each skips
rather than fails when the toolchain it wants is not installed.

CI's Go job starts with `gofmt -l .`, and when that step fails, nothing after
it runs, the tests included. A tracked pre-push hook runs the same check on the
commits you push. Git does not enable hooks from a clone automatically, so turn
it on once per checkout:

```bash
git config core.hooksPath .githooks   # .githooks/pre-push: refuse a push CI would fail at gofmt
```

One optional step does use the network, and nothing above depends on it. The
ARIA facts every accessibility guard is held to live in one generated fixture,
`aria/verify/testdata/aria.json`, produced from the W3C specification's own
machine-readable role definitions:

```bash
sh aria/fetch.sh         # the published spec — 1.4MB, deliberately not committed
go run ./aria/gen        # -> aria/verify/testdata/aria.json
```

The fixture is committed, so `go test ./...` reads it and never fetches
anything; the test that holds it to the specification skips when no download
is present. Generating it the first time corrected four facts that had been
hand-transcribed and that no test could contradict — see `aria/verify/doc.go`.

The API reference is generated the same way, from the packages' own doc
comments, and needs neither the network nor anything but the toolchain:

```bash
go run ./internal/apidoc/gen   # -> docs/api/
```

It too is committed, and `go test ./...` fails when it has drifted from the
declarations it describes — so changing an exported signature and forgetting to
regenerate is a red build rather than a docs site that quietly lies.

---

## Upgrading

### Apps scaffolded with v0.3.0: two host-page rules

`grmob new` copies `wasm/index.html` into your app once, and later versions of
grmob do not touch it unless you ask. The page that shipped with v0.3.0 gives every `Scroll`
the fixed-height viewport rule `flex: 1 1 0; min-height: 0`. In a column that
is a zero-height basis, so a **horizontal** `Scroll` (a scrollable `ChipStrip`,
a `StepIndicator`) collapses to 0px tall and its content spills out of it.

If you have not edited the page, re-render it from the grmob in your `go.mod`
(this overwrites the file, so commit first):

```bash
go run github.com/rohanthewiz/grmob/cmd/grmob web -refresh
```

Otherwise, add these two rules after the existing `#app [data-node-type="Scroll"]` rule in
your app's `wasm/index.html`:

```css
#app [data-node-type="Scroll"][style*="flex-direction: row"] {
  flex: 0 0 auto;
}
#app [style*="flex-direction: row"] > [data-node-type="Scroll"][style*="flex-direction: row"] {
  flex: 1 1 0; min-width: 0;
}
```

The first keeps a sideways Scroll as tall as its content. The second lets one
inside a row take the row's width again. Both select on the inline
`flex-direction: row` the runtime writes; see
[the WASM host page](docs/platforms/wasm.md) for the full rule set.

### v0.2.x → v0.3.0: `components` is now `comps`

The widget library's package was renamed, and so was its import path. It is a
rename only: every type, field, function and constant is spelled exactly as
before, and nothing that crosses to a renderer changed — including
`RichToolLink`'s value, `"components:link"`, so a toolbar configuration you
stored keeps working.

| v0.2.x | v0.3.0 |
|---|---|
| `import "github.com/rohanthewiz/grmob/components"` | `import "github.com/rohanthewiz/grmob/comps"` |
| `components.Button{Label: "Add"}` | `comps.Button{Label: "Add"}` |

From your module's root:

```bash
go get github.com/rohanthewiz/grmob@v0.3.0
grep -rl --include='*.go' 'grmob/components' . | xargs perl -pi -e \
  's{grmob/components"}{grmob/comps"}; s{\bcomponents\.(?=[A-Z])}{comps.}g'
go build ./...
```

The second substitution rewrites `components.` only where a capitalised name
follows, which is how an exported symbol is spelled, and only in files that
import the package. If you imported it under an alias, just the path changes
and your alias keeps working. One thing to look over afterwards: a local
variable or field of your own named `components` that you call exported
methods on (`components.Len()`) will have been rewritten too, and the compiler
will say so.

---

## Next: the full tutorial

<p align="center">
  <img src="docs/images/tutorial-contents.png" alt="The tutorial's contents screen, showing 0 of 89 lessons opened and the Chapter 1 lesson list" width="360">
  &nbsp;&nbsp;
  <img src="docs/images/tutorial-lesson.png" alt="Tutorial lesson 1.1, with syntax-highlighted Go and a live TRY IT panel below it" width="360">
</p>

This README is the short version. The real introduction is the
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

After that, [Building a Todo App](docs/tutorial-todo.md) is the in-depth,
start-to-finish walkthrough: the rules of hooks, controlled inputs with
Enter-to-submit, the virtualized keyed `List`, theming pitfalls, accessibility,
testing at three levels, and shipping the same Go code to the iOS simulator and
the Android emulator.

The rest of the documentation lives in [`docs/`](docs), starting with
[Getting Started](docs/getting-started.md). For exact signatures there is the
[API Reference](docs/api/index.md) — one page per public package, generated
from the packages' own doc comments and committed, so it is readable here as
markdown and never out of step with the source.

To read it all as a site, with a sidebar, search-friendly URLs and rendered
mermaid diagrams:

```sh
./docs.sh            # http://localhost:8000/
```

That serves `mkdocs.yml` and `docs/` with [gkdocs](https://github.com/rohanthewiz/gkdocs).
The pages are ordinary mkdocs-compatible markdown, so mkdocs itself works just
as well.

---

## 📃 License

MIT License © 2026 Rohan Allison · © 2025 Ismael Matsinhe
