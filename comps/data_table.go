package comps

import (
	"cmp"
	"container/list"
	"fmt"
	"reflect"
	"slices"
	"sync"

	"github.com/rohanthewiz/grmob/core"
)

// Column describes one column of a DataTable: its header, how a row's value
// is drawn, how much of the row's width it takes, and whether it sorts.
type Column[T any] struct {
	Title string

	// Text is the simple path: the cell shows this string in body type.
	// Cell is the slot: any view, taking precedence when both are set — the
	// same simple-path-plus-slot idiom as Card.Title vs Card.Header.
	Text func(T) string
	Cell func(T) core.View

	// Weight is the column's FlexGrow share of the row's slack. 0 hugs the
	// cell's content, which is right for a short code or a glyph column;
	// give the column that carries the row's meaning a weight so it takes
	// what the fixed ones leave.
	Weight float64

	// Width fixes the column's content width in px, the same on every row, so
	// a column of short values ("Mar 1", "Mar 22") stays aligned rather than
	// hugging each row's own text. The cell's padding is outside it. 0 leaves
	// the column to Weight or to its content.
	//
	// With Weight also set, Width is the least the column takes and the
	// weight shares out the slack above it. A weightless column with a Width
	// does not shrink either, so a narrow row keeps every fixed column whole
	// and squeezes the weighted ones.
	//
	// It is a width on an inner, unpadded box rather than on the cell, because
	// the cell carries padding, and a padded box's width includes that padding
	// only where box-sizing is border-box. The natives, the hosted WASM page
	// and (since it writes the rule) the static export all are. A CSS page that
	// hosts the runtime without the usual reset would not be, and an unpadded
	// box has one width on every target regardless.
	Width float64

	// Align positions the cell's content on the row axis; the zero value is
	// the leading edge. Numbers want JustifyEnd.
	Align core.JustifyContent

	// Narrow marks a column the table drops in Compact mode: a phone shows
	// title and date, a tablet adds teacher and place.
	Narrow bool

	// Less orders two rows for a client-side sort on this column; setting it
	// also makes the header tappable. Sortable makes the header tappable
	// without a comparator, for a table whose caller sorts server-side and
	// only needs to hear which column was asked for.
	//
	// Which of the two to set is not a matter of convenience: it depends on
	// whether DataTable.Rows is the whole set or a window of it. See the
	// "Sorting sorts the rows you hand it" section on DataTable.
	Less     func(a, b T) bool
	Sortable bool
}

// Sort names the active sort column and direction. DataTable.Sort is a
// pointer so that "no sort" is nil rather than an ambiguous column 0.
type Sort struct {
	Column int
	Desc   bool
}

// ConcernPartialSort: a DataTable sorted client-side (the active Sort names
// a column with a Less) while its Pagination declares a PageCount — which is
// the caller saying the server chooses which rows arrive. The table can only
// order the window it was handed, so the header claims an ordering over the
// whole table and delivers one over one page of it. The fix is to drop the
// column's Less and keep Sortable, letting OnSort go into the query.
//
// Reported through core.ReportConcern rather than detected in core: this is
// a widget-level contract, and core has no business knowing what a DataTable
// is. Debug mode only, like every other concern.
const ConcernPartialSort = "partial-sort"

// DataTable is a header row over a virtualized, keyed body of cell rows,
// with controlled sorting, optional grouping, optional pagination and a
// compact mode for narrow screens.
//
//	┌ Column ────────────────────────────────────────────┐
//	│ ┌ Row (header) ────────────────────────────────┐   │
//	│ │ Title ▲          Teacher         Date        │   │  <- tap sorts
//	│ └──────────────────────────────────────────────┘   │
//	│ ┌ List (body) ─────────────────────────────────┐   │
//	│ │ ▒ January 2026                          (2)  │   │  <- GroupHeader
//	│ │ Grace and Truth   Pastor Ray     Jan 12      │   │  <- key Key(row)
//	│ │ ─────────────────────────────────────────    │   │  <- Dividers
//	│ │ The Vine          Guest          Jan 5       │   │
//	│ └──────────────────────────────────────────────┘   │
//	│ ‹ Prev            Page 1 of 4            Next ›    │  <- Pagination
//	└────────────────────────────────────────────────────┘
//
// # Order of operations
//
// Rows are sorted, then paged, then grouped: the sort decides the order,
// paging takes a window of it, and grouping reads runs off that window.
// Grouping last is what makes a client-side page's headers agree with its
// rows, and sorting first is what makes group runs follow the sort (a table
// sorted by teacher and grouped by month shows a month once per teacher run
// — the honest rendering; see groupRuns).
//
// # Sorting sorts the rows you hand it
//
// A column with Less is sorted by the table, over Rows — all of Rows, and
// only Rows. That is right whenever Rows is the whole set: a slice the
// caller holds, or a fetch that completed, including the client-paged case
// where Pagination slices rows the table already has.
//
// It is wrong when Rows is a window somebody else chose. An offset pager's
// "the three pages loaded so far", or a server-paged table declaring
// PageCount, is a subset selected under some other ordering. Sorting that
// yields the alphabetically-first of the rows that happen to be loaded, and
// puts it under a header claiming to be the alphabetically-first rows. The
// result carries no sign of which it is, which is exactly what makes the
// mistake worth naming: a partial sort looks like a working one, and the
// rows that disprove it are the ones not fetched.
//
// For that table set Sortable instead of Less. The header still taps and
// OnSort still fires; the sort goes into the next query, and the server
// returns a window of the ordering the reader actually asked for.
//
// One shape of this is detectable and is reported as a debug concern: Sort
// active on a Less column while Pagination declares a PageCount, since a
// declared PageCount is the caller saying the server does the paging. See
// ConcernPartialSort. The append-style case has no such signal — a slice of
// accumulated pages is indistinguishable from a complete one — so that half
// is left to this documentation.
//
// # Who owns what
//
// Everything is controlled. The table holds no state and calls no hook: Sort
// is read from the caller and OnSort reports the tap, Pagination.Page is
// read and OnChange reports the step. Only the *work* is optionally the
// table's: a column with Less is sorted here, a Pagination with PageSize and
// no PageCount is sliced here. Both are pure functions of the inputs.
//
// The sort's order is kept between passes and checked against the rows before
// it is used again, so a pass that changes neither Rows nor Sort (a page step,
// a selection) does not sort again: about n comparisons instead of n log n.
// The check reads the current rows, so editing or reordering Rows in place is
// seen, and the table needs no hooks.UseMemo around it.
//
// # Compact
//
// A phone is too narrow for a five-column table. Compact drops every Narrow
// column and leaves the rest; the header and cells stay in step because both
// walk the same filtered column list. The caller decides when the table is
// compact — from a breakpoint, a settings toggle, an orientation event.
type DataTable[T any] struct {
	Columns []Column[T]
	Rows    []T

	// Key returns the reconciler key for a row; nil falls back to positional
	// keys (see GroupedList for the trade-off).
	Key func(T) string

	// GroupBy, Header and HideTrailingCount work as in GroupedList; a group
	// header spans the full row.
	//
	// HideTrailingCount is for the same case there and here: a table fed by
	// an append-style pager, whose last group can still grow. It has no work
	// to do for a table that paginates through Pagination, where every page
	// shows a complete slice of rows the table already holds.
	GroupBy           func(T) Group
	Header            func(Group) core.View
	HideTrailingCount bool

	// StickyHeaders pins each group band while its run scrolls under it, as
	// in GroupedList.
	//
	// It pins the *group* bands, not the column header. The column header is
	// a sibling of the body list rather than a row inside it — that is what
	// keeps it from scrolling away in the first place — and both natives
	// implement pinning inside their lazy container only, so there is nothing
	// there for the marker to mean.
	StickyHeaders bool

	// HeadingLevel places the default group bands in the screen's outline, as
	// in GroupedList. Zero is level 2; a table nested inside a Card should say
	// 3. It reaches GroupHeader, so it does nothing without GroupBy and
	// nothing under a Header override.
	//
	// It says nothing about the *column* header, whose cells carry
	// core.RoleColumnHeader and no level — aria-level is defined for heading,
	// listitem and row, and pointedly not for columnheader.
	HeadingLevel int

	// Sort is the active sort, nil for none. OnSort receives the requested
	// sort when a sortable header is tapped: the same column toggles
	// direction, a different column starts ascending.
	//
	// Whether the table then does the sorting depends on the column: see
	// "Sorting sorts the rows you hand it" above before giving a column a
	// Less on a table whose Rows come a page at a time.
	Sort   *Sort
	OnSort func(Sort)

	// Pagination, when non-nil, renders the numbered footer and — when it
	// carries a PageSize and no PageCount — slices Rows to the current page.
	Pagination *Pagination

	// OnRowTap makes every body row a target.
	OnRowTap func(T)
	// Selected tints a row with the theme's Surface, ListRow's convention.
	Selected func(T) bool

	// Compact drops Narrow columns.
	Compact bool
	// Dividers inserts a hairline between consecutive body rows.
	Dividers bool

	// Empty is rendered in the body when there are no rows; Loading is
	// rendered in the body instead of the rows whenever it is non-nil, so a
	// refresh keeps its header and footer in place.
	Empty   core.View
	Loading core.View

	// Footer is an arbitrary view after the body, before the Pagination
	// footer: a LoadMore for a table that appends rather than pages.
	Footer core.View

	// Style is applied to the outer Column; HeaderStyle to the header row;
	// RowStyle to every body row, after each one's defaults.
	Style       []core.StyleProp
	HeaderStyle []core.StyleProp
	RowStyle    []core.StyleProp
}

func (d DataTable[T]) Render(ctx *core.Context) *core.Node {
	t := ctx.Theme()
	cols := d.visibleColumns()

	if core.IsDebugMode() {
		d.checkPartialSort()
	}

	// The sort yields an order (indices into Rows) rather than sorted rows,
	// so paging can window the order and only the rows on screen are copied
	// out: a 20-row page of a 10,000-row table copies 20 rows, not 10,000.
	order := d.order()
	pager := d.Pagination
	lo, hi := 0, len(d.Rows)
	if pager != nil && pager.PageCount == 0 && pager.PageSize > 0 {
		// Client-side paging: slice here and hand the footer a copy that
		// knows the page count, so "Page 2 of 7" is derived, not declared.
		var page Pagination
		page, lo, hi = d.slice(*pager, len(d.Rows))
		pager = &page
	}
	rows := d.Rows[lo:hi]
	if order != nil {
		rows = pick(d.Rows, order[lo:hi])
	}

	items := make([]core.PropsAndChildren, 0, len(d.Style)+6)
	items = append(items, core.Padding(0), core.Gap(0),
		// The table semantics, which until core grew a role prop this widget
		// could only draw and not say: every container here is a Row or a
		// Column and exports as a div, so a screen reader met a run of text
		// laid out in columns and had no way to know that the third cell of
		// row four belongs under the third header.
		//
		// The set is table > rowgroup > row > cell, with columnheader on the
		// header row's cells. The rowgroup is the one that looks like padding
		// and is not: the body is a core.List, and an unroled element between
		// a table and its rows breaks the ownership that makes them its rows
		// (see core.RoleRowGroup, and "A structural role owns what is inside
		// it" on core.Role for the general rule this and the two limits below
		// are all instances of).
		//
		// One limit worth stating: a grouped table's band headings sit inside
		// that rowgroup and are not rows, which ARIA has no reading for. They
		// are announced as the text they are, out of the table's structure.
		// Making each band its own rowgroup is the fix, and it needs the
		// grouping engine to hand back bands rather than a flat run of
		// children — a change to appendRows that GroupedList shares, and so
		// not one to make on the way past.
		core.AccessibilityRole(core.RoleTable),
	)
	for _, sp := range d.Style {
		items = append(items, sp)
	}

	items = append(items, d.headerRow(ctx, cols))

	body := make([]core.PropsAndChildren, 0, 2*len(rows)+4)
	body = append(body, core.Padding(0), core.Gap(0), core.FlexGrow(1))
	if d.Loading == nil && len(rows) > 0 {
		// The rowgroup only when the list actually holds rows. A busy or
		// empty table puts a single placeholder view in here instead, and a
		// rowgroup owning one paragraph is a claim about a structure that is
		// not there — "table, no rows" is the truth, and it is what the
		// absent rowgroup already says.
		//
		// This is the foreign-child half of the ownership rule, met by
		// withholding the role rather than by moving the child: a container
		// that mixes items with chrome cannot take a structural role, and
		// dropping the role is always available where relocating the chrome
		// is not.
		body = append(body, core.AccessibilityRole(core.RoleRowGroup))
	}
	switch {
	case d.Loading != nil:
		body = append(body, d.Loading)
	case len(rows) == 0:
		if d.Empty != nil {
			body = append(body, d.Empty)
		}
	default:
		body = appendRows(ctx, body, rowsSpec[T]{
			Rows: rows,
			Key:  d.Key,
			// The one field neither widget spells the same way: a table's
			// row is synthesized from its resolved columns, not supplied.
			Row:               func(row T) core.View { return d.cellRow(t, cols, row) },
			GroupBy:           d.GroupBy,
			Header:            d.Header,
			HideTrailingCount: d.HideTrailingCount,
			StickyHeaders:     d.StickyHeaders,
			HeadingLevel:      d.HeadingLevel,
			Dividers:          d.Dividers,
			Wrap:              d.wrapRow,
		})
	}
	items = append(items, core.List(body...))

	if d.Footer != nil {
		items = append(items, d.Footer)
	}
	if pager != nil {
		items = append(items, *pager)
	}
	return core.Column(items...).Render(ctx)
}

// visibleColumns is Columns with the Narrow ones removed in Compact mode.
// The original index is kept alongside so Sort.Column and OnSort keep
// speaking in terms of the caller's column list, not the filtered one —
// otherwise toggling Compact would silently re-point the active sort.
type visibleColumn[T any] struct {
	Column[T]
	index int
}

func (d DataTable[T]) visibleColumns() []visibleColumn[T] {
	out := make([]visibleColumn[T], 0, len(d.Columns))
	for i, c := range d.Columns {
		if d.Compact && c.Narrow {
			continue
		}
		out = append(out, visibleColumn[T]{Column: c, index: i})
	}
	return out
}

// checkPartialSort reports the one shape of a partial sort the table can see:
// sorting here, over rows the caller has said the server pages. See
// ConcernPartialSort.
//
// Gated by the caller on IsDebugMode, per ReportConcern's contract — the
// detail string costs a Sprintf and a release build should not pay for one.
// The concern collector deduplicates on kind+detail, so a table that renders
// every frame occupies one entry with a rising count.
func (d DataTable[T]) checkPartialSort() {
	if d.Sort == nil || d.Pagination == nil || d.Pagination.PageCount <= 0 {
		return
	}
	col := d.Sort.Column
	if col < 0 || col >= len(d.Columns) || d.Columns[col].Less == nil {
		return
	}
	core.ReportConcern(ConcernPartialSort, fmt.Sprintf(
		"column %q has a Less, so it is sorted over the %d rows given, but "+
			"Pagination.PageCount is %d: the server chose those rows. Use "+
			"Sortable without Less and sort in the query.",
		d.Columns[col].Title, len(d.Rows), d.Pagination.PageCount))
}

// order returns the indices of Rows in the order the active sort shows them,
// or nil when the table shows Rows as given: no sort, a column without a
// comparator, or fewer than two rows. The sort is stable, and Rows itself is
// never reordered: it is the caller's slice and a widget must not reorder it
// under them.
//
// The order is shared with sortCache and is read-only: Render slices it and
// reads it, nothing writes it.
func (d DataTable[T]) order() []int {
	if d.Sort == nil || d.Sort.Column < 0 || d.Sort.Column >= len(d.Columns) {
		return nil
	}
	less := d.Columns[d.Sort.Column].Less
	if less == nil || len(d.Rows) < 2 {
		return nil
	}
	if d.Sort.Desc {
		// Descending reverses the comparator and not the result, so equal
		// rows keep the caller's order in both directions.
		asc := less
		less = func(a, b T) bool { return asc(b, a) }
	}
	return sortOrder(d.Rows, d.Sort.Column, d.Sort.Desc, less)
}

// pick copies rows out in the order idx names.
func pick[T any](rows []T, idx []int) []T {
	out := make([]T, len(idx))
	for k, i := range idx {
		out[k] = rows[i]
	}
	return out
}

// # Sorting once (plan P8b, N-139)
//
// Render runs on every pass of the screen, not only when the rows or the sort
// change: a page step, a selection tap or a keystroke elsewhere re-renders the
// table. On BenchmarkDataTable10000Rows (10,000 rows by a string column, pages
// of 20, Apple M3), the stable sort every pass did took 4.4 ms, 98% of the
// pass; the rest of the pass took 0.06 ms.
//
// The order is kept between passes, but nothing about the inputs proves it is
// still right. Column.Less is a new closure every pass, and funcs cannot be
// compared. Rows may be the same slice reordered or edited in place, or a
// slice of pointers whose targets changed. Keying a cache on any of those and
// trusting the hit goes stale. A hook slot (hooks.UseMemo) would hold the order
// per table, but DataTable calls no hook so that a screen can render it
// conditionally without moving its own hook cursor.
//
// So a kept order is checked before it is used, against the current rows and
// the current Less:
//
//	kept: [3 0 4 1 2]          for each adjacent pair (i, j) in the order:
//	       │ │ │ │ │             Less(rows[i], rows[j])          -> in order
//	       ▼ ▼ ▼ ▼ ▼             Less(rows[j], rows[i])          -> stale
//	rows: r3 r0 r4 r1 r2         neither (equal) and i < j        -> in order
//	                             neither (equal) and i > j        -> stale
//
// A stable sort's result is the one order in which rows rise by Less and equal
// rows rise by index. That is a strict total order (given that Less is a
// strict weak ordering, which sort already requires), so an order whose every
// adjacent pair rises is that order, whatever produced it. The check therefore
// needs nothing from the key to be right. The key only decides which kept
// order is worth checking.
//
// The check costs n-1 to 2(n-1) calls of Less and no allocation. On the same
// benchmark a pass that reuses the order takes 0.11 ms, of which checking the
// order is 0.05 ms. Render also copies out only the page it shows rather than
// every row. A failed check falls through to a fresh sort, so a wrong
// candidate costs no more than one extra partial pass over the rows, and for
// unrelated rows that pass usually stops at the first pair.

// sortCacheSize is the number of kept orders. A screen rarely shows more than
// a few sorted tables, and an order costs 8 bytes a row (80 KB at 10,000).
const sortCacheSize = 16

// sortKey picks the candidate order for a table. rows is the address of the
// first element of Rows as an integer, which says "the same backing array"
// without keeping the array alive the way a pointer held in a package-level
// cache would. An address reused by a later array gives a candidate that the
// check accepts only if it really is that array's order.
//
// Rows rebuilt every pass (filtered in Render, say) get a new address each
// time and always miss. Such a table pays only the sort, and the sort itself
// is now pdqsort over indices: a cold pass on the benchmark takes 1.4 ms,
// against 4.4 ms with sort.SliceStable over the rows.
type sortKey struct {
	rows uintptr
	n    int
	col  int
	desc bool
}

type sortEntry struct {
	key   sortKey
	order []int
}

var sortCache = struct {
	mu    sync.Mutex
	lru   *list.List // front is most recently used; values are *sortEntry
	index map[sortKey]*list.Element
}{lru: list.New(), index: map[sortKey]*list.Element{}}

// sortOrder returns the stable order of rows under less, reusing the order
// kept for key when it still holds. less is the effective comparator, already
// reversed for a descending sort; col and desc only make up the key.
//
// The cache lock is not held while Less runs: Less is the caller's code, and
// two tables on different managers should not wait on each other's sorts. Two
// passes racing on one key both sort, and the second store wins, which is
// harmless because both orders are the same.
func sortOrder[T any](rows []T, col int, desc bool, less func(a, b T) bool) []int {
	key := sortKey{rows: reflect.ValueOf(rows).Pointer(), n: len(rows), col: col, desc: desc}

	sortCache.mu.Lock()
	var kept []int
	if el, ok := sortCache.index[key]; ok {
		sortCache.lru.MoveToFront(el)
		kept = el.Value.(*sortEntry).order
	}
	sortCache.mu.Unlock()
	if kept != nil && orderHolds(rows, kept, less) {
		return kept
	}

	order := sortIndices(rows, less)

	sortCache.mu.Lock()
	defer sortCache.mu.Unlock()
	if el, ok := sortCache.index[key]; ok {
		// Replace the stale order in place; the entry is already in the
		// index, so it only moves to the front.
		el.Value.(*sortEntry).order = order
		sortCache.lru.MoveToFront(el)
		return order
	}
	sortCache.index[key] = sortCache.lru.PushFront(&sortEntry{key: key, order: order})
	for sortCache.lru.Len() > sortCacheSize {
		last := sortCache.lru.Back()
		sortCache.lru.Remove(last)
		delete(sortCache.index, last.Value.(*sortEntry).key)
	}
	return order
}

// orderHolds reports whether order is still the stable sort of rows under
// less: every adjacent pair rises by less, or is equal and rises by index.
// See "Sorting once" above for why the adjacent pairs settle it. order must be
// a permutation of rows' indices, which the key's n guarantees: every kept
// order came from sortIndices over that many rows.
func orderHolds[T any](rows []T, order []int, less func(a, b T) bool) bool {
	for k := 1; k < len(order); k++ {
		i, j := order[k-1], order[k]
		if less(rows[i], rows[j]) {
			continue
		}
		if less(rows[j], rows[i]) || i > j {
			return false
		}
	}
	return true
}

// sortIndices sorts the indices of rows by less, breaking ties by index.
//
// The tiebreak makes the order total, so any correct sort gives the stable
// sort's answer. That lets this use slices.SortFunc (pdqsort), which is
// faster than a stable sort, and sorting ints moves 8 bytes per swap however
// large T is. The comparator calls less at most twice per comparison, as
// any stable sort built on a bool less must.
func sortIndices[T any](rows []T, less func(a, b T) bool) []int {
	order := make([]int, len(rows))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(i, j int) int {
		switch {
		case less(rows[i], rows[j]):
			return -1
		case less(rows[j], rows[i]):
			return 1
		}
		return cmp.Compare(i, j)
	})
	return order
}

// slice returns the pager with PageCount filled in and Page clamped, and the
// bounds of the window of n rows it names. A stale Page past the end (rows
// were removed) lands on the last page rather than on an empty one.
//
// It returns bounds rather than rows so that Render can window either Rows
// itself or the sort's order of it.
func (d DataTable[T]) slice(p Pagination, n int) (Pagination, int, int) {
	p.PageCount = (n + p.PageSize - 1) / p.PageSize
	if p.PageCount == 0 {
		p.PageCount = 1
	}
	if p.Page < 0 {
		p.Page = 0
	}
	if p.Page > p.PageCount-1 {
		p.Page = p.PageCount - 1
	}
	start := p.Page * p.PageSize
	end := start + p.PageSize
	if end > n {
		end = n
	}
	return p, start, end
}

// headerRow is the column titles, each a tappable cell when its column
// sorts, with a direction glyph on the active one.
func (d DataTable[T]) headerRow(ctx *core.Context, cols []visibleColumn[T]) core.View {
	t := ctx.Theme()
	items := make([]core.PropsAndChildren, 0, len(cols)+len(d.HeaderStyle)+6)
	items = append(items,
		core.Padding(0),
		core.Gap(0),
		core.AlignItemsProp(core.AlignItemsCenter),
		core.BackgroundColor(t.Colors.Surface),
		core.BorderColor(t.Colors.BorderColor()),
		core.BorderWidth(1),
		// A row of the table, directly owned by it — no rowgroup here,
		// because there is no container between this and the Column.
		core.AccessibilityRole(core.RoleRow),
	)
	for _, sp := range d.HeaderStyle {
		items = append(items, sp)
	}

	for _, c := range cols {
		title := c.Title
		sortable := d.OnSort != nil && (c.Less != nil || c.Sortable)
		active := d.Sort != nil && d.Sort.Column == c.index
		if active {
			if d.Sort.Desc {
				title += " ▼"
			} else {
				title += " ▲"
			}
		}

		cell := []core.PropsAndChildren{
			core.Text(title,
				core.UseStyle(t.Typography.Caption),
				core.FontWeight(core.Bold),
				core.TextColor(t.Colors.TextSecondary)),
		}
		if sortable {
			// The next sort this tap asks for: toggle on the active column,
			// start ascending on any other. Computed here, in the render,
			// so the callback captures a value and not the table.
			next := Sort{Column: c.index}
			if active {
				next.Desc = !d.Sort.Desc
			}
			cell = append(cell,
				core.OnClick(func() { d.OnSort(next) }),
				core.AccessibilityHint("Sorts by "+c.Title),
			)
		}
		items = append(items, d.cell(t, c.Column, core.RoleColumnHeader, cell...))
	}
	return core.Row(items...)
}

// cellRow is one body row: a cell per visible column.
func (d DataTable[T]) cellRow(t *core.Theme, cols []visibleColumn[T], row T) core.View {
	items := make([]core.PropsAndChildren, 0, len(cols)+len(d.RowStyle)+4)
	items = append(items,
		core.Padding(0),
		core.Gap(0),
		core.AlignItemsProp(core.AlignItemsCenter),
		core.AccessibilityRole(core.RoleRow),
	)
	for _, sp := range d.RowStyle {
		items = append(items, sp)
	}
	for _, c := range cols {
		var content core.View
		switch {
		case c.Cell != nil:
			content = c.Cell(row)
		case c.Text != nil:
			content = core.Text(c.Text(row), core.UseStyle(t.Typography.Body))
		default:
			content = core.Fragment()
		}
		items = append(items, d.cell(t, c.Column, core.RoleCell, content))
	}
	return core.Row(items...)
}

// cell is the sized, padded box every header and body cell sits in. A Row
// rather than a Box so Align can use flex justification, which every target
// implements, rather than text alignment, which only text nodes have.
//
// The role is a parameter rather than a constant because this one function
// builds both kinds: a header cell is a columnheader, which is what lets a
// reader on row four be told the column's title along with the value, and a
// body cell is a cell. Passing it keeps the two callers from each rebuilding
// the padding and the weight to differ in one attribute.
func (d DataTable[T]) cell(t *core.Theme, c Column[T], role core.Role, content ...core.PropsAndChildren) core.View {
	items := make([]core.PropsAndChildren, 0, len(content)+6)
	items = append(items,
		core.Padding(0),
		core.PaddingHorizontal(t.Spacing.SM),
		core.PaddingVertical(t.Spacing.SM),
		core.AlignItemsProp(core.AlignItemsCenter),
		core.AccessibilityRole(role),
	)
	if c.Weight > 0 {
		items = append(items, core.FlexGrow(c.Weight))
	}
	if c.Width > 0 {
		if c.Weight == 0 {
			items = append(items, core.FlexShrink(0))
		}
		// The inner box carries the width and the justification, so Align
		// places the content inside the fixed width, not the fixed box
		// inside a cell that has grown past it.
		inner := make([]core.PropsAndChildren, 0, len(content)+5)
		inner = append(inner,
			core.Padding(0),
			core.MinWidth(px(c.Width)),
			core.AlignItemsProp(core.AlignItemsCenter),
		)
		if c.Weight == 0 {
			inner = append(inner, core.Width(px(c.Width)))
		} else {
			inner = append(inner, core.FlexGrow(1))
		}
		if c.Align != "" {
			inner = append(inner, core.Justify(c.Align))
		}
		inner = append(inner, content...)
		items = append(items, core.Row(inner...))
		return core.Row(items...)
	}
	if c.Align != "" {
		items = append(items, core.Justify(c.Align))
	}
	items = append(items, content...)
	return core.Row(items...)
}

// wrapRow adds the per-row behavior that is the table's rather than the
// cells': the tap target and the selection tint. Applied by appendRows around
// cellRow's output so the keyed node is the one carrying the handler.
func (d DataTable[T]) wrapRow(row T, v core.View) core.View {
	tap := d.OnRowTap != nil
	selected := d.Selected != nil && d.Selected(row)
	if !tap && !selected {
		return v
	}
	return core.ComponentFunc(func(ctx *core.Context) *core.Node {
		n := v.Render(ctx)
		if selected {
			n.Style.Background = ctx.Theme().Colors.Surface
		}
		if tap {
			// Guarded like ListRow: a presentational table registers no
			// callback per row.
			core.OnClick(func() { d.OnRowTap(row) }).Apply(ctx, n)
		}
		return n
	})
}
