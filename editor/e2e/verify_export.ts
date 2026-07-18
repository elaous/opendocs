// verify_export.ts drives the toolbar's Export button end to end: a
// document with a heading, bold text, and a bullet item really
// downloads as document.md by default, and the downloaded file's own
// content is genuine Markdown -- not just that clicking the button
// didn't throw. Also switches the toolbar's own format picker to
// Text, HTML, RTF, EPUB, PDF, and DOCX and confirms each of those
// downloads comes back in its own real format (plain unformatted
// text; a standalone HTML document with a real <h1>/<strong>/<li>; an
// RTF document with a real \b heading and \bullet list item; a real
// zip archive with EPUB's own required internal files; a real
// paginated PDF; a real zip archive with DOCX's own
// word/document.xml using Word's own built-in Heading1/ListBullet
// styles) instead. See export.go's own doc comment for how the
// download itself is triggered (a momentarily-created <a download>
// element) -- EPUB's, PDF's, and DOCX's own binary bytes go through
// downloadBinaryFile rather than downloadFile, verified here by
// shelling out to `unzip` (EPUB, DOCX) or `pdftotext` (PDF, a real
// font-aware text extractor -- gopdf's subset-embedded fonts mean the
// raw PDF bytes carry opaque per-font glyph IDs, not literal ASCII,
// so a plain substring check like every other format's own assertions
// below use can't work here) on the downloaded file instead.
import * as fs from 'node:fs';
import { execFileSync } from 'node:child_process';
import { assert, clearDoc, clickCanvas, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await clickCanvas(canvas, 10, 10);
  await page.keyboard.type('# Heading\n');
  // Type the whole line and the bullet below it first, entirely
  // unformatted -- a newly typed character inherits the charFormat of
  // whatever precedes the cursor (see insert()'s own doc comment), so
  // toggling bold *before* typing more text would bleed the format
  // forward into everything typed afterward. Applying Control+b only
  // once, as the very last action before export, avoids that.
  await page.keyboard.type('some bold text\n- bullet item');
  await page.keyboard.press('ArrowUp');
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('ArrowRight'); // skip "some "
  // toggleSelectionFormatAllCursors is a no-op with no selection (see
  // its own doc comment) -- select "bold" via Shift+ArrowRight first.
  for (let i = 0; i < 4; i++) await page.keyboard.press('Shift+ArrowRight');
  await page.keyboard.press('Control+b');

  const [download] = await Promise.all([
    page.waitForEvent('download'),
    page.click('#toolbar-export'),
  ]);
  assert(download.suggestedFilename() === 'document.md',
    `suggestedFilename() = ${download.suggestedFilename()}, want document.md`);

  const path = (await download.path())!;
  const content = fs.readFileSync(path, 'utf8');
  assert(content.startsWith('# Heading\n\n'), `content does not start with the heading: ${JSON.stringify(content)}`);
  assert(content.includes('some **bold** text'), `content missing bold text: ${JSON.stringify(content)}`);
  assert(content.includes('- bullet item'), `content missing bullet item: ${JSON.stringify(content)}`);

  await page.selectOption('#toolbar-export-format', 'txt');
  const [txtDownload] = await Promise.all([
    page.waitForEvent('download'),
    page.click('#toolbar-export'),
  ]);
  assert(txtDownload.suggestedFilename() === 'document.txt',
    `suggestedFilename() = ${txtDownload.suggestedFilename()}, want document.txt`);
  const txtPath = (await txtDownload.path())!;
  const txtContent = fs.readFileSync(txtPath, 'utf8');
  assert(txtContent.startsWith('Heading\n\n'), `TXT content does not start with the plain heading: ${JSON.stringify(txtContent)}`);
  assert(txtContent.includes('some bold text'), `TXT content missing plain bold text: ${JSON.stringify(txtContent)}`);
  assert(!txtContent.includes('**'), `TXT content should have no Markdown syntax: ${JSON.stringify(txtContent)}`);
  assert(txtContent.includes('bullet item'), `TXT content missing bullet item text: ${JSON.stringify(txtContent)}`);

  await page.selectOption('#toolbar-export-format', 'html');
  const [htmlDownload] = await Promise.all([
    page.waitForEvent('download'),
    page.click('#toolbar-export'),
  ]);
  assert(htmlDownload.suggestedFilename() === 'document.html',
    `suggestedFilename() = ${htmlDownload.suggestedFilename()}, want document.html`);
  const htmlPath = (await htmlDownload.path())!;
  const htmlContent = fs.readFileSync(htmlPath, 'utf8');
  assert(htmlContent.startsWith('<!doctype html>'), `HTML content does not start with <!doctype html>: ${JSON.stringify(htmlContent)}`);
  assert(htmlContent.includes('<h1>Heading</h1>'), `HTML content missing the heading tag: ${JSON.stringify(htmlContent)}`);
  assert(htmlContent.includes('<strong>bold</strong>'), `HTML content missing the bold tag: ${JSON.stringify(htmlContent)}`);
  assert(htmlContent.includes('<li>bullet item</li>'), `HTML content missing the list item tag: ${JSON.stringify(htmlContent)}`);

  await page.selectOption('#toolbar-export-format', 'rtf');
  const [rtfDownload] = await Promise.all([
    page.waitForEvent('download'),
    page.click('#toolbar-export'),
  ]);
  assert(rtfDownload.suggestedFilename() === 'document.rtf',
    `suggestedFilename() = ${rtfDownload.suggestedFilename()}, want document.rtf`);
  const rtfPath = (await rtfDownload.path())!;
  const rtfContent = fs.readFileSync(rtfPath, 'utf8');
  assert(rtfContent.startsWith('{\\rtf1\\ansi'), `RTF content does not start with the RTF header: ${JSON.stringify(rtfContent)}`);
  assert(rtfContent.includes('\\b\\fs36 Heading'), `RTF content missing the bold heading: ${JSON.stringify(rtfContent)}`);
  assert(rtfContent.includes('{\\b bold}'), `RTF content missing the bold run: ${JSON.stringify(rtfContent)}`);
  assert(rtfContent.includes('\\bullet\\tab bullet item'), `RTF content missing the bullet list item: ${JSON.stringify(rtfContent)}`);

  await page.selectOption('#toolbar-export-format', 'epub');
  const [epubDownload] = await Promise.all([
    page.waitForEvent('download'),
    page.click('#toolbar-export'),
  ]);
  assert(epubDownload.suggestedFilename() === 'document.epub',
    `suggestedFilename() = ${epubDownload.suggestedFilename()}, want document.epub`);
  const epubPath = (await epubDownload.path())!;
  const epubListing = execFileSync('unzip', ['-l', epubPath], { encoding: 'utf8' });
  assert(epubListing.includes('mimetype'), `EPUB archive missing mimetype entry: ${epubListing}`);
  assert(epubListing.includes('META-INF/container.xml'), `EPUB archive missing container.xml: ${epubListing}`);
  assert(epubListing.includes('OEBPS/content.opf'), `EPUB archive missing content.opf: ${epubListing}`);
  assert(epubListing.includes('OEBPS/content.xhtml'), `EPUB archive missing content.xhtml: ${epubListing}`);

  const epubMimetype = execFileSync('unzip', ['-p', epubPath, 'mimetype'], { encoding: 'utf8' });
  assert(epubMimetype === 'application/epub+zip',
    `EPUB mimetype entry = ${JSON.stringify(epubMimetype)}, want "application/epub+zip"`);

  const epubContent = execFileSync('unzip', ['-p', epubPath, 'OEBPS/content.xhtml'], { encoding: 'utf8' });
  assert(epubContent.includes('<h1>Heading</h1>'), `EPUB content.xhtml missing the heading tag: ${JSON.stringify(epubContent)}`);
  assert(epubContent.includes('<strong>bold</strong>'), `EPUB content.xhtml missing the bold tag: ${JSON.stringify(epubContent)}`);
  assert(epubContent.includes('<li>bullet item</li>'), `EPUB content.xhtml missing the list item tag: ${JSON.stringify(epubContent)}`);

  await page.selectOption('#toolbar-export-format', 'pdf');
  const [pdfDownload] = await Promise.all([
    page.waitForEvent('download'),
    page.click('#toolbar-export'),
  ]);
  assert(pdfDownload.suggestedFilename() === 'document.pdf',
    `suggestedFilename() = ${pdfDownload.suggestedFilename()}, want document.pdf`);
  const pdfPath = (await pdfDownload.path())!;
  const pdfBytes = fs.readFileSync(pdfPath);
  assert(pdfBytes.subarray(0, 5).toString('latin1') === '%PDF-',
    `PDF content does not start with a %PDF- header: ${JSON.stringify(pdfBytes.subarray(0, 20).toString('latin1'))}`);
  const pdfText = execFileSync('pdftotext', ['-layout', pdfPath, '-'], { encoding: 'utf8' });
  assert(pdfText.includes('Heading'), `PDF text missing the heading: ${JSON.stringify(pdfText)}`);
  assert(pdfText.includes('• bullet item'), `PDF text missing the bullet item: ${JSON.stringify(pdfText)}`);

  await page.selectOption('#toolbar-export-format', 'docx');
  const [docxDownload] = await Promise.all([
    page.waitForEvent('download'),
    page.click('#toolbar-export'),
  ]);
  assert(docxDownload.suggestedFilename() === 'document.docx',
    `suggestedFilename() = ${docxDownload.suggestedFilename()}, want document.docx`);
  const docxPath = (await docxDownload.path())!;
  const docxListing = execFileSync('unzip', ['-l', docxPath], { encoding: 'utf8' });
  assert(docxListing.includes('word/document.xml'), `DOCX archive missing word/document.xml: ${docxListing}`);
  assert(docxListing.includes('[Content_Types].xml'), `DOCX archive missing [Content_Types].xml: ${docxListing}`);

  const docxContent = execFileSync('unzip', ['-p', docxPath, 'word/document.xml'], { encoding: 'utf8' });
  assert(docxContent.includes('w:pStyle w:val="Heading1"'), `DOCX document.xml missing the Heading1 style: ${JSON.stringify(docxContent)}`);
  assert(docxContent.includes('w:b w:val="true"'), `DOCX document.xml missing the bold run property: ${JSON.stringify(docxContent)}`);
  assert(docxContent.includes('w:pStyle w:val="ListBullet"'), `DOCX document.xml missing the ListBullet style: ${JSON.stringify(docxContent)}`);
  assert(docxContent.includes('bullet item'), `DOCX document.xml missing the bullet item text: ${JSON.stringify(docxContent)}`);

  await browser.close();
  report(errors);
})().catch(err => {
  console.error(err);
  process.exit(1);
});
