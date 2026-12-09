package comps

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/rohanthewiz/grmob/core"
	"github.com/rohanthewiz/grmob/htmlout"
)

var sermonColumns = []Column[sermon]{
	{Title: "Title", Text: func(s sermon) string { return s.Title }, Weight: 2,
		Less: func(a, b sermon) bool { return a.Title < b.Title }},
	{Title: "Month", Text: func(s sermon) string { return s.Month }, Narrow: true},
	{Title: "ID", Cell: func(s sermon) core.View { return Badge{Text: itoa(s.ID)} },
		Align: core.JustifyEnd, Sortable: true},
}

// tableParts splits a rendered DataTable into its header row and body list.
func tableParts(t *testing.T, n *core.Node) (header, body *core.Node) {
	t.Helper()
	if n.Type != "Column" || len(n.Children) < 2 {
		t.Fatalf("DataTable should be a Column of header + body, got %q with %d children", n.Type, len(n.Children))
	}
	header, body = n.Children[0], n.Children[1]
	if header.Type != "Row" || body.Type != "List" {
		t.Fatalf("want Row header and List body, got %q and %q", header.Type, body.Type)
	}
	return header, body
}

func TestDataTableHeaderCellsAndBodyRows(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	n := DataTable[sermon]{Columns: sermonColumns, Rows: sermons, Key: sermonKey}.Render(ctx)
	header, body := tableParts(t, n)

	if len(header.Children) != 3 {
		t.Fatalf("header should have one cell per column, got %d", len(header.Children))
	}
	// Weight becomes FlexGrow; a weightless column hugs its content; Align
	// becomes flex justification on the cell.
	if header.Children[0].Style.FlexGrow != 2 || header.Children[1].Style.FlexGrow != 0 {
		t.Errorf("cell FlexGrow = %v, %v; want 2, 0", header.Children[0].Style.FlexGrow, header.Children[1].Style.FlexGrow)
	}
	if header.Children[2].Style.JustifyContent != core.JustifyEnd {
		t.Errorf("Align should set the cell's justification, got %q", header.Children[2].Style.JustifyContent)
	}

	if got := strings.Join(childKeys(body), " "); got != "sermon:1 sermon:2 sermon:3 sermon:4 sermon:5" {
		t.Errorf("body keys = %q", got)
	}
	row := body.Children[0]
	if len(row.Children) != 3 || findText(row, "Grace") == nil || findText(row, "1") == nil {
		t.Error("a body row should carry one cell per column with Text and Cell content")
	}
}

func TestDataTableSortIsControlledAndToggles(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	var asked Sort
	n := DataTable[sermon]{
		Columns: sermonColumns, Rows: sermons, Key: sermonKey,
		Sort:   &Sort{Column: 0},
		OnSort: func(s Sort) { asked = s },
	}.Render(ctx)
	header, body := tableParts(t, n)

	// Client-side sort on the column with a comparator, ascending.
	if got := strings.Join(childKeys(body), " "); got != "sermon:1 sermon:4 sermon:5 sermon:2 sermon:3" {
		t.Errorf("rows should be sorted by title ascending, got %q", got)
	}
	if findText(header, "Title ▲") == nil {
		t.Error("active column shows the ascending glyph")
	}

	// Month has neither Less nor Sortable: no handler. Title and ID do.
	if _, ok := header.Children[1].Props["onClick"]; ok {
		t.Error("an unsortable column must not register a handler")
	}
	ctx.TriggerCallback(header.Children[0].Props["onClick"].(string))
	if asked != (Sort{Column: 0, Desc: true}) {
		t.Errorf("tapping the active column toggles direction, got %+v", asked)
	}
	ctx.TriggerCallback(header.Children[2].Props["onClick"].(string))
	if asked != (Sort{Column: 2}) {
		t.Errorf("tapping another column starts ascending, got %+v", asked)
	}

	// Descending, and the caller's slice is untouched by the sort.
	ctx.BeginRenderPass()
	n = DataTable[sermon]{Columns: sermonColumns, Rows: sermons, Key: sermonKey,
		Sort: &Sort{Column: 0, Desc: true}, OnSort: func(Sort) {}}.Render(ctx)
	_, body = tableParts(t, n)
	if got := strings.Join(childKeys(body), " "); got != "sermon:3 sermon:2 sermon:5 sermon:4 sermon:1" {
		t.Errorf("descending order = %q", got)
	}
	if sermons[0].ID != 1 || sermons[4].ID != 5 {
		t.Error("sorting must not reorder the caller's Rows")
	}
}

func TestDataTableSortableWithoutComparatorReportsOnly(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	n := DataTable[sermon]{Columns: sermonColumns, Rows: sermons, Key: sermonKey,
		Sort: &Sort{Column: 2, Desc: true}, OnSort: func(Sort) {}}.Render(ctx)
	header, body := tableParts(t, n)
	if findText(header, "ID ▼") == nil {
		t.Error("a server-sorted column still shows its glyph")
	}
	if got := strings.Join(childKeys(body), " "); got != "sermon:1 sermon:2 sermon:3 sermon:4 sermon:5" {
		t.Errorf("without Less the rows keep the caller's order, got %q", got)
	}
}

func TestDataTableCompactDropsNarrowColumnsButKeepsIndices(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	var asked Sort
	n := DataTable[sermon]{Columns: sermonColumns, Rows: sermons[:1], Key: sermonKey,
		Compact: true, Sort: &Sort{Column: 2}, OnSort: func(s Sort) { asked = s }}.Render(ctx)
	header, body := tableParts(t, n)
	if len(header.Children) != 2 || findText(header, "Month") != nil {
		t.Fatalf("compact header should drop the Narrow column, got %d cells", len(header.Children))
	}
	if len(body.Children[0].Children) != 2 {
		t.Error("body rows must drop the same column as the header")
	}
	// ID is the caller's column 2 even though it is the second visible cell.
	if findText(header, "ID ▲") == nil {
		t.Error("Sort.Column addresses the caller's column list, not the visible one")
	}
	ctx.TriggerCallback(header.Children[1].Props["onClick"].(string))
	if asked.Column != 2 {
		t.Errorf("OnSort reports the caller's column index, got %d", asked.Column)
	}
}

func TestDataTableClientSidePaging(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	n := DataTable[sermon]{Columns: sermonColumns, Rows: sermons, Key: sermonKey,
		Pagination: &Pagination{Page: 1, PageSize: 2, OnChange: func(int) {}}}.Render(ctx)
	_, body := tableParts(t, n)
	if got := strings.Join(childKeys(body), " "); got != "sermon:3 sermon:4" {
		t.Errorf("page 1 of size 2 = %q", got)
	}
	if findText(n, "Page 2 of 3") == nil {
		t.Error("the footer should derive the page count from the rows")
	}

	// A stale page past the end lands on the last page.
	ctx.BeginRenderPass()
	n = DataTable[sermon]{Columns: sermonColumns, Rows: sermons, Key: sermonKey,
		Pagination: &Pagination{Page: 9, PageSize: 2}}.Render(ctx)
	_, body = tableParts(t, n)
	if got := strings.Join(childKeys(body), " "); got != "sermon:5" {
		t.Errorf("clamped last page = %q", got)
	}
	if findText(n, "Page 3 of 3") == nil {
		t.Error("clamped footer should read Page 3 of 3")
	}
}

func TestDataTableServerSidePagingLeavesRowsAlone(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	n := DataTable[sermon]{Columns: sermonColumns, Rows: sermons[:2], Key: sermonKey,
		Pagination: &Pagination{Page: 3, PageSize: 2, PageCount: 10}}.Render(ctx)
	_, body := tableParts(t, n)
	if len(body.Children) != 2 || findText(n, "Page 4 of 10") == nil {
		t.Error("with PageCount set the caller owns paging: rows and label pass through")
	}
}

// The partial-sort concern: sorting here, over rows the caller has said the
// server pages, is the one shape of the mistake the table can detect.
//
// The three negative cases matter as much as the positive one — a concern
// that fires on a correct table is worse than no concern at all, since the
// list it lands in is meant to be read as "these are bugs".
func TestDataTableReportsSortingOverAServerPagedWindow(t *testing.T) {
	core.SetDebugMode(true)
	defer core.SetDebugMode(false)

	// PageCount declared by the caller: the server picked these rows, and
	// the Title column carries a Less, so the table sorts a window.
	core.ClearConcerns()
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	DataTable[sermon]{
		Columns: sermonColumns, Rows: sermons, Key: sermonKey,
		Sort:       &Sort{Column: 0},
		Pagination: &Pagination{Page: 0, PageCount: 9, OnChange: func(int) {}},
	}.Render(ctx)
	if !hasConcern(ConcernPartialSort) {
		t.Error("sorting client-side under a server-declared PageCount should be reported")
	}

	// Every arrangement that is actually correct, each differing from the
	// case above in one thing only.
	fine := []struct {
		name  string
		table DataTable[sermon]
	}{
		{"client-side paging: the table holds every row and slices them itself",
			DataTable[sermon]{Columns: sermonColumns, Rows: sermons, Key: sermonKey,
				Sort:       &Sort{Column: 0},
				Pagination: &Pagination{Page: 0, PageSize: 2, OnChange: func(int) {}}}},
		{"server paging with Sortable, not Less: the tap goes to the query",
			DataTable[sermon]{Columns: sermonColumns, Rows: sermons, Key: sermonKey,
				Sort:       &Sort{Column: 2}, // the ID column: Sortable, no Less
				Pagination: &Pagination{Page: 0, PageCount: 9, OnChange: func(int) {}}}},
		{"server paging with no active sort at all",
			DataTable[sermon]{Columns: sermonColumns, Rows: sermons, Key: sermonKey,
				Pagination: &Pagination{Page: 0, PageCount: 9, OnChange: func(int) {}}}},
	}
	for _, c := range fine {
		core.ClearConcerns()
		ctx.BeginRenderPass()
		c.table.Render(ctx)
		if hasConcern(ConcernPartialSort) {
			t.Errorf("false positive — %s", c.name)
		}
	}

	// Off in a release build: the check is behind IsDebugMode, so nothing is
	// recorded and nothing is built to record.
	core.SetDebugMode(false)
	core.ClearConcerns()
	ctx.BeginRenderPass()
	DataTable[sermon]{
		Columns: sermonColumns, Rows: sermons, Key: sermonKey,
		Sort:       &Sort{Column: 0},
		Pagination: &Pagination{Page: 0, PageCount: 9, OnChange: func(int) {}},
	}.Render(ctx)
	if hasConcern(ConcernPartialSort) {
		t.Error("the check should cost nothing and record nothing with debug off")
	}
}

// hasConcern reports whether the collector holds a concern of this kind.
func hasConcern(kind string) bool {
	for _, c := range core.Concerns() {
		if c.Kind == kind {
			return true
		}
	}
	return false
}

// The trailing group's count is suppressed here for the same reason as in
// GroupedList: a table fed by an append-style pager holds only the rows
// loaded so far, so its last run is still open. Pinned separately because
// DataTable reaches appendRows down a different path (its own cell renderer
// and row wrapper), and a knob dropped from its rowsSpec literal would
// otherwise go unnoticed — see TestBothWidgetsForwardEveryRowsSpecKnob for
// the same check across all ten at once.
func TestDataTableHidesTheTrailingCountWhenMoreMayFollow(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	table := DataTable[sermon]{
		Columns: sermonColumns, Rows: sermons, Key: sermonKey, GroupBy: byMonth,
		HideTrailingCount: true,
	}
	_, body := tableParts(t, table.Render(ctx))

	// Body children: header, 2 rows, header, 1 row, header, 2 rows.
	if findText(body.Children[0], "2") == nil {
		t.Error("a closed group header lost its count badge")
	}
	trailing := body.Children[5]
	if findText(trailing, "Month 2025-11") == nil {
		t.Fatalf("child 5 is not the trailing header: %+v", trailing)
	}
	if findText(trailing, "2") != nil {
		t.Error("the open trailing group published a count the next page can invalidate")
	}

	ctx.EndRenderPass()
	ctx.BeginRenderPass()
	table.HideTrailingCount = false
	_, body = tableParts(t, table.Render(ctx))
	if findText(body.Children[5], "2") == nil {
		t.Error("with nothing more to load the trailing group should carry its count")
	}
}

func TestDataTableRowTapSelectionGroupingAndStates(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	var tapped sermon
	n := DataTable[sermon]{
		Columns: sermonColumns, Rows: sermons, Key: sermonKey,
		GroupBy:  byMonth,
		OnRowTap: func(s sermon) { tapped = s },
		Selected: func(s sermon) bool { return s.ID == 3 },
		Dividers: true,
	}.Render(ctx)
	_, body := tableParts(t, n)
	got := strings.Join(childKeys(body), " ")
	want := "group:2026-01 sermon:1 sep:sermon:1 sermon:2 group:2025-12 sermon:3 group:2025-11 sermon:4 sep:sermon:4 sermon:5"
	if got != want {
		t.Errorf("grouped body keys\n got %q\nwant %q", got, want)
	}
	row3 := findFirst(body, func(n *core.Node) bool { return n.Key == "sermon:3" })
	if row3.Style.Background != core.DefaultTheme.Colors.Surface {
		t.Errorf("selected row should take the Surface tint, got %q", row3.Style.Background)
	}
	ctx.TriggerCallback(row3.Props["onClick"].(string))
	if tapped.ID != 3 {
		t.Errorf("OnRowTap should receive the row, got %+v", tapped)
	}

	ctx.BeginRenderPass()
	n = DataTable[sermon]{Columns: sermonColumns, Rows: sermons, Key: sermonKey,
		Loading: core.Text("busy")}.Render(ctx)
	_, body = tableParts(t, n)
	if len(body.Children) != 1 || findText(body, "busy") == nil {
		t.Error("Loading replaces the body rows and keeps the header")
	}

	ctx.BeginRenderPass()
	n = DataTable[sermon]{Columns: sermonColumns, Key: sermonKey, Empty: core.Text("none")}.Render(ctx)
	_, body = tableParts(t, n)
	if findText(body, "none") == nil {
		t.Error("Empty renders in the body when there are no rows")
	}
	if _, ok := body.Children[0].Props["onClick"]; ok {
		t.Error("a presentational table registers no row handlers")
	}
}

func TestDataTableExportsHTML(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	n := DataTable[sermon]{Columns: sermonColumns, Rows: sermons, Key: sermonKey,
		Pagination: &Pagination{PageSize: 3}}.Render(ctx)
	html := htmlout.ExportHTML(n)
	for _, want := range []string{"Title", "Grace", "Vine", "Page 1 of 2"} {
		if !strings.Contains(html, want) {
			t.Errorf("exported HTML should contain %q", want)
		}
	}
	if strings.Contains(html, "Light") {
		t.Error("rows beyond the page must not be exported")
	}
}

// StickyHeaders pins the *group* bands, as in GroupedList. The column header
// is deliberately not among them: it is a sibling of the body list rather
// than a row inside it — which is what keeps it from scrolling away in the
// first place — and both natives implement pinning inside their lazy
// container only.
func TestDataTableStickyHeadersPinTheGroupBandsOnly(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()

	n := DataTable[sermon]{
		Rows:          sermons,
		Key:           sermonKey,
		Columns:       []Column[sermon]{{Title: "Title", Text: func(s sermon) string { return s.Title }}},
		GroupBy:       byMonth,
		StickyHeaders: true,
	}.Render(ctx)

	body := findFirst(n, func(c *core.Node) bool { return c.Type == "List" })
	if body == nil {
		t.Fatal("no body List rendered")
	}
	bands := 0
	for _, child := range body.Children {
		if !strings.HasPrefix(child.Key, "group:") {
			continue
		}
		bands++
		if child.Style == nil || child.Style.Position != core.PositionSticky {
			t.Errorf("band %q is not sticky: %+v", child.Key, child.Style)
		}
	}
	if bands == 0 {
		t.Fatal("no group bands rendered")
	}
	// The column header sits outside the list, so nothing there is pinned.
	for _, child := range n.Children {
		if child.Type == "List" {
			continue
		}
		if child.Style != nil && child.Style.Position == core.PositionSticky {
			t.Error("the column header was pinned — no native renderer can honor that, " +
				"so it would be a web-only behavior sold as a cross-platform one")
		}
	}
}

// The table semantics, which is what a screen reader needs in order to say
// "Month, March" on the third cell of the fourth row rather than "March".
//
// The chain is checked whole — table > rowgroup > row > cell, with
// columnheader on the header cells — because it is only a chain: ARIA takes
// the rows a table *owns*, so a link missing in the middle does not degrade
// the structure, it deletes it. The rowgroup on the body list is the link that
// looks like an accident and is not.
func TestDataTableCarriesTheTableSemantics(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	n := DataTable[sermon]{Columns: sermonColumns, Rows: sermons, Key: sermonKey}.Render(ctx)
	header, body := tableParts(t, n)

	if n.Style.AccessibilityRole != core.RoleTable {
		t.Errorf("the table itself = %q, want table", n.Style.AccessibilityRole)
	}
	if body.Style.AccessibilityRole != core.RoleRowGroup {
		t.Errorf("the body list = %q, want rowgroup — without it the rows are not the "+
			"table's rows", body.Style.AccessibilityRole)
	}
	if header.Style.AccessibilityRole != core.RoleRow {
		t.Errorf("the header row = %q, want row", header.Style.AccessibilityRole)
	}
	for i, cell := range header.Children {
		if cell.Style.AccessibilityRole != core.RoleColumnHeader {
			t.Errorf("header cell %d = %q, want columnheader", i, cell.Style.AccessibilityRole)
		}
	}

	row := body.Children[0]
	if row.Style.AccessibilityRole != core.RoleRow {
		t.Errorf("a body row = %q, want row", row.Style.AccessibilityRole)
	}
	for i, cell := range row.Children {
		if cell.Style.AccessibilityRole != core.RoleCell {
			t.Errorf("body cell %d = %q, want cell", i, cell.Style.AccessibilityRole)
		}
	}
}

// The rowgroup is a claim that this container holds the table's rows, so it
// is withheld when it does not: a busy or empty table puts one placeholder
// view in the body list, and "table, no rows" — which an absent rowgroup
// already says — beats a rowgroup owning a paragraph.
func TestDataTableWithoutRowsClaimsNoRowGroup(t *testing.T) {
	for _, tc := range []struct {
		name  string
		table DataTable[sermon]
	}{
		{"empty", DataTable[sermon]{Columns: sermonColumns, Key: sermonKey,
			Empty: EmptyState{Title: "No sermons"}}},
		{"busy", DataTable[sermon]{Columns: sermonColumns, Rows: sermons, Key: sermonKey,
			Loading: Skeleton{Lines: 3}}},
	} {
		ctx := core.NewContext()
		ctx.BeginRenderPass()
		_, body := tableParts(t, tc.table.Render(ctx))
		if body.Style.AccessibilityRole != core.RoleNone {
			t.Errorf("%s table: body list = %q, want no rowgroup", tc.name, body.Style.AccessibilityRole)
		}
	}
}

// Width fixes a column's content width on an inner, unpadded box: exact and
// unshrinking without a weight, a floor with one, and Align moves the content
// inside the fixed width.
func TestDataTableColumnWidth(t *testing.T) {
	ctx := core.NewContext()
	ctx.BeginRenderPass()
	cols := []Column[sermon]{
		{Title: "Title", Text: func(s sermon) string { return s.Title }, Weight: 1, Width: 80},
		{Title: "Month", Text: func(s sermon) string { return s.Month }, Width: 48, Align: core.JustifyEnd},
	}
	n := DataTable[sermon]{Columns: cols, Rows: sermons, Key: sermonKey}.Render(ctx)
	_, body := tableParts(t, n)
	for _, row := range body.Children {
		grown, fixed := row.Children[0], row.Children[1]
		if _, declared := grown.Style.ShrinkFactor(); grown.Style.FlexGrow != 1 || declared {
			t.Errorf("weighted cell: grow %v, shrink declared %v; want 1 and the default", grown.Style.FlexGrow, declared)
		}
		if in := grown.Children[0]; in.Style.MinWidth != "80px" || in.Style.Width != "" || in.Style.FlexGrow != 1 {
			t.Errorf("weighted inner box = %+v, want MinWidth 80px growing", in.Style)
		}
		if f, declared := fixed.Style.ShrinkFactor(); !declared || f != 0 {
			t.Error("a fixed-width column without a weight should not shrink")
		}
		in := fixed.Children[0]
		if in.Style.Width != "48px" || in.Style.JustifyContent != core.JustifyEnd || in.Style.Padding != (core.EdgeInsets{}) {
			t.Errorf("fixed inner box = %+v, want Width 48px, JustifyEnd, no padding", in.Style)
		}
	}
}

// sortRow is a row for the sort-cache tests: Key is what Less reads, ID says
// which row it is once the order is out.
type sortRow struct {
	ID  int
	Key string
}

// stableSorted is the sort DataTable did before it kept orders, a stable
// sort of a copy, used here as the oracle.
func stableSorted[T any](rows []T, less func(a, b T) bool, desc bool) []T {
	out := slices.Clone(rows)
	sort.SliceStable(out, func(i, j int) bool {
		if desc {
			return less(out[j], out[i])
		}
		return less(out[i], out[j])
	})
	return out
}

// tableOrder is the table's rows in the order it shows them, without a render.
func tableOrder[T any](d DataTable[T]) []T {
	if order := d.order(); order != nil {
		return pick(d.Rows, order)
	}
	return d.Rows
}

// The order is kept between passes and checked before it is reused (plan
// P8b, N-139). A pass over unchanged rows makes at most 2(n-1) calls of Less
// instead of a sort's n log n, and every way a caller can change what the
// order should be without changing the key is still seen: an in-place shuffle
// or edit, a change behind a pointer, a Less that now means something else,
// and rows that become equal and must fall back to the caller's order.
func TestTheSortIsKeptAndCheckedBeforeReuse(t *testing.T) {
	const n = 1000
	r := rand.New(rand.NewPCG(1, 2))
	rows := make([]sortRow, n)
	for i := range rows {
		// 300 distinct keys over 1,000 rows, so ties are common and
		// stability is exercised throughout.
		rows[i] = sortRow{ID: i, Key: fmt.Sprintf("k%03d", r.IntN(300))}
	}
	calls := 0
	byKey := func(a, b sortRow) bool { calls++; return a.Key < b.Key }
	table := func(desc bool) DataTable[sortRow] {
		return DataTable[sortRow]{
			Columns: []Column[sortRow]{{Title: "Key", Less: byKey}},
			Rows:    rows,
			Sort:    &Sort{Column: 0, Desc: desc},
		}
	}
	check := func(what string, d DataTable[sortRow], less func(a, b sortRow) bool) {
		t.Helper()
		got, want := tableOrder(d), stableSorted(d.Rows, less, d.Sort.Desc)
		if !slices.Equal(got, want) {
			t.Fatalf("%s: the table's order differs from a fresh stable sort", what)
		}
	}
	plain := func(a, b sortRow) bool { return a.Key < b.Key }

	calls = 0
	check("first pass", table(false), plain)
	first := calls
	calls = 0
	check("second pass", table(false), plain)
	if limit := 2 * (n - 1); calls > limit || first <= limit {
		t.Fatalf("Less calls: %d sorting, %d on the next pass; want the second at most %d and the first above it",
			first, calls, limit)
	}

	r.Shuffle(n, func(i, j int) { rows[i], rows[j] = rows[j], rows[i] })
	check("after an in-place shuffle", table(false), plain)

	rows[17].Key = "a"   // now sorts first
	rows[400].Key = "zz" // now sorts last
	check("after an in-place edit", table(false), plain)

	// Two adjacent rows whose kept order is by key, against their indices,
	// that become equal: the stable answer is now their index order.
	rows[0], rows[1] = sortRow{ID: 0, Key: "k500"}, sortRow{ID: 1, Key: "k499"}
	check("before the tie", table(false), plain)
	rows[1].Key = "k500"
	check("after two rows became equal", table(false), plain)

	check("descending", table(true), plain)
	rows[2], rows[3] = rows[3], rows[2]
	check("descending, after an in-place swap", table(true), plain)

	// A Less whose meaning changes between passes, as a closure reading a
	// setting would.
	reversed := false
	flippable := func(a, b sortRow) bool {
		if reversed {
			return b.Key < a.Key
		}
		return a.Key < b.Key
	}
	d := table(false)
	d.Columns = []Column[sortRow]{{Title: "Key", Less: flippable}}
	check("a settable Less", d, flippable)
	reversed = true
	check("after the Less changed meaning", d, flippable)

	// Rows of pointers, whose targets change while the slice does not.
	ptrs := make([]*sortRow, n)
	for i := range ptrs {
		ptrs[i] = &sortRow{ID: i, Key: rows[i].Key}
	}
	byPtr := func(a, b *sortRow) bool { return a.Key < b.Key }
	pd := DataTable[*sortRow]{
		Columns: []Column[*sortRow]{{Title: "Key", Less: byPtr}},
		Rows:    ptrs,
		Sort:    &Sort{Column: 0},
	}
	if !slices.Equal(tableOrder(pd), stableSorted(ptrs, byPtr, false)) {
		t.Fatal("pointer rows: the first order is wrong")
	}
	ptrs[5].Key, ptrs[900].Key = "zzz", "0"
	if !slices.Equal(tableOrder(pd), stableSorted(ptrs, byPtr, false)) {
		t.Fatal("pointer rows: a change behind a pointer was answered from the kept order")
	}

	// The cache keeps no more than its size, however many tables pass.
	for i := range sortCacheSize + 4 {
		other := slices.Clone(rows[:10+i])
		tableOrder(DataTable[sortRow]{Columns: []Column[sortRow]{{Less: plain}}, Rows: other, Sort: &Sort{}})
	}
	sortCache.mu.Lock()
	held := sortCache.lru.Len()
	sortCache.mu.Unlock()
	if held > sortCacheSize {
		t.Fatalf("the cache holds %d orders, more than its size %d", held, sortCacheSize)
	}
}

// What a pass costs a 10,000-row table sorted by a string column and paged by
// 20, the shape plan P8b measured. "cold" sorts every pass, as every pass did
// before the order was kept; "warm" is a pass that changed neither the rows
// nor the sort, a page step say.
//
//	go test -run '^$' -bench DataTable10000 -benchmem ./comps
func BenchmarkDataTable10000Rows(b *testing.B) {
	r := rand.New(rand.NewPCG(1, 2))
	rows := make([]sortRow, 10000)
	for i := range rows {
		rows[i] = sortRow{ID: i, Key: fmt.Sprintf("Sermon on passage %05d", r.IntN(100000))}
	}
	d := DataTable[sortRow]{
		Columns: []Column[sortRow]{
			{Title: "Key", Text: func(s sortRow) string { return s.Key }, Weight: 2,
				Less: func(a, b sortRow) bool { return a.Key < b.Key }},
			{Title: "ID", Text: func(s sortRow) string { return itoa(s.ID) }, Width: 56},
		},
		Rows:       rows,
		Key:        func(s sortRow) string { return itoa(s.ID) },
		Sort:       &Sort{Column: 0},
		OnSort:     func(Sort) {},
		Pagination: &Pagination{PageSize: 20, OnChange: func(int) {}},
	}
	pass := func() {
		ctx := core.NewContext()
		ctx.BeginRenderPass()
		d.Render(ctx)
	}
	b.Run("cold", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			pass()
			sortCache.mu.Lock()
			sortCache.lru.Init()
			clear(sortCache.index)
			sortCache.mu.Unlock()
		}
	})
	b.Run("warm", func(b *testing.B) {
		b.ReportAllocs()
		pass()
		for b.Loop() {
			pass()
		}
	})
	b.Run("unsorted", func(b *testing.B) {
		b.ReportAllocs()
		u := d
		u.Sort = nil
		for b.Loop() {
			ctx := core.NewContext()
			ctx.BeginRenderPass()
			u.Render(ctx)
		}
	})
}
