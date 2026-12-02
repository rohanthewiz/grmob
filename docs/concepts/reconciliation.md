# Reconciliation

The reconciler is the bridge between "render everything from scratch" (how
your code thinks) and "change almost nothing" (how the screen updates).
`reconcile.Diff(old, new, path)` compares two `Node` trees in a single
top-down pass and returns the patch list that transforms one into the other.

## Patches

```go
type Patch struct {
    Type     string // "add", "remove", "replace", "update-props",
                    // "update-style", "add-child", "remove-child",
                    // "move-children"
    TargetID string // positional path, e.g. "root/1/0"
    Changes  any    // *Node for add/replace, props map or *Style for updates,
                    // []Slot for move-children
}
```

`TargetID` is a slash-delimited positional path from the root. Because paths
are positional rather than identity-based, **patch order matters**: renderers
must apply patches in the exact order emitted. Sibling removals in
particular are emitted highest-index-first, so applying one removal never
shifts the index of a later removal target in the same batch, and a
`move-children` comes before every patch inside the children it rearranges.

## The algorithm

```mermaid
flowchart TD
    S["Diff(old, new, path)"] --> P{"old == new<br/>(same pointer)?"}
    P -- yes --> Z["∅ — subtree unchanged<br/>(the Cached fast path)"]
    P -- no --> N1{"old nil?"}
    N1 -- yes --> ADD["add"]
    N1 -- no --> N2{"new nil?"}
    N2 -- yes --> REM["remove"]
    N2 -- no --> T{"Type changed?"}
    T -- yes --> REP["replace whole subtree"]
    T -- no --> U["compare Props & Style<br/>→ update-props / update-style"]
    U --> M{"a keyed child<br/>changed index?"}
    M -- yes --> MOVE["move-children on the parent<br/>(the whole new child list)"]
    MOVE --> MREC["recurse into each kept child<br/>at its new index"]
    M -- no --> K{"per child index:<br/>both keyed &<br/>keys differ?"}
    K -- yes --> KREP["replace that slot"]
    K -- no --> REC["recurse: Diff(child, child, path/i)"]
    REC --> EXTRA["extra new children → add-child (in order)<br/>extra old children → remove-child (highest index first)"]
```

Design choices worth knowing:

- **Pointer equality short-circuits.** Nodes are frozen after render (the
  immutability contract on `core.Node`), so the same pointer *is* proof of an
  unchanged subtree. This is the fast path [`core.Cached`](caching.md) buys:
  a cached view returns the identical `*Node` every pass, and its whole
  subtree costs one comparison instead of a deep walk.
- **A type change replaces the subtree.** Morphing one widget kind into
  another is neither cheaper nor safer than rebuilding it.
- **Props compare by content** (`reflect.DeepEqual` per value — props can
  hold slices and maps, which `==` would panic on). **Styles compare by
  value**, not pointer: every render re-allocates every `Style`, so pointer
  comparison would flag every styled node as changed on every render and turn
  the "minimal" diff into a full-tree broadcast.
- **Children match by index**, with a keyed guard: when both occupants of an
  index carry keys and the keys differ, the slot is replaced rather than
  diffed. Diffing across different keys would leak state between logically
  distinct items — the classic un-keyed-list bug this guards against.
- **Unless a keyed child moved.** Then the parent's children match by key, and
  one `move-children` patch rearranges them (below).

## What keys do

`Keyed(id, child)` gives a node identity. That identity powers the keyed-slot
guard above, the native lazy containers' row-state tracking (`List` rows keep
native state attached to the same data across reorders), and moves.

When a key that is in both the old and the new children sits at a different
index in each, the parent gets one `move-children` patch carrying its whole
new child list. Each entry is a `reconcile.Slot`, written on the wire as a
bare number or a node object:

```
{"Type":"move-children","TargetID":"root/2","Changes":[1,{"Type":"Text",...},0]}
       1      keep the child now at index 1
       {…}    build this new node here
       0      keep the child now at index 0
              (a child no entry names is removed)
```

The host rearranges in one step, so the moved child keeps its native node
(its DOM element, its Compose state, its SwiftUI identity) and with it focus,
scroll offset and anything else held on it. Every later patch inside those
children is addressed by the new list, so nothing ever has to name a list
half rearranged, which is why positional paths are enough for moves.

Children pair like this, while the parent is matched by key:

| Child | Pairs with |
|---|---|
| keyed, key on both sides | the old child with that key |
| keyed, key only in the new list | nothing: built anew |
| unkeyed | the next unkeyed old child, in order |

So a heading above a keyed list and a footer below it stay paired with
themselves while the list between them moves. A pair whose types differ is
built anew. The index walk is kept when the lists cannot be matched soundly
(a key repeated among siblings, or a nil child slot) and whenever no key
moved, so a pass without a reorder emits exactly what it always did.

On the web a moved element is placed with `Node.moveBefore` where the browser
has it, which keeps focus and running animations, and only the elements
outside the longest run already in order are moved: a ticker's step moves
one. Where `moveBefore` is missing, focus inside a moved element is put back
after the move.

## Cost model — what a render pass really costs

| Situation | Cost |
|---|---|
| Nothing changed | One tree build + one full-tree compare, `[]` out (never pushed) |
| One text changed | Same walk, one `update-props` patch |
| A style changed | One `update-style` patch (value-compared, so only real changes) |
| A `Cached` subtree | Zero build, zero compare — one pointer check |
| Type changed / keyed slot changed | One `replace` carrying the new subtree |
| A keyed child moved | One `move-children` on the parent: an index per kept child, a node per new one |

The build-then-diff design deliberately trades a per-pass tree allocation for
diffable retained structure. When a static region shows up in a profile,
[`core.Cached`](caching.md) removes it from both the build and the compare.
