// verify_docximport.ts drives task #171's own Import Word Document…
// flow end to end against a real .docx file -- authgate_test.go-style
// TestDocxImportEndToEnd (editor/docximport_e2e_test.go) builds one
// with godocx's own public API (a heading and a paragraph with a bold
// run) and passes its path via DOCX_FIXTURE_PATH, since driving a real
// <input type=file> from an automated test needs a real file on disk,
// something no other verify_*.ts script here needs. Sets the fixture
// directly on #docx-import-file-input via Playwright's own
// setInputFiles -- it works on a hidden input (no actionability/
// visibility check the way click() needs), so this doesn't need to
// open the File menu first, just fire the same "change" event
// wireDocxImport listens for.
//
// The imported document's own inline Bold formatting is already
// covered natively (docximport_test.go's TestFromBytesInlineFormatting,
// model/importsnapshot_test.go's TestImportSnapshotInlineFormatting) --
// this script's own job is proving the *browser wiring* end to end
// (file picked -> import triggered -> a new document actually
// replaces the current one on screen), not re-proving formatting logic
// already covered at the native layer.
import { assert, docState, field, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const fixturePath = process.env.DOCX_FIXTURE_PATH!;
  const { browser, page, errors } = await launchEditor(port, chromiumPath, '');

  const before = await docState(page);
  assert(field(before, 'text') !== 'Imported Title\nplain bold',
    'expected the editor to start on its own ordinary default document, not already showing the fixture\'s content');

  await page.setInputFiles('#docx-import-file-input', fixturePath);
  await page.waitForFunction(
    () => (document.getElementById('doc-state')!.textContent || '').includes('Imported Title'),
    null, { timeout: 15000 },
  );

  const state = await docState(page);
  assert(field(state, 'text') === 'Imported Title\nplain bold',
    `expected the imported paragraphs' own text, got ${JSON.stringify(field(state, 'text'))}`);
  const blocks = field(state, 'blocks');
  assert(blocks === 'heading1,paragraph',
    `expected the heading and paragraph block kinds to survive import, got ${JSON.stringify(blocks)}`);

  // A real new document, not just new text in the old one -- flushSave
  // (newDocumentFromManager's own "saved immediately" shape,
  // docximport_wire.go's importDocxFile reuses) writes it to
  // LocalStorage right away.
  const stored = await page.evaluate(() =>
    Object.keys(localStorage).some(k => k.startsWith('ondesign-doc-') && (localStorage.getItem(k) || '').includes('Imported Title')));
  assert(stored, 'expected the imported document to have been saved as a real new document');

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
