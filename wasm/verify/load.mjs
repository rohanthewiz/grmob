// Loads the real wasm/grmob-runtime.js into a controlled context.
//
// The runtime is a classic browser script, not a module: it declares
// `const GrMob = (() => {...})()` at the top level and, at the bottom, assigns
// window.GrMobSystemEvent and calls waitForWasm(). So it cannot be imported —
// it has to be *evaluated* with the globals a page would have already
// provided, which is exactly what node:vm is for.
//
// Nothing here modifies the file under test. The one addition is a single
// appended statement that publishes GrMob onto the context, because a
// top-level `const` in a vm script stays in that script's lexical scope and
// would otherwise be unreachable. (In a browser it is reachable: a classic
// script's top-level const is a global lexical binding, which is how
// index.html's inline script calls GrMob.mount.)

import { readFileSync } from "node:fs";
import vm from "node:vm";
import { newDOM } from "./dom.mjs";

const RUNTIME = new URL("../grmob-runtime.js", import.meta.url);

// run.sh generates gen.go's output and points here. The fallback is the same
// path run.sh writes to, so `node --test wasm/verify` works on its own once
// the suite has been run at least once — without ever writing into the repo.
const TRANSCRIPT =
    process.env.GRMOB_TRANSCRIPT ||
    `${process.env.TMPDIR || "/tmp"}/grmob-wasm-verify/transcript.json`.replace("//", "/");

/**
 * loadTranscript reads gen.go's output.
 *
 * It holds two unrelated things — the replay scenarios and the picker-menu
 * case table — because run.sh generates one file. Two suites read it, so the
 * path resolution lives here rather than being spelled out in each.
 *
 * @returns {{scenarios: Array<object>, menuCases: Array<object>}}
 */
export function loadTranscript() {
    return JSON.parse(readFileSync(TRANSCRIPT, "utf8"));
}

// The statement appended to the source. Named so a stack trace or a diff
// makes it obvious this line is the harness's and not the runtime's.
const EXPORT_SHIM = "\n;globalThis.__grmobExport = GrMob;\n";

/**
 * loadRuntime evaluates grmob-runtime.js against a fresh DOM and returns
 * everything a test needs to drive it.
 *
 * @returns {{GrMob: {mount: Function, patch: Function},
 *            document: object, window: object,
 *            mountPoint: object,
 *            drainFrames: () => number, pendingFrames: () => number,
 *            dispatched: Array<{id: string, payload: any}>,
 *            resizeObservers: Array<object>}}
 *
 * resizeObserver: true gives the sandbox a recording ResizeObserver, which
 * the runtime only reads at load (canvasTextObserver) or by typeof, so it has
 * to be decided before the runtime is evaluated. Off by default because its
 * presence changes code paths (windowMetrics watches the window element with
 * one) that the other tests were written without.
 *
 * navigator is the page's, empty unless given. Most tests add to
 * rt.sandbox.navigator afterwards; one whose API the runtime listens on from
 * load (navigator.serviceWorker) has to pass it here.
 */
export function loadRuntime({ mountId = "app", resizeObserver = false, navigator = {} } = {}) {
    const dom = newDOM();

    // The mount point the page would have in its markup (index.html's
    // <div id="app">). Registered by hand because this DOM has no parser.
    const mountPoint = dom.document.createElement("div");
    mountPoint.setAttribute("id", mountId);
    dom.document.body.appendChild(mountPoint);
    dom.document.byId.set(mountId, mountPoint);

    // Every dispatch the runtime makes toward "Go", in order. Tests assert on
    // this instead of stubbing per case, so an unexpected extra dispatch —
    // the failure mode a keydown listener is most likely to have — shows up
    // as a length mismatch rather than passing unnoticed.
    const dispatched = [];
    dom.window.GoInvokeCallback = (id, payload) => {
        // The payload is round-tripped through JSON, which is what
        // index.html's real GoInvokeCallback does before handing it to Go
        // (ReceiveEvent takes a string). Doing the same here is the faithful
        // model *and* it settles a vm detail: an object built inside the
        // context has that context's Object.prototype, so a strict deep-equal
        // against a host-realm literal fails on prototype identity alone.
        // Serializing at the boundary — as the bridge does — keeps realm
        // bookkeeping out of every assertion.
        dispatched.push({ id, payload: JSON.parse(JSON.stringify(payload)) });
    };

    // Pending timers, keyed by the id setTimeout handed out, in insertion
    // order — which is the order drainTimers runs them in.
    const timers = new Map();
    let timerID = 0;

    // Every IntersectionObserver the runtime has constructed, in order. It
    // makes at most one per list, and never releases it while the list lives,
    // so a test drives the whole feature through this array.
    const observers = [];

    const sandbox = {
        document: dom.document,
        window: dom.window,
        requestAnimationFrame: dom.requestAnimationFrame,
        // A queue, not a timer, for the same reason requestAnimationFrame is
        // one (see dom.mjs): a test has to be able to say "now the delay
        // elapsed" and observe the difference, and a real timer would make
        // that a race. It also keeps waitForWasm()'s 100ms poll from spinning
        // the process forever — nothing fires unless a test drains.
        //
        // Long press is what needs this: the runtime synthesizes the gesture
        // from a pointerdown plus a 500ms setTimeout, and both the firing and
        // the cancelling are behavior worth pinning.
        setTimeout: (fn, delay = 0) => {
            const id = ++timerID;
            timers.set(id, { fn, delay });
            return id;
        },
        clearTimeout: (id) => timers.delete(id),
        console,
        performance,
        // A controllable IntersectionObserver, for the same reason
        // setTimeout and requestAnimationFrame are queues: the runtime uses
        // one to report core.OnEndReached, and a test has to be able to say
        // "the last row came into view" and observe the dispatch. There is no
        // layout here to intersect with, so "visible" is something a test
        // declares rather than something the shim could compute.
        //
        // The observer models the two behaviours the runtime depends on:
        // observe() records a target, and disconnect() forgets every target
        // — which is how syncEndReached re-points the observation when a page
        // appends rows.
        IntersectionObserver: class {
            constructor(callback, options) {
                this.callback = callback;
                this.options = options;
                this.targets = new Set();
                observers.push(this);
            }
            observe(target) { this.targets.add(target); }
            unobserve(target) { this.targets.delete(target); }
            disconnect() { this.targets.clear(); }
        },
    };
    // The opt-in ResizeObserver: what it is observing, and nothing else,
    // since there is no layout here to resize.
    const resizeObservers = [];
    if (resizeObserver) {
        sandbox.ResizeObserver = class {
            constructor(callback) {
                this.callback = callback;
                this.targets = new Set();
                resizeObservers.push(this);
            }
            observe(target) { this.targets.add(target); }
            unobserve(target) { this.targets.delete(target); }
            disconnect() { this.targets.clear(); }
        };
    }
    // The page's own `window.window === window` identity, which the runtime
    // does not rely on but any future code reading window.document would.
    sandbox.globalThis = sandbox;

    // The browser's `navigator`, empty by default.
    //
    // Empty is a real browser rather than a stub of one: it models a page
    // where none of the permission-adjacent APIs exist, which is what the
    // permission host's guards are written for and which no other test in
    // this directory needed. A test that wants a browser with a Permissions
    // API, a camera or a geolocation provider installs those onto
    // `rt.sandbox.navigator` itself, the same way heading_test.mjs installs a
    // requestPermission to model iOS Safari.
    //
    // It must exist as a binding either way: the runtime reads
    // `navigator.permissions` directly, and a missing global is a
    // ReferenceError rather than the falsy value the guard expects.
    sandbox.navigator = navigator;

    // The browser's orientation-sensor constructor. Present as a bare
    // function by default — which is a phone that needs no permission prompt,
    // i.e. Android Chrome. A test models iOS by assigning a
    // `requestPermission` onto it, and a desktop that lacks the API entirely
    // by deleting it from the sandbox.
    sandbox.DeviceOrientationEvent = function DeviceOrientationEvent() {};

    const context = vm.createContext(sandbox);
    const source = readFileSync(RUNTIME, "utf8") + EXPORT_SHIM;
    vm.runInContext(source, context, { filename: RUNTIME.pathname });

    const GrMob = sandbox.__grmobExport;
    if (!GrMob || typeof GrMob.mount !== "function" || typeof GrMob.patch !== "function") {
        throw new Error("grmob-runtime.js did not expose mount/patch");
    }

    return {
        GrMob,
        // The vm global. Tests reach through it to model a browser the
        // default sandbox is not — deleting DeviceOrientationEvent for a
        // desktop, or giving it a requestPermission for iOS Safari.
        sandbox,
        document: dom.document,
        window: dom.window,
        fireWindowEvent: dom.fireWindowEvent,
        windowListenerCount: dom.windowListenerCount,
        mountPoint,
        drainFrames: dom.drainFrames,
        pendingFrames: dom.pendingFrames,
        dispatched,
        observers,
        resizeObservers,

        // drainTimers fires every timer queued *at the moment it is called*
        // whose delay is at least minDelay, oldest first, and returns how
        // many ran. The filter exists so a test can fire the long-press timer
        // (500ms) without also firing waitForWasm's 100ms poll, which would
        // just re-queue itself; timers a callback queues while draining are
        // left for the next call rather than run in this one.
        drainTimers(minDelay = 0) {
            const batch = [...timers.entries()].filter(([, t]) => t.delay >= minDelay);
            let ran = 0;
            for (const [id, t] of batch) {
                timers.delete(id);
                t.fn();
                ran++;
            }
            return ran;
        },
        pendingTimers: () => timers.size,

        // observedBy returns the elements el's observer is currently watching
        // — the runtime's own bookkeeping, read back. An element with no
        // observer returns an empty array rather than throwing, so a test can
        // assert that a list which lost its prop was torn down.
        observedBy(el) {
            const found = observers.filter((o) => o.targets.size);
            for (const o of found) {
                if (o === el.__grmobEndObserver) return [...o.targets];
            }
            return [];
        },

        // intersect declares that el has come into view and runs whatever
        // observer is watching it, with the entry shape the runtime reads.
        // Returns whether any observer was actually watching, so a test that
        // aims at the wrong element fails on the aim rather than on a silent
        // absence of dispatches.
        intersect(el) {
            let fired = false;
            for (const o of observers) {
                if (!o.targets.has(el)) continue;
                fired = true;
                o.callback([{ target: el, isIntersecting: true }], o);
            }
            return fired;
        },
    };
}

/**
 * asRead returns an inline style value the way a browser reads it: the
 * declaration, or "" when there is none.
 *
 * dom.mjs's style answers `undefined` for a property nothing ever wrote, on
 * purpose (cssstyle.mjs, "Deliberate differences"), where a browser answers
 * "". Since applyStyle's create path skips a style's empty values (N-139,
 * plan P6a), a freshly built node's unset properties are exactly that: never
 * written, rather than written as "". An assertion that a new node has no
 * declaration reads through this, so it holds whether the runtime cleared the
 * property or never touched it, as it does in a browser.
 *
 * @param {string|undefined} value
 * @returns {string}
 */
export function asRead(value) {
    return value ?? "";
}

/**
 * nodeAt returns the element the runtime gave a given node path, which is the
 * same lookup its own patch handler does.
 */
export function nodeAt(document, path) {
    return document.querySelector(`[data-node-path="${path}"]`);
}
