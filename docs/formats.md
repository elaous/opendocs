# Formats and fidelity

## Formats

The file worker reads and writes Word (`.docx`), OpenDocument (`.odt`), PDF, RTF, EPUB and HTML.

The "Download as" menu groups what the page can export:

| Group | Formats |
| --- | --- |
| Documents | docx, odt, pdf, imposed PDFs (see Zine layouts), rtf, epub |
| Web and text | html, markdown, text |
| Data | json, proto-text, proto |
| opendocs | `.open`, the editor's own file, which carries the version history |

Markdown is also the editor's starting text; the canvas owns the text once it is edited. The text formats are covered by the `exp_textformats` end-to-end tests.

## Zine layouts

An imposed PDF is an export option, not a view: the Import/Export tab offers the document as a PDF with its pages rearranged for folded print. The file worker writes the ordinary PDF, then `internal/zine` places its pages on the sides of larger sheets.

| Format | Sheet | Print and fold |
| --- | --- | --- |
| `pdf-saddle-stitch` | Two pages side by side on every side | Print double-sided, flipped on the short edge; fold the stack in half and staple the fold. |
| `pdf-perfect-bound` | The same sheets, grouped in signatures of four sheets (16 pages); the last signature is shorter | Print double-sided, flipped on the short edge; separate every four sheets, fold each signature, stack them in order and glue the spine. |
| `pdf-mini-zine` | One landscape sheet of the document's paper size holds eight pages in two rows of four, the top row upside down; every eight pages make another sheet | Print one side only; fold the sheet in eight, unfold, cut the slit between the two centre columns, fold it lengthwise and push the ends together. |

Imposition changes the file in these ways, and the fidelity panel says so:

- The pages are not in reading order. A booklet side holds two pages side by side; a mini zine sheet is the page turned landscape.
- Blank pages are added at the end so the page count fills the last sheet (a multiple of four, or of eight for the mini zine).
- Every page is scaled to fit its cell, keeping its proportions: a cell is the first page's size in a booklet, and a quarter of the sheet's width by half its height in a mini zine, so landscape pages come out small.
- Pages are placed as they are, except for the print options below.

### Preview

Under the print options, the Import/Export tab draws the first eight sides of the imposed PDF to scale: where each page goes, which are blank, which are upside down, the trim, the bleed and the crop marks. A caption under each side lists its pages in words. It is drawn from the same plan as the export, so it follows the options as they change. The colours are schematic (the bleed is not the theme colour), and the page count is the editor's, which the exported PDF can differ from when a table of contents moves the pages. The canvas's own "Two-page spread" view is drawn by the gojiberry library and is not changed by this; it keeps showing facing pages in reading order.

### Print options

Choosing an imposed format shows three settings under its fidelity report. They are kept while the page is open and apply to every imposed export.

| Option | Range | What it does |
| --- | --- | --- |
| Bleed | 0 to 10 mm | Carries the page colour of the document's theme past the trim. White paper has no colour to carry, so the bleed then only adds paper around the block. |
| Inner margin | 0 to 30 mm | Keeps each page clear of the fold it is bound at, on the edge towards the page it faces, and shrinks the page to fit. |
| Crop marks | on or off | Hairlines outside the bleed at the four corners of the trimmed block. Folds and the mini zine's slit are not marked. |

A booklet sheet grows by the bleed and the marks (a mark is 1 mm clear of the bleed and 4 mm long). A mini zine sheet keeps the document's paper size, so its pages shrink instead.

## Fidelity

No format keeps everything the editor can hold. The Files tab (Import / Export) has a fidelity panel with two reports:

- **Export:** for the chosen format, what exporting the current document loses or changes, by feature, with a note and a count.
- **Import:** what the last imported file contained that the editor could not keep.

The reports are worked out by the file worker, so they appear a moment after they are asked for. A new export option MUST add its losses to this report.

## Tests

`e2e/e2e_fidelity_test.go`, `e2e_roundtrip_test.go`, `e2e_exporthtml_test.go` and `e2e_textformats_test.go` cover the panel, round trips and the HTML and text formats.
