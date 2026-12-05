# Formats and fidelity

## Formats

The file worker reads and writes these formats:

| Format | Import | Export |
| --- | --- | --- |
| Word (`.docx`) | Yes | Yes |
| OpenDocument (`.odt`) | Yes | Yes |
| PDF | Yes | Yes |
| RTF | Yes | Yes |
| EPUB | Yes | Yes |
| HTML | Yes | Yes |

Markdown is the editor's starting text; the canvas owns the text once it is edited.

## Fidelity

No format keeps everything the editor can hold. The Files tab (Import / Export) has a fidelity panel with two reports:

- **Export:** for the chosen format, what exporting the current document loses or changes, by feature, with a note and a count.
- **Import:** what the last imported file contained that the editor could not keep.

The reports are worked out by the file worker, so they appear a moment after they are asked for. A new export option MUST add its losses to this report.

## Tests

`e2e/e2e_fidelity_test.go`, `e2e_roundtrip_test.go`, `e2e_exporthtml_test.go` and `e2e_textformats_test.go` cover the panel, round trips and the HTML and text formats.
