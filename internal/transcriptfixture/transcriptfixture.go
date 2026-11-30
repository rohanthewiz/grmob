// Package transcriptfixture records the bridge transcript that both native
// harnesses replay through their patch appliers.
//
// It replays the exact call sequence a native shell makes (RenderInitial,
// SetListener, then one Trigger* per event) against the demo app
// (examples/mobileapp), recording every patch batch in arrival order:
// synchronous trigger returns and asynchronous listener pushes land in one
// list, exactly as they reach a shell's single main-thread funnel. It then
// snapshots the final full tree. A harness mounts Initial, applies Steps in
// order, and must arrive at Final.
//
//	ios/verify      replays it through TreeStore.swift (main.swift)
//	android/verify  replays it through GrMobPatches.kt (Replay.kt)
//
// It started inside ios/verify/gen.go. When android/verify needed the same
// replay (plan R9m), the second copy would have been the failure this
// repository's fixtures exist to avoid: a sequence written out twice proves
// only that one person made the same choice twice, and two hosts replaying
// two different transcripts would not be held to the same claim.
//
// It lives under internal/ because it is fixture data for this repository's
// own harnesses, not framework API.
package transcriptfixture

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/rohanthewiz/grmob/mobile"

	// Imported for its init: registers the demo app with the bridge, the same
	// wiring the bound framework gets.
	_ "github.com/rohanthewiz/grmob/examples/mobileapp"
)

// Transcript is one recorded session: the tree a shell mounts, the patch
// batches it then receives in order, and the tree Go holds at the end.
type Transcript struct {
	Initial string
	Steps   []string
	Final   string

	// After holds the tree Go holds after each step, one per step, when that
	// is known; Structural knows it, Record does not (its steps arrive from
	// pushes as well as returns, so there is no clean point between events to
	// snapshot). A replay compares at every step when it has these. Comparing
	// only at the end would let a later replace of a whole subtree, or of the
	// root, wipe out an earlier step's mistake before anything looked.
	After []string
}

// recorder collects patch batches in arrival order. Sync trigger returns are
// appended by the driver and async pushes by Go goroutines; one mutex makes
// the interleaving an explicit, recorded order, mirroring the shell's single
// main-thread funnel.
type recorder struct {
	mu    sync.Mutex
	steps []string
}

// ApplyPatches makes recorder a mobile.PatchListener: pushes, and since N-132
// every Trigger* call's own patches, arrive here.
func (r *recorder) ApplyPatches(patches string) { r.append(patches) }

// append records one payload. "" and "[]" apply as nothing on every host, so
// they are not steps: a harness replaying them would prove nothing.
func (r *recorder) append(patches string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if patches != "" && patches != "[]" {
		r.steps = append(r.steps, patches)
	}
}

// node mirrors just enough of core.Node's JSON to hunt down callback IDs.
type node struct {
	Type     string
	Props    map[string]any
	Children []*node
}

func findProp(n *node, nodeType, prop string) (string, bool) {
	if n == nil {
		return "", false
	}
	if n.Type == nodeType {
		if v, ok := n.Props[prop].(string); ok {
			return v, true
		}
	}
	for _, c := range n.Children {
		if v, ok := findProp(c, nodeType, prop); ok {
			return v, true
		}
	}
	return "", false
}

// find returns the first nodeType in tree (depth-first, tree order) carrying a
// string prop, which is where the demo app's callback IDs live.
func find(tree, nodeType, prop string) (string, error) {
	var n node
	if err := json.Unmarshal([]byte(tree), &n); err != nil {
		return "", fmt.Errorf("tree is not valid JSON: %v\n%s", err, tree)
	}
	v, ok := findProp(&n, nodeType, prop)
	if !ok {
		return "", fmt.Errorf("no %s with %s in tree:\n%s", nodeType, prop, tree)
	}
	return v, nil
}

// Record drives the demo app through the bridge and returns what a shell
// would have received.
//
// Call it at most once per process: the bridge is a process-wide singleton,
// so a second call would start from where the first left off, with the
// listener already attached. Each harness generator is its own process.
func Record() (Transcript, error) {
	rec := &recorder{}

	// The shell's startup order: mount first, then attach the listener.
	initial := mobile.RenderInitial()
	mobile.SetListener(rec)

	// Callback IDs shift across renders, so each dispatch reads the current
	// tree first, as a shell only ever fires IDs from its live tree.
	// (RenderInitial re-renders the full current tree and emits no patches, so
	// the recorded step list is unaffected.)
	var err error
	fire := func(nodeType, prop string, call func(id string) string) {
		if err != nil {
			return
		}
		var id string
		if id, err = find(mobile.RenderInitial(), nodeType, prop); err != nil {
			return
		}
		rec.append(call(id))
	}

	// Void event: tap Increment.
	fire("Button", "onClick", mobile.TriggerCallback)

	// Int event: switch to the Form tab.
	fire("TabView", "onTabChange", func(id string) string { return mobile.TriggerIntCallback(id, 1) })

	// Text events: type a name, then revise it.
	fire("Input", "onChange", func(id string) string { return mobile.TriggerTextCallback(id, "Ada") })
	fire("Input", "onChange", func(id string) string { return mobile.TriggerTextCallback(id, "Grace") })

	// Bool event: toggle the subscription checkbox.
	fire("Checkbox", "onToggle", func(id string) string { return mobile.TriggerBoolCallback(id, true) })

	// Gap-5 surface: over to the Feed tab (index 2), then drive the List rows
	// through their container behavior props — a tap (onClick) selects a row,
	// a long-press (onLongPress) stars one. The first Row carrying each prop
	// is article 1's row; both events restyle rows and rewrite the status
	// line, exercising keyed-children diffs inside a List node.
	fire("TabView", "onTabChange", func(id string) string { return mobile.TriggerIntCallback(id, 2) })
	fire("Row", "onClick", mobile.TriggerCallback)
	fire("Row", "onLongPress", mobile.TriggerCallback)

	// Int event again: back to the Counter tab, which replaces the subtree.
	fire("TabView", "onTabChange", func(id string) string { return mobile.TriggerIntCallback(id, 0) })

	if err != nil {
		return Transcript{}, err
	}

	// Snapshot the end state the replayed tree must equal. The interval hook's
	// first tick is a full second after registration and this whole replay
	// runs in milliseconds, so the snapshot races nothing (any tick that did
	// sneak in was recorded as a step and is part of the final tree anyway).
	final := mobile.RenderInitial()

	rec.mu.Lock()
	defer rec.mu.Unlock()
	return Transcript{Initial: initial, Steps: rec.steps, Final: final}, nil
}
