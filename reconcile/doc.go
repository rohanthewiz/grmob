// Package reconcile is the diff: it compares two [core.Node] trees and returns
// the [Patch] list that turns the old one into the new one.
//
// It is the whole of grmob's cross-platform contract. Every host — the Compose
// renderer, the SwiftUI renderer, the JavaScript runtime, the two web exporters
// — implements the same handful of patch types against its own widget library,
// and nothing else about a host is grmob's concern.
//
// # Patches are positional, so order is load-bearing
//
// A patch addresses its target by position ("root/1/0"), not by identity. That
// makes a patch list an ordered program rather than a set: applying one patch
// can change the path of a later one. [Diff] emits in an order that is safe to
// apply front to back — sibling removals highest index first, so that removing
// one never shifts the index of a removal still to come — and a renderer that
// reorders or parallelises the list will corrupt the tree.
//
// # Keyed children move
//
// When a keyed child changes index, the parent gets one "move-children" patch
// carrying its whole new child list as [Slot]s: each keeps a child the parent
// has now, by index, or builds a new one. The host rearranges in one step, so
// the moved child keeps its native node and with it focus, scroll offset and
// anything else the host holds on it, and every later patch inside the
// children is addressed by the new list. "Move child 3 to 1" patches would
// each shift the siblings between, leaving every later path to be read against
// a list half rearranged; one patch for the whole list leaves no such moment,
// which is why positional paths were enough and node IDs were not needed
// (N-129). It applies only when a key in both lists changed index; how the
// children pair is in docs/concepts/reconciliation.md and on arrangeByKey in
// patch.go.
package reconcile
