# Architecture

GrMob is a **build-then-diff** system: every render pass builds a fresh tree
of `Node` values, the reconciler diffs it against the previous tree, and only
the differences travel to the renderer. This page walks the pipeline from a
view function to pixels.

## The pieces

```mermaid
flowchart TB
    subgraph app["App package (yours)"]
        V["Root view function<br/>func(ctx) core.View"]
    end
    subgraph core["core"]
        CTX["Context<br/>state slots · theme · callback registry"]
        NODE["Node tree<br/>Type · Key · Props · Style · Children"]
    end
    subgraph engine["render + reconcile"]
        MGR["render.Manager<br/>serializes passes, owns currentTree"]
        DIFF["reconcile.Diff<br/>old vs new → patches"]
    end
    subgraph hosts["Hosts"]
        AND["Android shell<br/>(Kotlin, via gomobile)"]
        IOS["iOS shell<br/>(Swift, via gomobile)"]
        WASM["WASM runtime<br/>(browser JS)"]
        EXP["htmlout / jsonout<br/>(exporters)"]
    end
    V -- "Render(ctx)" --> NODE
    CTX --- V
    MGR --> V
    NODE --> DIFF
    MGR --> DIFF
    DIFF -- "patch JSON" --> AND & IOS & WASM
    NODE --> EXP
```

| Package | Role |
|---|---|
| `core` | The vocabulary: `View`, `Node`, `Context`, state, styles, themes, widgets, events, navigation |
| `reconcile` | `Diff(old, new, path)` — computes the patch set between two trees |
| `render` | `Manager` — drives render passes, serializes them, pushes async diffs |
| `hooks` | `UseEffect`, `UseInterval`, `UseTimeout`, `UseMemo`, `UseReducer` — side effects and derived state bound to hook slots |
| `comps` | Struct-configured widget library built on the public core API |
| `mobile` | The gomobile-bindable bridge surface for the native shells |
| `wasm` | The browser runtime entry point |
| `htmlout`, `jsonout` | Tree exporters for previews, tests, and tooling |

## Hosts and the bridges to them

The engine above is the same Go code in every build. What differs per target
is the adapter that carries trees and events across to the platform, and the
thin runtime on the far side that applies patches to the platform's own UI
framework. Here ↑ is a call into Go and ↓ is what Go sends back:

```mermaid
%%{init: {"flowchart": {"nodeSpacing": 28, "rankSpacing": 42}}}%%
flowchart TB
    %% The same diagram is in README.md; change both.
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

- **Android and iOS** link the engine into the app's own process. gomobile
  binds the `mobile` package and the app into `grmob.aar`, called over JNI,
  and `GrMob.xcframework`, called over cgo. The shell calls `RenderInitial`,
  the `Trigger*` family and `ReportHostEvent`; Go answers through
  `PatchListener.ApplyPatches` and `SystemEventListener.OnSystemEvent`.
  Everything crosses as strings and JSON, because gomobile cannot bind maps,
  funcs or generics. Each runtime holds the tree as observable nodes and
  patches them in place, so Compose and SwiftUI redraw only the views a patch
  touched. The full contract is in
  [Native Android & iOS](../platforms/native.md).
- **The browser** runs the same engine as `main.wasm`. `webhost` installs the
  `GrMobWASM` bindings through `syscall/js`, and `grmob-runtime.js` applies
  patches to the DOM. See [WebAssembly](../platforms/wasm.md).
- **HTML export** needs no runtime: `htmlout` turns one tree into one
  document, for previews and snapshot tests. See
  [Exporters](../platforms/exporters.md).

## A render pass

`render.Manager` owns the pass. Every pass has the same boundary sequence,
whichever host triggered it:

1. **`BeginRenderPass`** — callback ID counters restart at zero, so an
   unchanged UI re-registers identical IDs (see
   [Events & Callbacks](events.md)).
2. **`Reset`** — every context's hook cursor returns to zero, so `NewState`
   calls re-bind to their slots (see [State & Hooks](state-and-hooks.md)).
3. **Render** — the root view function runs and returns a fresh `*Node` tree.
4. **`EndRenderPass`** — in [debug mode](debug-mode.md), hook usage is audited.
5. **`Diff`** — the new tree is compared with `currentTree`; patches out.
6. **`PurgeUnusedCallbacks`** — handlers for nodes that left the tree are dropped.

Step 3 runs under a panic guard. A panic no
[`ErrorBoundary`](error-boundaries.md) caught aborts the pass after step 3:
steps 4–6 are skipped (purging on a partial pass would delete the handlers of
the tree still on screen), `currentTree` is kept, and the pass emits `[]` — the
last complete tree stays mounted instead of the process dying.

The `Node` is deliberately small:

```go
type Node struct {
    Type     string         // "Text", "Button", "Column", ...
    Key      string         // optional identity for keyed reconciliation
    Props    map[string]any // content, callback IDs, widget config
    Style    *Style
    Children []*Node
}
```

**Nodes are frozen once their render pass returns them.** Builders may
assemble a node freely while constructing it, but afterwards nothing may
write to it — the reconciler and the renderers only read. This immutability
contract is what makes [caching](caching.md) sound: `core.Cached` returns the
same pointer every pass, and `Diff` treats pointer equality as proof the
subtree is unchanged.

## Two paths to the screen

Patches reach a renderer on exactly one of two paths per pass:

```mermaid
sequenceDiagram
    participant N as Native shell
    participant M as render.Manager
    participant G as Goroutine / timer

    rect rgba(100,150,240,0.12)
    note over N,M: Event path (synchronous)
    N->>M: DispatchCallback(id)
    M->>M: handler → render → diff (one mutex hold)
    M-->>N: patches (return value)
    end

    rect rgba(120,200,140,0.12)
    note over G,M: Push path (asynchronous)
    G->>M: State.Set → RequestRender (nudge)
    M->>M: pump: render → diff
    M-->>N: listener.ApplyPatches(patches)
    end
```

- **Event path** — the shell calls a `Dispatch*` method; the handler and its
  follow-up render run under the manager's mutex, and the diff comes back as
  the return value. An event can never interleave with another pass.
- **Push path** — any goroutine calling `State.Set` (a timer tick, a network
  response) nudges the manager's pump through a buffered channel of size 1.
  Bursts coalesce: N rapid writes produce one render of the settled state.
  The diff is pushed to the registered `PatchListener`; native
  implementations hop to their UI thread before touching views.

A no-change render serializes as `[]`, and empty patch sets are never pushed.

## Positional identity

Patch targets are slash-delimited positional paths (`"root/0/2"`), and
callback IDs are per-pass sequence numbers (`"cb_3"`). Both share the same
stability granularity: an unchanged UI produces identical paths and IDs each
pass, while a structural change shifts later siblings — and the same nodes
get patches the positional differ would emit anyway. A keyed child that moves
is rearranged by one `move-children` patch on its parent, after which every
path is the new list's; see [Reconciliation](reconciliation.md) for the
keyed semantics.

## Lifecycle and cleanup

`render.Manager.Close()` is the one shutdown entry point: it stops the push
pump and closes the app's context tree, which runs every `ctx.OnClose`
cleanup — interval tickers, pending timeouts. Hosts that replace an app
(`mobile.Register` called again, the WASM runtime re-mounting) close the old
manager first, so background work can never keep rendering into a dead tree.
