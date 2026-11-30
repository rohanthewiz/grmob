# Getting Started

## Install

GrMob is a Go module; requires Go 1.26+.

```bash
go get github.com/rohanthewiz/grmob
```

## Start your own app

`cmd/grmob` scaffolds an app in its own module. It targets the browser from
the first command — no SDKs — and the natives once their SDKs are installed:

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

An app whose `go.mod` has no `tool github.com/rohanthewiz/grmob/cmd/grmob` line
(one made by an older `grmob new`) adds it once with
`go get -tool github.com/rohanthewiz/grmob/cmd/grmob`; `go run
github.com/rohanthewiz/grmob/cmd/grmob <command>` also works in any app.

The rule the scaffold keeps is that anything grmob owns comes from the grmob
version in the app's `go.mod`, at build time: the browser host is the
`webhost` package, `build.sh` copies `grmob-runtime.js` from the module on
every build, and the dev server is `go run` of grmob's own. So a runtime can
never be older than the Go side it renders, and upgrading grmob upgrades all
of it. The native shells and the host page are the exceptions — they are
copied into the app once, because an app edits them. Even so, a shell's
renderer sources are synced from go.mod's grmob on every native build; for
the rest of the shell, a build notes what grmob has changed and
`go tool grmob upgrade` brings it in without overwriting your edits (`-diff`
shows it first). `grmob web` warns when `wasm/index.html` differs from the page
that version scaffolds, and `-refresh` re-renders it (overwriting edits).
`app/` holds a counter like the one below.

## A first app

A GrMob app is a package with a root view function and an `init` that
registers it with the mobile bridge. This one is in the repository —
`examples/counter` — and the fence below is its source:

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

Three things to notice:

1. **`App` runs on every render pass.** It reads state, builds a view tree,
   and returns. It must not block or spawn work directly — that is what
   [hooks](concepts/state-and-hooks.md) are for.
2. **`NewState` is a positional hook.** Call it unconditionally, in the same
   order, every pass. The [rules of hooks](concepts/state-and-hooks.md#the-rules-of-hooks)
   explain why, and [debug mode](concepts/debug-mode.md) catches violations.
3. **`count.Set` is all the plumbing there is.** Setting state marks the tree
   dirty and requests a render; the diff reaches the screen through whichever
   renderer is attached.

## Run it — fastest feedback first

### 1. Drive it from a test (no simulator, no browser)

`grmobtest` drives `render.Manager`, the same engine the native shells use,
from a plain Go test:

```go
func TestCounter(t *testing.T) {
    app := grmobtest.New(t, counter.App)

    app.Tap("+") // find the "+" Button in the tree, dispatch its click
    if !app.HasText("Count: 1") {
        t.Fatal("one tap did not reach 1")
    }
}
```

Every read renders the tree a host would receive and every tap dispatches the
callback ID found in it, so the test takes the path a finger does. For the
raw wire, `app.Manager()` is the `render.Manager`: `RenderInitial` returns
the whole tree as JSON and `DispatchCallback` the patches a tap produced.

`examples/counter/app_test.go` is that test written out, against the package
above. `examples/todoapp/app_test.go` shows the same pattern at three levels of
depth, including asserting on exported HTML via
[`htmlout`](platforms/exporters.md).

### 2. Preview in the browser

The WASM runtime mounts any registered app in a page. See
[WebAssembly](platforms/wasm.md) for the build and host-page contract:

```bash
GOOS=js GOARCH=wasm go build -o main.wasm ./wasm
```

### 3. Ship it to a phone

Both native shells bind the `mobile` bridge package plus your app package with
gomobile — the build scripts take the app package as an argument:

```bash
android/build.sh ./counter   # produces android/app/libs/grmob.aar
ios/build.sh ./counter       # produces the xcframework for the Xcode project
```

Details, prerequisites, and the bridge contract are in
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

Every arrow in that diagram has a dedicated page:
[Architecture](concepts/architecture.md) for the whole pipeline,
[Events & Callbacks](concepts/events.md) for the dispatch path,
[Reconciliation](concepts/reconciliation.md) for the diff.

## Next steps

- Work through the [Todo App tutorial](tutorial-todo.md) — it covers
  controlled inputs, keyed lists, theming, accessibility, persistence with
  bytdb, and testing.
- Browse the [widget library](components.md) before hand-rolling a card,
  chip, or form field.
- Turn on [debug mode](concepts/debug-mode.md) in development builds.
