package ui

import "html/template"

// DRAFT — NOT YET RELEASED. This component is a considered starting point for
// the editable-table extraction, preserved on the draft/editable-table branch.
// It was shaped by the first consumer (the OSG character-inventory table) and is
// meant to land when the second consumer arrives — the OSG campaign
// default-plus-override tables (equipment, treasure types, encounter tables),
// which all want the same inline-edit shape. Per this module's CLAUDE.md,
// components extract "only when duplication forces it"; that duplication is the
// trigger to finalize, test, and tag this. See editable-table.md.
//
// EditableTable backs the ui/editable-table partial: an htmx inline-edit table.
// It renders the table (and an optional add-row form) only — NOT the swap
// island. The consumer owns the island element (`<section id="…">`) and returns
// that whole element from its mutation handlers, so any consumer-specific extras
// (a totals/encumbrance footer, a filter bar) recompute in the same swap. Target
// is the CSS selector of that island (e.g. "#inventory"); every Save/Delete/Add
// control carries hx-target=Target hx-swap="outerHTML".
//
// The data is display-ready: every Value/Current/Display is pre-formatted by the
// consumer (this component does no formatting and no Markdown rendering), so the
// partial stays logic-free and the consumer keeps its typed projection.
type EditableTable struct {
	// Target is the hx-target selector of the consumer's swap island,
	// e.g. "#inventory". Required when Editable.
	Target string
	// Columns define the header and, for the add form, the input per field.
	Columns []TableColumn
	// Rows are the body, each aligned to Columns by Cells index.
	Rows []TableRow
	// Editable renders inputs + row actions; false renders static cells only.
	Editable bool
	// AddURL is the POST endpoint for the add-row form; "" omits the form.
	AddURL string
	// AddLabel is the add-form heading, e.g. "Add item"; defaults to "Add row".
	AddLabel string
	// Empty is the text shown when Rows is empty; defaults to "No rows yet."
	Empty string
}

// CellKind selects how an editable cell (and its add-form input) is rendered.
type CellKind string

const (
	// CellText is a single-line text input.
	CellText CellKind = "text"
	// CellNumber is a numeric input.
	CellNumber CellKind = "number"
	// CellSelect is a dropdown over Options.
	CellSelect CellKind = "select"
	// CellArea is a one-row-growing textarea (e.g. a description/notes field).
	CellArea CellKind = "textarea"
	// CellStatic never becomes an input: the row renders Display in both read
	// and edit mode. Use it for derived/computed columns (e.g. a dual-unit
	// weight) or for a column that is shown but edited elsewhere.
	CellStatic CellKind = "static"
)

// TableColumn is one column's header plus the input shape used for that field in
// the add-row form. Per-cell Kind/Options may override these for an individual
// body cell (a row can present the same column differently).
type TableColumn struct {
	// Key is the form field name posted for this column's input.
	Key string
	// Label is the header text.
	Label string
	// Kind is the default input kind for this column (add form + body cells
	// that don't set their own Kind).
	Kind CellKind
	// Numeric right-aligns the column with tabular figures.
	Numeric bool
	// Options are the choices for a CellSelect column.
	Options []SelectOption
	// AddPlaceholder is the add-form input placeholder; "" omits it.
	AddPlaceholder string
	// NoAdd omits this column from the add form (e.g. a derived/static column).
	NoAdd bool
}

// SelectOption is one <option> for a CellSelect.
type SelectOption struct {
	Value string
	Label string
}

// TableRow is one body row. EditURL/DeleteURL are the row's POST endpoints;
// either "" omits that action. Badge is an optional pill (e.g. "custom" /
// "override"); Muted dims the row (e.g. an inherited default, or a stored-away
// inventory line).
type TableRow struct {
	EditURL       string
	DeleteURL     string
	DeleteConfirm string // hx-confirm text; "" skips the confirm
	Badge         string
	Muted         bool
	Cells         []TableCell
}

// TableCell is one body cell, aligned to its column by index. Value is the raw
// value for an input; Current is the selected value for a select; Display is the
// rendered value for read mode (and for CellStatic). Kind/Options, when set,
// override the column's for this cell.
type TableCell struct {
	Kind    CellKind
	Value   string
	Current string
	Display template.HTML
	Options []SelectOption
}

// KindOr returns the cell's Kind, falling back to the column's. Exported for
// the partial: {{ $cell.KindOr $col }}.
func (c TableCell) KindOr(col TableColumn) CellKind {
	if c.Kind != "" {
		return c.Kind
	}
	return col.Kind
}

// OptionsOr returns the cell's Options, falling back to the column's. Exported
// for the partial: {{ $cell.OptionsOr $col }}.
func (c TableCell) OptionsOr(col TableColumn) []SelectOption {
	if c.Options != nil {
		return c.Options
	}
	return col.Options
}
