package ui_test

import (
	"html/template"
	"strings"
	"testing"

	ui "github.com/infodancer/ui"
)

// DRAFT coverage for the ui/editable-table partial. Proves the partial parses
// alongside the others and renders the editable + read shapes the first consumer
// (OSG inventory) needs. Expand into the full suite when the component is
// finalized for the campaign-override tables.

func editableTableTmpl(t *testing.T) *template.Template {
	t.Helper()
	tmpl, err := template.ParseFS(ui.PartialsFS(), "*.gohtml")
	if err != nil {
		t.Fatalf("ParseFS: %v", err)
	}
	return tmpl
}

func sampleTable(editable bool) ui.EditableTable {
	return ui.EditableTable{
		Target:   "#inventory",
		Editable: editable,
		AddURL:   "/items",
		AddLabel: "Add item",
		Columns: []ui.TableColumn{
			{Key: "name", Label: "Item", Kind: ui.CellText},
			{Key: "status", Label: "Status", Kind: ui.CellSelect, Options: []ui.SelectOption{
				{Value: "active", Label: "Active"}, {Value: "carried", Label: "Carried"},
			}},
			{Key: "weight", Label: "Weight", Kind: ui.CellStatic, Numeric: true, NoAdd: true},
		},
		Rows: []ui.TableRow{{
			EditURL:       "/items/1/edit",
			DeleteURL:     "/items/1/delete",
			DeleteConfirm: "Remove Torch?",
			Badge:         "custom",
			Cells: []ui.TableCell{
				{Value: "Torch"},
				{Current: "carried"},
				{Kind: ui.CellStatic, Display: template.HTML("1 lb")},
			},
		}},
	}
}

func TestEditableTable_EditableRendersControls(t *testing.T) {
	tmpl := editableTableTmpl(t)
	var b strings.Builder
	if err := tmpl.ExecuteTemplate(&b, "ui/editable-table", sampleTable(true)); err != nil {
		t.Fatalf("execute: %v", err)
	}
	out := b.String()
	for _, want := range []string{
		`class="app-editable-table"`,
		`name="name"`,
		`<select name="status"`,
		`value="carried" selected`,
		`hx-post="/items/1/edit"`,
		`hx-include="closest tr"`,
		`hx-target="#inventory"`,
		`hx-confirm="Remove Torch?"`,
		`1 lb`,     // static cell display
		`Add item`, // add form heading
	} {
		if !strings.Contains(out, want) {
			t.Errorf("editable output missing %q\n---\n%s", want, out)
		}
	}
	// A static, NoAdd column must not appear as an input in the add form.
	if strings.Contains(out, `name="weight"`) {
		t.Errorf("NoAdd column leaked into the add form:\n%s", out)
	}
}

func TestEditableTable_ReadOnlyRendersValues(t *testing.T) {
	tmpl := editableTableTmpl(t)
	var b strings.Builder
	if err := tmpl.ExecuteTemplate(&b, "ui/editable-table", sampleTable(false)); err != nil {
		t.Fatalf("execute: %v", err)
	}
	out := b.String()
	if strings.Contains(out, "<input") || strings.Contains(out, "<select") {
		t.Errorf("read-only table must not render inputs:\n%s", out)
	}
	for _, want := range []string{"Torch", "1 lb", `class="app-et-badge"`} {
		if !strings.Contains(out, want) {
			t.Errorf("read-only output missing %q\n---\n%s", want, out)
		}
	}
	// No add form when not editable.
	if strings.Contains(out, "app-et-add") {
		t.Errorf("read-only table must not render the add form:\n%s", out)
	}
}

func TestEditableTable_EmptyRows(t *testing.T) {
	tmpl := editableTableTmpl(t)
	tbl := sampleTable(true)
	tbl.Rows = nil
	tbl.Empty = "No items yet."
	var b strings.Builder
	if err := tmpl.ExecuteTemplate(&b, "ui/editable-table", tbl); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if !strings.Contains(b.String(), "No items yet.") {
		t.Errorf("empty table missing empty-state text:\n%s", b.String())
	}
}
