# Editable table — DRAFT (deferred)

Status: **draft, not released.** Lives on `draft/editable-table`, kept off `main`.
This is a considered starting point preserved for the next consumer — not a
shipped component. Do not tag or advertise it until the trigger below is met.

## Why this is deferred

This module's `CLAUDE.md` is explicit: it is "deliberately small… not a component
framework," and components are "extracted from feature modules only when
duplication forces it." When this was drafted there was exactly **one** consumer
— the OSG character-inventory table — so the duplication that justifies extraction
did not exist yet. The OSG implementation (`inventory_ui.gohtml` + `.osg-inventory-table`
rules in its `site.css`) is the first instance; this draft is what that instance
*would* generalise into.

## The trigger to finalize

Adopt and release this when a **second** consumer needs the same inline-edit
table. The expected trigger is the **OSG campaign default-plus-override tables**
(equipment, treasure types, encounter tables): they share the exact shape — a
merged list of inherited defaults + per-campaign overrides/customs, each row
editable, an "override"/"custom" badge, an add-custom-row form, delete. When that
work starts, this draft should drop straight in.

## What the shape is

A logic-free htmx inline-edit table. The component renders **only** the table and
an optional add-row form; the *consumer* owns the swap island and returns it whole
from its mutation handlers, so consumer-specific extras (a totals/encumbrance
footer, a filter bar) recompute in the same swap.

- `editable-table.go` — `EditableTable`, `TableColumn`, `TableRow`, `TableCell`,
  `CellKind` (text/number/select/textarea/static), `SelectOption`. All data is
  display-ready (the consumer pre-formats every value and renders any Markdown);
  the component does no formatting.
- `partials/editable-table.gohtml` — the `ui/editable-table` partial. Each
  Save/Delete/Add control carries `hx-target=.Target hx-swap="outerHTML"`; row
  edits gather their inputs with `hx-include="closest tr"` (the key convention
  that lets a whole row post without nesting a `<form>` inside a `<table>`).
- `assets/css/editable-table.css` — opt-in `.app-et-*` component styles, themed
  entirely via `--app-*` tokens. **Not** added to `base.css` (which stays
  reset + tokens only); a consumer links it via `DocumentData.ExtraCSS`.
- `editable_table_test.go` — draft coverage of the editable/read/empty shapes.

## Before releasing (the remaining work)

1. **Hugo `.html` variant.** This module treats Hugo and Go html/template as
   first-class equals (parallel partials). Only the `.gohtml` exists here; the
   `.html` companion must be authored before release. (The near-term OSG
   consumers are Go-server-rendered, which is why the draft started Go-only.)
2. **Wire the CSS into the asset story.** Decide whether `editable-table.css`
   ships as an `ExtraCSS` opt-in (current assumption) or gets folded into a
   broader components bundle if more components land.
3. **Adopt in the second consumer**, deleting its bespoke table CSS, and confirm
   the API survives two real call sites (this is the point of waiting for two).
4. **Versioning + release.** Additive (new files, no token/partial-shape change),
   so a minor tag. Add a CHANGELOG entry, tag, then bump consumers' `go.mod` and
   swap their `osg-*`/bespoke classes to `.app-et-*`.

## Provenance

Shaped by `oldschoolgamers/org` → `server/internal/directory/templates/partials/inventory_ui.gohtml`
and the inventory handlers in `character_detail.go`. See that repo's
`feature/character-inventory` branch for the working first consumer.
