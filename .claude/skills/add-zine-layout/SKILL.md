---
name: add-zine-layout
description: Add one zine layout (saddle-stitch, perfect-bound, mini zine and the like) as an imposed PDF export option in opendocs. Use for each layout listed in PLAN.md Phase 4.
---

# Add a zine layout

One layout per pull request, in the order `PLAN.md` gives. Everything lives in `internal/zine` plus a few lines in `cmd/opendocs`.

1. `internal/zine/order.go`: add the `Layout` constant and list it in `Layouts()`. Make `Sheets` branch on it (as it does for `PerfectBound`) and `Padded` use `l` if its padding differs. A layout that is not a two-up booklet (like `MiniZine`) is built in `Sides` from a grid of `Placement`s instead, and `sheetSize` in `impose.go` gives its sheet. Pages after the document's last are blank (0). A layout that does not use two pages per side needs `Impose` changed too (cell grid, sheet size, rotation).
2. `internal/zine/export.go`: add its label to `labels`. The format name is `pdf-<layout>`; the worker, registration and fidelity row follow from `Layouts()`.
3. `cmd/opendocs/main_live.go`: add the format name after `pdf-saddle-stitch` in the Documents group of `downloadChoices`. `cmd/opendocs/printlayout.go`: `imposeNote` MUST get one full `T(...)` string for it saying how to print and fold it (extend its `if l ==` chain).
4. Tests in `internal/zine/zine_test.go`: a table test of the sheet order (hand-checked against a folded paper model), blanks for a short last sheet, and the every-page-once check (it already loops over `Layouts()`). Add an e2e case in `e2e/e2e_zine_test.go` that exports the format.
5. Render the imposed PDF of a numbered sample with `pdftoppm -png` and look at it: orientation and page order go wrong silently.
6. Run `.claude/skills/add-zine-layout/scripts/check.sh`; it MUST pass.
7. Update `docs/formats.md` (Zine layouts table), `CHANGELOG.md` and the `PLAN.md` status row. Open a draft pull request, have a fresh subagent review it, fix every finding, merge when CI is green.

Print options (bleed, crop marks, inner margin) apply to every layout through `Arrange` in `geometry.go`, which turns a `Side` into boxes on a sheet. A new layout needs no option code, but `sheetSize` MUST say how its sheet grows or shrinks with the margin, and `spineEdge` finds the inner-margin edge from the facing page (page 2k with 2k+1), so check a layout whose facing pages are not side by side. The Import/Export preview draws from `Arrange` too (`zine.Preview`), so a new layout shows there with no UI code; look at it in the browser. Check a render with options on (`Options{BleedMM: 4, GutterMM: 10, CropMarks: true}`) as well as off.
