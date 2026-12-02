package reconcile

import (
	"encoding/json"
	"reflect"
	"strconv"

	"github.com/rohanthewiz/grmob/core"
)

// Patch represents a minimal change set between two Node trees.
//
// TargetID is a slash-delimited positional path from the root (e.g. "root/0/2").
// Because paths are positional rather than identity-based, patch order matters:
// renderers must apply patches in the exact order emitted. In particular,
// sibling removals are emitted highest-index-first so that applying one removal
// never shifts the index of a later removal target in the same batch, and a
// move-children patch comes before every patch addressed inside the children
// it rearranges, which are addressed by where they stand after it.
type Patch struct {
	Type     string // "add", "remove", "replace", "update-props", "update-style", "add-child", "remove-child", "move-children"
	TargetID string // positional node path, e.g. "root/1/0"
	Changes  any    // *core.Node for add/replace/add-child, Props map or *Style for updates, []Slot for move-children
}

// Slot is one entry of a move-children patch's Changes, which lists the
// target's new children in order.
//
// A slot either keeps a child the target already has, or builds a new one:
//
//	Node == nil   keep the child now at index From, with its native state
//	Node != nil   build Node here (From is -1 and means nothing)
//
// From counts the target's children as they stand when the patch applies,
// which is the old tree's list: the patch is emitted before anything inside
// those children. A child no slot names is removed. On the wire a slot is a
// bare number or a node object, so a patch reads
//
//	{"Type":"move-children","TargetID":"root/2","Changes":[1,{"Type":"Text",...},0]}
//
// and a host tells the two kinds apart by the JSON value's kind alone.
type Slot struct {
	From int
	Node *core.Node
}

// MarshalJSON writes a slot as its index, or as its node when it builds one.
//
// One array of mixed kinds rather than two parallel arrays (indices, nodes) so
// that a host reads one list front to back and every entry says what goes in
// that place: there is no second list to keep in step with the first.
func (s Slot) MarshalJSON() ([]byte, error) {
	if s.Node != nil {
		return json.Marshal(s.Node)
	}
	return strconv.AppendInt(nil, int64(s.From), 10), nil
}

// Diff compares two Node trees and returns the list of patches that transforms
// the old tree into the new one.
//
// The algorithm is a single top-down pass:
//
//	old == new == nil      -> nothing
//	one side nil           -> add / remove
//	type changed           -> replace whole subtree (cheaper and safer than
//	                          trying to morph one widget kind into another)
//	otherwise              -> shallow props/style updates, then recurse into
//	                          children pairwise by index
//
// Children are matched by index, unless a keyed child has changed index. Then
// the parent's children are matched by key instead and rearranged by one
// move-children patch (see arrangeByKey), so the moved child keeps its native
// node, and with it focus, scroll offset and anything else the host holds.
// When both children at an index carry keys, the keys differ and no key has
// moved (one item swapped for another), that slot is replaced: diffing across
// different keys would leak one item's state into another's.
func Diff(old, new *core.Node, path string) []Patch {
	d := differ{root: path}
	d.idx = d.idxBuf[:0]
	d.diff(old, new)
	return d.patches
}

// differ is one Diff call's walk: the patches so far, and where in the tree
// the walk is, kept as child indices from the root rather than as a string.
//
// # Why the path is not a string on the way down
//
// Every patch names its node by path ("root/12/0"), so the walk used to build
// each child's path string before recursing into it: a concatenation and an
// allocation per node, on every pass, for paths that almost always went
// unused, since most nodes produce no patch. At 1,001 nodes that was all 1,150
// of an unchanged diff's allocations (N-138, plan P2). Now the walk pushes an
// index on the way down and pops it on the way up, and a path is spelled only
// when a patch is emitted (path, childPath).
//
// idxBuf backs idx for trees up to 32 levels deep without an allocation; a
// deeper tree grows idx onto the heap, once per Diff.
type differ struct {
	root    string
	idx     []int
	idxBuf  [32]int
	patches []Patch
}

// path spells the current node's path, root first.
func (d *differ) path() string {
	if len(d.idx) == 0 {
		return d.root
	}
	b := make([]byte, 0, len(d.root)+4*len(d.idx))
	b = append(b, d.root...)
	for _, i := range d.idx {
		b = append(b, '/')
		b = strconv.AppendInt(b, int64(i), 10)
	}
	return string(b)
}

// childPath spells the path of the current node's child i.
func (d *differ) childPath(i int) string {
	return d.path() + "/" + strconv.Itoa(i)
}

func (d *differ) emit(typ string, target string, changes any) {
	d.patches = append(d.patches, Patch{Type: typ, TargetID: target, Changes: changes})
}

func (d *differ) diff(old, new *core.Node) {
	// Same pointer: the subtree is unchanged by definition, since nodes are
	// frozen after render (see core.Node's immutability contract). This is the
	// fast path core.Cached buys — a cached view returns the identical *Node
	// every pass, so its whole subtree costs one comparison here instead of a
	// deep props/style/children walk. Also covers old == new == nil.
	if old == new {
		return
	}
	// One side absent (both-absent was handled by the pointer guard above).
	// These nil checks also protect the recursive calls below from
	// dereferencing nil when a slot is empty on one side.
	if old == nil {
		d.emit("add", d.path(), new)
		return
	}
	if new == nil {
		d.emit("remove", d.path(), nil)
		return
	}
	// The keys differ: a logically different node now occupies this
	// position, so rebuild rather than diff. Diffing across different keys
	// would leak state between logically distinct items (the classic
	// un-keyed-list bug this guards against).
	//
	// "Differ" includes a key on one side only (N-173), which is React's
	// rule. No patch carries a key: update-props and update-style describe
	// Props and Style, and a key reaches a host only inside a whole node (add,
	// replace, add-child, move-children). So a node that gained or lost a key
	// in place, diffed as if nothing had changed, left the host holding the
	// key it had, or lacking the one it now has. Hosts read it as the child's
	// identity (SwiftUI's ForEach id, Compose's key(), the web's data-key), so
	// a later pass that added a sibling with the stale key could give a host
	// two children with one id. A replace carries the node with its new key.
	// The cost is a view that toggles core.Keyed on a node in place: its host
	// state (focus, scroll, a running transition) is rebuilt on that pass,
	// which is what a change of identity means anywhere else.
	//
	// The check lives here rather than only in the child loop below so that it
	// also covers the node Diff is first called with. core.Navigator keys each
	// route's root by its stack frame and is usually the whole tree, so its
	// root is exactly the node that must be replaced on navigation — see
	// core.withFrameKey.
	if old.Key != new.Key {
		d.emit("replace", d.path(), new)
		return
	}
	if old.Type != new.Type {
		d.emit("replace", d.path(), new)
		return
	}

	if propsChanged(old.Props, new.Props) {
		d.emit("update-props", d.path(), wireProps(new.Props))
	}
	if styleChanged(old.Style, new.Style) {
		d.emit("update-style", d.path(), wireStyle(new.Style))
	}

	// A keyed child that changed index: rearrange instead of the pairwise walk
	// below, which would replace every slot whose key changed.
	if d.arrangeByKey(old.Children, new.Children) {
		return
	}

	// Recurse into the children both trees have, pairwise by index.
	minLen := min(len(old.Children), len(new.Children))
	for i := range minLen {
		// A slot whose key changed (including gained or lost) becomes a
		// replace inside the recursive call (the key check at the top of diff).
		d.idx = append(d.idx, i)
		d.diff(old.Children[i], new.Children[i])
		d.idx = d.idx[:len(d.idx)-1]
	}

	// New tree has extra children: append them in order. add-child targets the
	// parent, so these are index-shift safe by construction.
	if len(new.Children) > minLen {
		at := d.path()
		for i := minLen; i < len(new.Children); i++ {
			d.emit("add-child", at, new.Children[i])
		}
	}

	// Old tree has extra children: remove them highest-index-first. A renderer
	// that resolves paths against its live tree would otherwise remove index N
	// and then find index N+1 pointing at the wrong (shifted) sibling.
	for i := len(old.Children) - 1; i >= minLen; i-- {
		d.emit("remove-child", d.childPath(i), nil)
	}
}

// arrangeByKey diffs a parent's children by key when a keyed child has
// changed index, and reports whether it did. When it reports false it has
// emitted nothing, and the caller walks the children pairwise by index.
//
// # Why one patch for the whole list
//
// A patch addresses its node by position, and a move changes positions. A
// "move child 3 to 1" patch would shift every sibling between 1 and 3, so each
// later patch would have to be addressed against a list the host is half way
// through rearranging, in an order the host must not get wrong. Instead the
// parent gets one move-children patch carrying its whole new child list, and
// the host rearranges in one step: before the patch the children are the old
// tree's, after it they are the new tree's, in the new tree's order. Every
// patch inside them comes after it and is addressed by the new index, the same
// way a patch inside an unmoved child is. Nothing about a path ever has to
// describe a list in between.
//
//	old  a  b  c  d          move-children root [1, 2, 3, 0]
//	new  b  c  d  a          then b, c, d and a diffed at root/0 … root/3
//
// # When it applies
//
// Only when a non-empty key that is in both lists sits at a different index in
// each. Otherwise the pairwise walk is already right, and every pass without a
// reorder produces exactly the patches it always did: a tail added or
// removed, an item swapped for a different one in its place, an unkeyed list.
// The test that decides it first looks for an index where the two keys differ
// at all, which costs one string compare per child and allocates nothing, so
// an unchanged pass pays nothing for this.
//
// It also declines, leaving the index walk, when the lists cannot be matched
// by key soundly:
//
//   - a key repeats among either side's children. core flags that in debug
//     mode (ConcernDuplicateKey); here the repeat could pair one item with
//     another's node.
//   - a child slot is nil. The index walk turns a nil slot into an add or a
//     remove; a rendered tree has none (core.renderAll drops them), so only a
//     hand-assembled one gets here.
//
// # How children are matched
//
//	keyed, key on both sides        the old child with that key
//	keyed, key only in new          built anew
//	unkeyed                         the next unkeyed old child, in order
//
// Unkeyed children pair off in order, the k-th unkeyed new child with the k-th
// unkeyed old one: a heading above a keyed list, or a footer below it, stays
// paired with itself while the list between them changes. A pair whose types
// differ is built anew, for the reason a type change is a replace anywhere
// else. An old child nothing pairs with is left out of the list, which removes
// it.
func (d *differ) arrangeByKey(old, new []*core.Node) bool {
	// The allocation-free test: an index where the keys differ. With none,
	// nothing keyed has moved (a key at the same index in both is not a move),
	// and the index walk is right.
	differs := false
	for i := range min(len(old), len(new)) {
		if old[i] != nil && new[i] != nil && old[i].Key != new[i].Key {
			differs = true
			break
		}
	}
	if !differs {
		return false
	}

	// The old side's keys, refusing a repeat or a nil slot.
	oldAt := make(map[string]int, len(old))
	for i, n := range old {
		if n == nil {
			return false
		}
		if n.Key == "" {
			continue
		}
		if _, dup := oldAt[n.Key]; dup {
			return false
		}
		oldAt[n.Key] = i
	}

	// from[j] is the old index the new child j keeps, or -1 to build it.
	from := make([]int, len(new))
	seen := make(map[string]struct{}, len(new))
	moved := false
	for j, n := range new {
		from[j] = -1
		if n == nil {
			return false
		}
		if n.Key == "" {
			continue
		}
		if _, dup := seen[n.Key]; dup {
			return false
		}
		seen[n.Key] = struct{}{}
		if i, ok := oldAt[n.Key]; ok {
			from[j] = i
			if i != j {
				moved = true
			}
		}
	}
	if !moved {
		return false
	}

	// Unkeyed children, paired in order. next walks the old list for the next
	// unkeyed child not yet taken.
	next := 0
	for j, n := range new {
		if n.Key != "" {
			continue
		}
		for next < len(old) && old[next].Key != "" {
			next++
		}
		if next == len(old) {
			break
		}
		from[j] = next
		next++
	}

	slots := make([]Slot, len(new))
	for j, i := range from {
		if i >= 0 && old[i].Type != new[j].Type {
			from[j], i = -1, -1
		}
		if i < 0 {
			slots[j] = Slot{From: -1, Node: new[j]}
		} else {
			slots[j] = Slot{From: i}
		}
	}
	d.emit("move-children", d.path(), slots)

	// Then each kept child against its old self, at its new index: after the
	// patch above, that is where the host has it. A built one needs nothing
	// more; it arrived whole.
	for j, i := range from {
		if i < 0 {
			continue
		}
		d.idx = append(d.idx, j)
		d.diff(old[i], new[j])
		d.idx = d.idx[:len(d.idx)-1]
	}
	return true
}

// propsChanged reports whether two prop maps differ.
//
// reflect.DeepEqual is used per value instead of `!=` for two reasons:
// props may hold uncomparable values (slices, maps, structs containing them),
// and comparing those with == panics at runtime; and DeepEqual gives correct
// content comparison for those same values. The explicit missing-key check
// distinguishes "key absent in b" from "key present with a nil/zero value",
// which the previous `b[k] != v` lookup conflated.
func propsChanged(a, b map[string]any) bool {
	if len(a) != len(b) {
		return true
	}
	for k, av := range a {
		bv, ok := b[k]
		if !ok {
			return true
		}
		if !sameProp(av, bv) {
			return true
		}
	}
	return false
}

// sameProp is reflect.DeepEqual with a fast path for the kinds nearly every
// prop holds: a callback ID or a text is a string, a flag a bool, a count an
// int, a figure a float64. A type switch answers those with one comparison
// where DeepEqual went through reflection (N-138, plan P2). Both sides must
// be the same type, as DeepEqual requires: an int 1 and an int64 1 differ.
// Anything else (a slice, a map, a struct, a func) goes to DeepEqual as
// before.
func sameProp(a, b any) bool {
	switch av := a.(type) {
	case string:
		bv, ok := b.(string)
		return ok && av == bv
	case bool:
		bv, ok := b.(bool)
		return ok && av == bv
	case int:
		bv, ok := b.(int)
		return ok && av == bv
	case float64:
		bv, ok := b.(float64)
		return ok && av == bv
	}
	return reflect.DeepEqual(a, b)
}

// wireProps is the Changes of an update-props patch: the node's whole new props
// map, and an empty map rather than nil when the node has none left.
//
// Both update patches carry the *whole* new value, so "no props" is a real
// value a host must apply (every prop removed), not an absence. A nil Go map
// marshals as JSON null, and null is the one spelling of that value a host has
// to special-case: the WASM runtime once threw on it mid-batch (a lesson root
// carrying only onBack, replaced by a contents root carrying nothing) and left
// the lesson on screen. Every host in this repository now guards against null,
// so this is for the host that has not been written yet. An empty object means
// the same thing and needs no guard. The node tree itself is left alone: the
// substitution happens only on the wire, so a renderer comparing nodes still
// sees the nil the view built.
func wireProps(p map[string]any) map[string]any {
	if p == nil {
		return map[string]any{}
	}
	return p
}

// wireStyle is wireProps for update-style: an empty Style rather than nil when
// the node has lost its Style. Nothing core builds is styleless, so only a
// hand-assembled tree gets here, but when one did the WASM runtime threw on the
// null exactly as it had for props (it now guards this case too; Compose and
// SwiftUI always read a missing object as the default Style). Every field of core.Style is omitzero (held by
// core's TestEveryWireFieldOmitsZero), so an empty Style marshals as {}, which
// every host reads as every style property unset. That is what the initial
// render does with a node that has no Style (the runtime's createElement
// applies `node.Style || {}`), so the patch leaves the element as a fresh
// render would.
func wireStyle(s *core.Style) *core.Style {
	if s == nil {
		return &core.Style{}
	}
	return s
}

// styleChanged reports whether two styles differ by value.
//
// By value, not by pointer, is load-bearing: every render rebuilds the tree
// and re-allocates every Style, so the old pointer comparison (`a != b`)
// flagged every styled node as changed on every render, turning the
// "minimal" diff into a near-full tree broadcast. The nested styles
// (HoverStyle, FocusStyle, PseudoStates) are compared by value too.
//
// It was reflect.DeepEqual, which was most of an unchanged diff's time.
// core.Style.Equal is generated from the struct (internal/styleeq) and
// agrees with DeepEqual on every style, which that package's test fuzzes;
// 975 µs to about a tenth of that at 1,001 nodes (N-138, plan P2).
func styleChanged(a, b *core.Style) bool {
	return !a.Equal(b)
}
