package transcriptfixture

import (
	"encoding/json"
	"fmt"

	"github.com/rohanthewiz/grmob/core"
	"github.com/rohanthewiz/grmob/reconcile"
)

// Structural is a transcript of the patches that change a tree's shape.
//
// # Why Record is not enough
//
// The demo app composes every tab up front and switches between them by
// props, so Record's nine events produce update-props and update-style and
// nothing else. A host replaying it proves its updates, and says nothing about
// add-child, remove-child, replace or move-children, which are the patches
// that move sibling indices and so the ones a positional applier gets wrong. (Both natives had
// replayed only Record; a mutation that inserted every added node one slot
// late passed android/verify's replay until this existed.)
//
// # Where the patches come from
//
// A sequence of hand-assembled trees, each diffed against the one before by
// reconcile.Diff and encoded with encoding/json, which is exactly what
// render.Manager does to a pass (manager.go's Diff call and encodePass). Only
// the trees are hand-written; every patch is the reconciler's. The trees have
// no nil children, as rendered trees have none (core.renderAll drops them,
// plan R9c), so "add" and "remove" do not appear: the diff emits those only
// for a nil slot.
//
// Each step below says which patches it is there for; TestStructuralCoversEveryShapeChange
// holds the sequence to producing all of them.
//
// # Who replays it
//
//	android/verify  Replay.kt's checkReplay, through GrMobPatches.kt
//	ios/verify      main.swift's checkStructural, through TreeStore.swift
//
// Both compare against After at every step, not only against Final: the
// sequence replaces the root near its end, which would hide an earlier
// step's mistake from a final-only comparison (on iOS a remove-child one slot
// early did exactly that).
func Structural() (Transcript, error) {
	steps := []*core.Node{
		// The starting tree: a keyed list, and a nested Row two levels down.
		col("", nil,
			text("a", "A"), text("b", "B"), text("c", "C"),
			row("r", nil, text("r1", "1"), text("r2", "2")),
		),
		// add-child, at the root and inside the Row, with an update-props on
		// a sibling in the same pass. Props carry every JSON kind.
		col("", nil,
			withProps(text("a", "A!"), map[string]any{"n": 1, "x": 2.5, "on": true, "tags": []any{"p", 3}, "m": map[string]any{"k": "v"}}),
			text("b", "B"), text("c", "C"),
			row("r", &core.Style{Gap: 4}, text("r1", "1"), text("r2", "2"), text("r3", "3")),
			text("d", "D"), text("e", "E"),
		),
		// Keyed items moving (N-129): one move-children on the root, whose
		// slots build a new item at the front ({x}), keep a, c, r and d, and
		// leave out b and e, which removes them. Then, addressed by where
		// they now stand, a's props shrink (update-props root/1) and the Row
		// rearranges its own children (move-children root/3, r3 before r1),
		// inside which r1 changes (update-props root/3/1).
		col("", nil,
			text("x", "X"), text("a", "A!"), text("c", "C"),
			row("r", &core.Style{Gap: 4}, text("r3", "3"), text("r1", "1*")),
			text("d", "D"),
		),
		// A type change under the same key (replace), a style removed
		// (update-style carrying {}, which wireStyle sends for "none"), and a
		// keyed tail removed inside the Row (remove-child root/3/1). No key
		// changes index, so this is the index walk.
		col("", nil,
			text("x", "X"), text("a", "A!"),
			col("c", nil, text("", "c1"), text("", "c2"), text("", "c3")),
			row("r", nil, text("r3", "3")),
			text("d", "D"),
		),
		// Deeper edits in one pass: a grandchild's props, two unkeyed
		// siblings removed highest index first (remove-child root/2/2, then
		// root/2/1), and an add-child two levels down.
		col("", nil,
			text("x", "X"), text("a", "A!"),
			col("c", nil, text("", "c1*")),
			row("r", nil, text("r3", "3"), col("", nil, text("", "deep"))),
			text("d", "D"),
		),
		// The root itself changes type: one replace of "root", the patch a
		// resync's answer is too.
		&core.Node{Type: "Stack", Children: []*core.Node{text("z", "Z")}},
		// And edits against the new root, which every path now resolves from.
		&core.Node{Type: "Stack", Children: []*core.Node{text("z", "Z2"), text("y", "Y")}},
	}

	initial, err := json.Marshal(steps[0])
	if err != nil {
		return Transcript{}, err
	}
	tr := Transcript{Initial: string(initial)}
	for i := 1; i < len(steps); i++ {
		patches := reconcile.Diff(steps[i-1], steps[i], "root")
		if len(patches) == 0 {
			return Transcript{}, fmt.Errorf("structural step %d changes nothing", i)
		}
		out, err := json.Marshal(patches)
		if err != nil {
			return Transcript{}, err
		}
		tr.Steps = append(tr.Steps, string(out))
		after, err := json.Marshal(steps[i])
		if err != nil {
			return Transcript{}, err
		}
		tr.After = append(tr.After, string(after))
	}
	final, err := json.Marshal(steps[len(steps)-1])
	if err != nil {
		return Transcript{}, err
	}
	tr.Final = string(final)
	return tr, nil
}

func text(key, s string) *core.Node {
	return &core.Node{Type: "Text", Key: key, Props: map[string]any{"text": s}}
}

func withProps(n *core.Node, extra map[string]any) *core.Node {
	for k, v := range extra {
		n.Props[k] = v
	}
	return n
}

func col(key string, style *core.Style, children ...*core.Node) *core.Node {
	return &core.Node{Type: "Column", Key: key, Style: style, Children: children}
}

func row(key string, style *core.Style, children ...*core.Node) *core.Node {
	return &core.Node{Type: "Row", Key: key, Style: style, Children: children}
}
