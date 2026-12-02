package reconcile

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"testing"

	"github.com/rohanthewiz/grmob/core"
)

// The move-children patch (N-129): a keyed child that changed index keeps its
// host node, and the parent's children are rearranged in one patch.
//
// The hand-written cases below pin the emitted patches exactly, because the
// order and the addressing are the contract every host applies. The
// randomised one at the end checks the property the hand-written ones cannot
// cover: that applying the patches the way a host does, to the old tree,
// gives the new one, and that every item present on both sides survived as the
// same node.

// requireSlots asserts a move-children patch's target and its slots: an int
// is a kept child's old index, a string the Type of a node built in place.
func requireSlots(t *testing.T, p Patch, target string, want ...any) {
	t.Helper()
	if p.Type != "move-children" || p.TargetID != target {
		t.Fatalf("patch = %s %s, want move-children %s", p.Type, p.TargetID, target)
	}
	slots, ok := p.Changes.([]Slot)
	if !ok {
		t.Fatalf("move-children Changes = %T, want []Slot", p.Changes)
	}
	if len(slots) != len(want) {
		t.Fatalf("got %d slots %+v, want %v", len(slots), slots, want)
	}
	for j, w := range want {
		s := slots[j]
		switch w := w.(type) {
		case int:
			if s.Node != nil || s.From != w {
				t.Errorf("slot %d = %+v, want the child now at %d", j, s, w)
			}
		case string:
			if s.Node == nil || s.Node.Type != w {
				t.Errorf("slot %d = %+v, want a new %s", j, s, w)
			}
		}
	}
}

func text(key, content string) *core.Node {
	return keyed(node("Text", map[string]any{"content": content}, nil), key)
}

// A change inside a moved child is addressed by the child's new index, and
// comes after the move: by then the host has the child there.
func TestMoveThenUpdateAddressesTheNewIndex(t *testing.T) {
	old := node("Column", nil, nil, text("a", "A"), text("b", "B"), text("c", "C"))
	new := node("Column", nil, nil, text("c", "C!"), text("a", "A"), text("b", "B"))
	patches := Diff(old, new, "root")
	requirePatchTypes(t, patches, "move-children", "update-props")
	requireSlots(t, patches[0], "root", 2, 0, 1)
	if patches[1].TargetID != "root/0" {
		t.Errorf("the moved child's update targets %q, want root/0 (where it now is)", patches[1].TargetID)
	}
}

// Removing a middle item moves every item after it down one: a move, so the
// survivors keep their nodes. It was a replace of each later slot plus a
// remove of the tail.
func TestRemovingAMiddleItemIsAMove(t *testing.T) {
	old := node("Column", nil, nil, text("a", "A"), text("b", "B"), text("c", "C"), text("d", "D"))
	new := node("Column", nil, nil, text("a", "A"), text("c", "C"), text("d", "D"))
	patches := Diff(old, new, "root")
	requirePatchTypes(t, patches, "move-children")
	requireSlots(t, patches[0], "root", 0, 2, 3)
}

// An item inserted at the front is built in its slot by the same patch.
func TestInsertingAtTheFrontBuildsInPlace(t *testing.T) {
	old := node("Column", nil, nil, text("a", "A"), text("b", "B"))
	new := node("Column", nil, nil, text("x", "X"), text("a", "A"), text("b", "B"))
	patches := Diff(old, new, "root")
	requirePatchTypes(t, patches, "move-children")
	requireSlots(t, patches[0], "root", "Text", 0, 1)
	if got := patches[0].Changes.([]Slot)[0].Node; got != new.Children[0] {
		t.Errorf("the built slot carries %+v, want the new tree's own node", got)
	}
}

// Unkeyed children pair off in order, so a heading and a footer around a
// reordered keyed list are kept and diffed against themselves.
func TestUnkeyedChildrenAroundAMoveStayPaired(t *testing.T) {
	old := node("Column", nil, nil,
		text("", "Heading"), text("a", "A"), text("b", "B"), node("Button", nil, nil))
	new := node("Column", nil, nil,
		text("", "Heading!"), text("b", "B"), text("a", "A"), node("Button", nil, nil))
	patches := Diff(old, new, "root")
	requirePatchTypes(t, patches, "move-children", "update-props")
	requireSlots(t, patches[0], "root", 0, 2, 1, 3)
	if patches[1].TargetID != "root/0" {
		t.Errorf("the heading's update targets %q, want root/0", patches[1].TargetID)
	}
}

// A key that moved and changed type is built anew, as a type change is
// anywhere else; the old node is left out of the list, which removes it.
func TestAMovedKeyWhoseTypeChangedIsBuilt(t *testing.T) {
	old := node("Column", nil, nil, text("a", "A"), text("b", "B"))
	new := node("Column", nil, nil, text("b", "B"), keyed(node("Button", nil, nil), "a"))
	patches := Diff(old, new, "root")
	requirePatchTypes(t, patches, "move-children")
	requireSlots(t, patches[0], "root", 1, "Button")
}

// A repeated key cannot be matched soundly, so the parent falls back to the
// index walk; what it emits is what it always emitted.
func TestARepeatedKeyFallsBackToTheIndexWalk(t *testing.T) {
	old := node("Column", nil, nil, text("a", "A"), text("b", "B"), text("b", "B2"))
	new := node("Column", nil, nil, text("b", "B"), text("a", "A"), text("b", "B2"))
	patches := Diff(old, new, "root")
	requirePatchTypes(t, patches, "replace", "replace")
}

// A nil child slot (only a hand-assembled tree has one) falls back too: the
// index walk turns it into an add or a remove, which a move has no slot for.
func TestANilSlotFallsBackToTheIndexWalk(t *testing.T) {
	old := node("Column", nil, nil, text("a", "A"), nil, text("b", "B"))
	new := node("Column", nil, nil, text("b", "B"), text("a", "A"))
	for _, p := range Diff(old, new, "root") {
		if p.Type == "move-children" {
			t.Fatalf("a list with a nil slot was rearranged: %+v", p)
		}
	}
}

// The patch addresses a nested parent by its own path, and patches inside
// its children by their new index under it.
func TestANestedMoveUsesTheParentsPath(t *testing.T) {
	old := node("Column", nil, nil,
		text("", "Title"),
		node("Row", nil, nil, text("a", "A"), keyed(node("Column", nil, nil, text("", "x")), "b")),
	)
	new := node("Column", nil, nil,
		text("", "Title"),
		node("Row", nil, nil, keyed(node("Column", nil, nil, text("", "y")), "b"), text("a", "A")),
	)
	patches := Diff(old, new, "root")
	requirePatchTypes(t, patches, "move-children", "update-props")
	requireSlots(t, patches[0], "root/1", 1, 0)
	if patches[1].TargetID != "root/1/0/0" {
		t.Errorf("the grandchild's update targets %q, want root/1/0/0", patches[1].TargetID)
	}
}

// The wire form every host decodes: a bare number keeps a child, an object
// builds one.
func TestSlotsEncodeAsNumbersAndNodes(t *testing.T) {
	old := node("Column", nil, nil, text("a", "A"), text("b", "B"))
	new := node("Column", nil, nil, text("b", "B"), text("x", "X"), text("a", "A"))
	out, err := json.Marshal(Diff(old, new, "root"))
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"Type":"move-children","TargetID":"root","Changes":[1,{"Type":"Text","Key":"x","Props":{"content":"X"}},0]}]`
	if string(out) != want {
		t.Errorf("encoded\n got %s\nwant %s", out, want)
	}
}

// The property: whatever a pass does to a list (reorder, insert, remove,
// change items, mix keyed and unkeyed children), applying its patches the
// way a host does turns the old tree into the new one, and every keyed item
// on both sides, with its type unchanged, is still the node the host had.
//
// Repeated keys are generated now and then too: those parents take the index
// walk, and still have to arrive at the new tree.
func TestApplyingTheDiffGivesTheNewTree(t *testing.T) {
	r := rand.New(rand.NewPCG(129, 2026))
	moves := 0
	for round := range 4000 {
		old := randomList(r, 0, nil)
		new := randomList(r, 0, old)
		patches := Diff(old, new, "root")

		host, origin := hostCopy(old)
		got, err := applyAsHost(host, patches)
		if err != nil {
			t.Fatalf("round %d: %v\nold %s\nnew %s\npatches %s", round, err, js(old), js(new), js(patches))
		}
		if js(canon(got)) != js(canon(new)) {
			t.Fatalf("round %d: applying the diff gave\n%s\nwant\n%s\npatches %s", round, js(got), js(new), js(patches))
		}
		for _, p := range patches {
			if p.Type == "move-children" {
				moves++
			}
		}
		requireKeyedItemsKept(t, round, old, new, got, origin)
	}
	// The property is only worth stating if the generator reaches the case.
	if moves < 500 {
		t.Errorf("only %d of the rounds moved anything; the generator has drifted", moves)
	}
}

// randomList builds a Column of up to eight children, some keyed and some
// not, each a Text or a Row holding a short list of its own. With prev it
// derives the next pass from it instead: items reordered, dropped, added,
// changed, or turned into another type.
func randomList(r *rand.Rand, depth int, prev *core.Node) *core.Node {
	leaf := func(key string) *core.Node {
		if depth < 1 && r.IntN(4) == 0 {
			return keyed(randomList(r, depth+1, nil), key)
		}
		return text(key, strconv.Itoa(r.IntN(3)))
	}
	if prev == nil {
		n := r.IntN(8)
		kids := make([]*core.Node, n)
		for i := range kids {
			key := ""
			if r.IntN(3) > 0 {
				key = "k" + strconv.Itoa(r.IntN(10))
			}
			kids[i] = leaf(key)
		}
		if r.IntN(10) > 0 {
			kids = dedupeKeys(kids)
		}
		return node("Column", nil, nil, kids...)
	}
	var kids []*core.Node
	for _, c := range prev.Children {
		switch r.IntN(6) {
		case 0: // dropped
			continue
		case 1: // changed
			if c.Type == "Text" {
				c = text(c.Key, c.Props["content"].(string)+"!")
			} else {
				c = keyed(randomList(r, depth+1, c), c.Key)
			}
		case 2: // another type under the same key
			c = keyed(node("Button", map[string]any{"label": "b"}, nil), c.Key)
		}
		kids = append(kids, c)
	}
	for range r.IntN(3) {
		key := ""
		if r.IntN(3) > 0 {
			key = "k" + strconv.Itoa(10+r.IntN(10))
		}
		kids = append(kids, leaf(key))
	}
	r.Shuffle(len(kids), func(i, j int) { kids[i], kids[j] = kids[j], kids[i] })
	if r.IntN(10) > 0 {
		kids = dedupeKeys(kids)
	}
	return node("Column", nil, nil, kids...)
}

// dedupeKeys clears every repeat of a key after its first, so most generated
// lists are well formed.
func dedupeKeys(kids []*core.Node) []*core.Node {
	seen := map[string]bool{}
	for i, k := range kids {
		if k.Key == "" {
			continue
		}
		if seen[k.Key] {
			c := *k
			c.Key = ""
			kids[i] = &c
		}
		seen[k.Key] = true
	}
	return kids
}

// hostCopy is the tree as a host holds it: a separate copy, mutated by
// patches. origin maps each copy back to the old node it was made from, which
// is how requireKeyedItemsKept tells a kept node from a rebuilt one.
func hostCopy(n *core.Node) (*core.Node, map[*core.Node]*core.Node) {
	origin := map[*core.Node]*core.Node{}
	var cp func(*core.Node) *core.Node
	cp = func(n *core.Node) *core.Node {
		if n == nil {
			return nil
		}
		c := &core.Node{Type: n.Type, Key: n.Key, Props: n.Props, Style: n.Style}
		for _, k := range n.Children {
			c.Children = append(c.Children, cp(k))
		}
		origin[c] = n
		return c
	}
	return cp(n), origin
}

// applyAsHost applies patches the way the native stores do (GrMobPatches.kt,
// TreeStore.swift): resolve each path against the tree as it stands, in the
// order emitted. A node a patch carries is copied in, so the host's tree
// never shares a node with Go's.
func applyAsHost(root *core.Node, patches []Patch) (*core.Node, error) {
	resolve := func(path string) *core.Node {
		n := root
		if path == "root" {
			return n
		}
		for _, seg := range strings.Split(strings.TrimPrefix(path, "root/"), "/") {
			i, err := strconv.Atoi(seg)
			if err != nil || n == nil || i < 0 || i >= len(n.Children) {
				return nil
			}
			n = n.Children[i]
		}
		return n
	}
	parentOf := func(path string) (*core.Node, int) {
		cut := strings.LastIndex(path, "/")
		if cut < 0 {
			return nil, -1
		}
		i, _ := strconv.Atoi(path[cut+1:])
		return resolve(path[:cut]), i
	}
	fresh := func(n *core.Node) *core.Node { c, _ := hostCopy(n); return c }
	for _, p := range patches {
		switch p.Type {
		case "update-props":
			n := resolve(p.TargetID)
			if n == nil {
				return nil, fmt.Errorf("%s %s resolves to nothing", p.Type, p.TargetID)
			}
			n.Props = p.Changes.(map[string]any)
			if len(n.Props) == 0 {
				n.Props = nil
			}
		case "update-style":
			n := resolve(p.TargetID)
			if n == nil {
				return nil, fmt.Errorf("%s %s resolves to nothing", p.Type, p.TargetID)
			}
			n.Style = p.Changes.(*core.Style)
		case "replace":
			if p.TargetID == "root" {
				root = fresh(p.Changes.(*core.Node))
				continue
			}
			parent, i := parentOf(p.TargetID)
			if parent == nil || i >= len(parent.Children) {
				return nil, fmt.Errorf("%s %s resolves to nothing", p.Type, p.TargetID)
			}
			parent.Children[i] = fresh(p.Changes.(*core.Node))
		case "add-child":
			n := resolve(p.TargetID)
			if n == nil {
				return nil, fmt.Errorf("%s %s resolves to nothing", p.Type, p.TargetID)
			}
			n.Children = append(n.Children, fresh(p.Changes.(*core.Node)))
		case "remove-child":
			parent, i := parentOf(p.TargetID)
			if parent == nil || i >= len(parent.Children) {
				return nil, fmt.Errorf("%s %s resolves to nothing", p.Type, p.TargetID)
			}
			parent.Children = append(parent.Children[:i], parent.Children[i+1:]...)
		case "move-children":
			n := resolve(p.TargetID)
			if n == nil {
				return nil, fmt.Errorf("%s %s resolves to nothing", p.Type, p.TargetID)
			}
			// The same checks a host makes before it touches anything: every
			// kept index in range, and none kept twice.
			used := map[int]bool{}
			var next []*core.Node
			for _, s := range p.Changes.([]Slot) {
				if s.Node != nil {
					next = append(next, fresh(s.Node))
					continue
				}
				if s.From < 0 || s.From >= len(n.Children) || used[s.From] {
					return nil, fmt.Errorf("%s %s keeps %d of %d children (or twice)", p.Type, p.TargetID, s.From, len(n.Children))
				}
				used[s.From] = true
				next = append(next, n.Children[s.From])
			}
			n.Children = next
		default:
			return nil, fmt.Errorf("a %s patch, which no rendered tree produces", p.Type)
		}
	}
	return root, nil
}

// requireKeyedItemsKept holds the point of the patch: in a root list with no
// repeated key, a keyed child that is in both trees with the same type is
// still the node the host had for it.
func requireKeyedItemsKept(t *testing.T, round int, old, new, got *core.Node, origin map[*core.Node]*core.Node) {
	t.Helper()
	count := func(n *core.Node) map[string]int {
		c := map[string]int{}
		for _, k := range n.Children {
			if k.Key != "" {
				c[k.Key]++
			}
		}
		return c
	}
	oc, nc := count(old), count(new)
	if len(got.Children) != len(new.Children) {
		return // reported by the tree comparison already
	}
	// A list with a repeated key takes the index walk on purpose (see
	// arrangeByKey), and keeps nothing by key.
	for _, c := range []map[string]int{oc, nc} {
		for _, n := range c {
			if n > 1 {
				return
			}
		}
	}
	for j, want := range new.Children {
		if want.Key == "" || oc[want.Key] != 1 || nc[want.Key] != 1 {
			continue
		}
		var was *core.Node
		for _, o := range old.Children {
			if o.Key == want.Key {
				was = o
			}
		}
		if was.Type != want.Type {
			continue
		}
		if origin[got.Children[j]] != was {
			t.Fatalf("round %d: item %q was rebuilt rather than kept\nold %s\nnew %s", round, want.Key, js(old), js(new))
		}
	}
}

// canon is a tree with every empty child list spelled nil, and no keys.
//
// nil and [] are alike to the diff (both are no children), and their
// encodings differ. Keys are left out because no patch carries a key change
// on its own: a slot whose node gains or loses a key under the same type, on
// the index walk, is diffed in place and the host keeps the key it had (N-173).
// That predates the move patch and is not what this test is about; that a
// keyed item is kept as itself is requireKeyedItemsKept's question.
func canon(n *core.Node) *core.Node {
	if n == nil {
		return nil
	}
	c := *n
	c.Key = ""
	c.Children = nil
	for _, k := range n.Children {
		c.Children = append(c.Children, canon(k))
	}
	return &c
}

func js(v any) string {
	out, err := json.Marshal(v)
	if err != nil {
		return err.Error()
	}
	return string(out)
}
