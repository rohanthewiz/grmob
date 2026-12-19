# Getting Started

## Install

GrMob is a Go module and needs **Go 1.26 or newer**. To add it to a module you
already have:

```bash
go get github.com/rohanthewiz/grmob
```

## Create a new app

The `grmob` command sets up a new app in its own module. You can run it in the
browser right away — no mobile SDKs required — and build it for Android and iOS
whenever you've installed their SDKs:

```bash
go run github.com/rohanthewiz/grmob/cmd/grmob@latest new myapp
cd myapp
./dev.sh     # http://localhost:8080 — rebuilds and hot-swaps on every save

go tool grmob doctor    # which targets this machine can build
go tool grmob android   # APK: Android SDK + NDK, JDK 17+
go tool grmob ios       # simulator build: Xcode + xcodegen
go tool grmob web       # browser build, checking wasm/index.html first
go tool grmob dev       # what ./dev.sh runs, from anywhere in the app
```

If `go tool grmob` says it doesn't know the tool, your app was probably created
by an older `grmob new` and its `go.mod` is missing the
`tool github.com/rohanthewiz/grmob/cmd/grmob` line. Add it once with
`go get -tool github.com/rohanthewiz/grmob/cmd/grmob`. Alternatively,
`go run github.com/rohanthewiz/grmob/cmd/grmob <command>` works in any app.

Your new app's `app/` folder starts out with a counter like the one in
[A first app](#a-first-app) below.

### Staying up to date

Everything GrMob provides comes from the GrMob version in your app's `go.mod`,
at build time:

- the browser host is the `webhost` package,
- `build.sh` copies `grmob-runtime.js` from the module on every build, and
- the dev server is GrMob's own, run with `go run`.

That means the runtime can never be older than the Go code it renders, and
upgrading GrMob upgrades all of it.

The exceptions are the native shells and the browser host page. They're copied
into your app once, because they're yours to customize. Even so:

- A shell's renderer sources are synced from your `go.mod`'s GrMob on every
  native build. For the rest of the shell, the build lets you know what GrMob
  has changed, and `go tool grmob upgrade` merges those changes in without
  overwriting your edits (`-diff` shows them first).
- `grmob web` warns you when `wasm/index.html` differs from the page your GrMob
  version would create, and `-refresh` regenerates it (overwriting your
  edits).

## A first app

A GrMob app is a Go package with two parts: a root view function, which
returns what should appear on screen, and an `init` function that registers it
with GrMob. Here's a complete example. It's a real package in this repository,
[`examples/counter`](../examples/counter),
and the code below is its actual source:

```go
// examples/counter/app.go
package counter

import (
    "fmt"

    "github.com/rohanthewiz/grmob/core"
    "github.com/rohanthewiz/grmob/mobile"
)

func init() {
    mobile.Register(core.NewContext(), App)
}

// AppName gives gomobile a bindable symbol so the package (and its init)
// links into the native library. Function-typed App is not bindable itself.
func AppName() string { return "Counter" }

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

Three things are worth noticing:

1. **`App` is called again whenever the screen needs updating.** Each time, it
   reads the current state, builds a fresh view tree and returns it. It
   shouldn't block or start background work directly — for timers, side
   effects and background work, use [hooks](concepts/state-and-hooks.md).
2. **`NewState` is a hook, and hooks are tracked by position.** Always call it,
   never inside an `if` or a loop, and in the same order every time. The
   [rules of hooks](concepts/state-and-hooks.md#the-rules-of-hooks) explain
   why, and [debug mode](concepts/debug-mode.md) catches mistakes.
3. **Calling `count.Set` is all it takes to update the screen.** Setting state
   tells GrMob that something changed. GrMob then calls `App` again, works out
   what's different, and sends just those changes to the renderer — Android,
   iOS or the browser.

## Run it — fastest feedback first

There are three ways to run your app. They're listed from quickest to most
involved.

### 1. Drive it from a test (no simulator, no browser)

You can test your app with a plain Go test. `grmobtest` drives
`render.Manager`, the same engine the native shells use:

```go
func TestCounter(t *testing.T) {
    app := grmobtest.New(t, counter.App)

    app.Tap("+") // find the "+" Button in the tree, dispatch its click
    if !app.HasText("Count: 1") {
        t.Fatal("one tap did not reach 1")
    }
}
```

Every check renders the same tree a real host would receive, and every tap
triggers the callback found in that tree, so your test follows the same path a
finger does. If you want to see the raw data, `app.Manager()` gives you the
`render.Manager`: `RenderInitial` returns the whole tree as JSON, and
`DispatchCallback` returns the patches (changes) a tap produced.

You'll find this test written out in `examples/counter/app_test.go`.
`examples/todoapp/app_test.go` shows the same approach at three levels of
depth, including checking exported HTML with
[`htmlout`](platforms/exporters.md).

### 2. Preview in the browser

The WebAssembly runtime can show any registered app in a web page. Build it
with the command below; [WebAssembly](platforms/wasm.md) covers the details and
what the host page needs:

```bash
GOOS=js GOARCH=wasm go build -o main.wasm ./wasm
```

### 3. Ship it to a phone

Inside this repository, the Android and iOS build scripts use gomobile to
package GrMob's `mobile` bridge together with your app. Just pass your app
package as an argument (an app made with `grmob new` uses
`go tool grmob android` and `go tool grmob ios` instead, as shown
[above](#create-a-new-app)):

```bash
android/build.sh ./counter   # produces android/app/libs/grmob.aar
ios/build.sh ./counter       # produces the xcframework for the Xcode project
```

Details, prerequisites and the bridge contract are in
[Native Android & iOS](platforms/native.md).

## The render loop at a glance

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

Here's what happens between a tap (or a timer firing) and the screen
updating. Each step is explained in more detail on its own page:
[Architecture](concepts/architecture.md) for the whole pipeline,
[Events & Callbacks](concepts/events.md) for the dispatch path,
[Reconciliation](concepts/reconciliation.md) for the diff.

## Next steps

- Work through the [Todo App tutorial](tutorial-todo.md) — it covers
  controlled inputs, keyed lists, theming, accessibility, persistence with
  bytdb, and testing.
- Browse the [widget library](components.md) before building your own card,
  chip or form field — it may already be there.
- Turn on [debug mode](concepts/debug-mode.md) in development builds to catch
  mistakes early.
