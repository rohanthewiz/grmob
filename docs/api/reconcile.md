# Package reconcile

```go
import "github.com/rohanthewiz/grmob/reconcile"
```

Package reconcile is the diff: it compares two [core.Node](core-views.md#type-node) trees and returns the [Patch](#type-patch) list that turns the old one into the new one.

It is the whole of grmob's cross-platform contract. Every host — the Compose renderer, the SwiftUI renderer, the JavaScript runtime, the two web exporters — implements the same handful of patch types against its own widget library, and nothing else about a host is grmob's concern.

## Patches are positional, so order is load-bearing

A patch addresses its target by position ("root/1/0"), not by identity. That makes a patch list an ordered program rather than a set: applying one patch can change the path of a later one. [Diff](#func-diff) emits in an order that is safe to apply front to back — sibling removals highest index first, so that removing one never shifts the index of a removal still to come — and a renderer that reorders or parallelises the list will corrupt the tree.

## Keyed children move

When a keyed child changes index, the parent gets one "move-children" patch carrying its whole new child list as \[Slot]s: each keeps a child the parent has now, by index, or builds a new one. The host rearranges in one step, so the moved child keeps its native node and with it focus, scroll offset and anything else the host holds on it, and every later patch inside the children is addressed by the new list. "Move child 3 to 1" patches would each shift the siblings between, leaving every later path to be read against a list half rearranged; one patch for the whole list leaves no such moment, which is why positional paths were enough and node IDs were not needed (N-129). It applies only when a key in both lists changed index; how the children pair is in docs/concepts/reconciliation.md and on arrangeByKey in patch.go.

## Index

- [`type Patch`](#type-patch)
    - [`func Diff`](#func-diff)
- [`type Slot`](#type-slot)
    - [`func (Slot) MarshalJSON`](#func-slot-marshaljson)

## Types

### type Patch

```go
type Patch struct {
	Type     string // "add", "remove", "replace", "update-props", "update-style", "add-child", "remove-child", "move-children"
	TargetID string // positional node path, e.g. "root/1/0"
	Changes  any    // *core.Node for add/replace/add-child, Props map or *Style for updates, []Slot for move-children
}
```

Patch represents a minimal change set between two Node trees.

TargetID is a slash-delimited positional path from the root (e.g. "root/0/2"). Because paths are positional rather than identity-based, patch order matters: renderers must apply patches in the exact order emitted. In particular, sibling removals are emitted highest-index-first so that applying one removal never shifts the index of a later removal target in the same batch, and a move-children patch comes before every patch addressed inside the children it rearranges, which are addressed by where they stand after it.

<small>[reconcile/patch.go:20](https://github.com/rohanthewiz/grmob/blob/master/reconcile/patch.go#L20)</small>

#### func Diff

```go
func Diff(old, new *core.Node, path string) []Patch
```

Diff compares two Node trees and returns the list of patches that transforms the old tree into the new one.

The algorithm is a single top-down pass:

	old == new == nil      -> nothing
	one side nil           -> add / remove
	type changed           -> replace whole subtree (cheaper and safer than
	                          trying to morph one widget kind into another)
	otherwise              -> shallow props/style updates, then recurse into
	                          children pairwise by index

Children are matched by index, unless a keyed child has changed index. Then the parent's children are matched by key instead and rearranged by one move-children patch (see arrangeByKey), so the moved child keeps its native node, and with it focus, scroll offset and anything else the host holds. When both children at an index carry keys, the keys differ and no key has moved (one item swapped for another), that slot is replaced: diffing across different keys would leak one item's state into another's.

<small>[reconcile/patch.go:78](https://github.com/rohanthewiz/grmob/blob/master/reconcile/patch.go#L78)</small>

### type Slot

```go
type Slot struct {
	From int
	Node *core.Node
}
```

Slot is one entry of a move-children patch's Changes, which lists the target's new children in order.

A slot either keeps a child the target already has, or builds a new one:

	Node == nil   keep the child now at index From, with its native state
	Node != nil   build Node here (From is -1 and means nothing)

From counts the target's children as they stand when the patch applies, which is the old tree's list: the patch is emitted before anything inside those children. A child no slot names is removed. On the wire a slot is a bare number or a node object, so a patch reads

	{"Type":"move-children","TargetID":"root/2","Changes":[1,{"Type":"Text",...},0]}

and a host tells the two kinds apart by the JSON value's kind alone.

<small>[reconcile/patch.go:42](https://github.com/rohanthewiz/grmob/blob/master/reconcile/patch.go#L42)</small>

#### func (Slot) MarshalJSON

```go
func (s Slot) MarshalJSON() ([]byte, error)
```

MarshalJSON writes a slot as its index, or as its node when it builds one.

One array of mixed kinds rather than two parallel arrays (indices, nodes) so that a host reads one list front to back and every entry says what goes in that place: there is no second list to keep in step with the first.

<small>[reconcile/patch.go:52](https://github.com/rohanthewiz/grmob/blob/master/reconcile/patch.go#L52)</small>

