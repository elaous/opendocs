// verify_layout.ts drives the OpenDocs editor through a real headless
// Chromium (via Playwright) and asserts on #doc-state -- the
// layout/pagination slice of what was once one ~2000-line verify.js:
// image insertion (float placement, contour wrap), soft line breaks,
// pagination, multi-column flow (including Design mode's
// stacked-but-linked frames, drag/resize/Explode, and Pageless view),
// page-size switching, zoom, View Margins, the Keyboard Shortcuts
// reference panel, and the Document Outline. Run via editor_test.go
// (`go test`), which starts the HTTP server and passes its port in
// PORT; see that file for how this gets invoked, skipped when
// bun/playwright/chromium aren't available, and run in parallel with
// its sibling verify_editing.ts/verify_toolbar_state.ts files.
import {
  assert, docState, field, clearDoc, clickCanvas, pickFont, resetScroll,
  hasActiveClass, refocus, launchEditor, report,
} from './testkit';

const port = process.env.PORT!;
const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM || '/opt/pw-browsers/chromium';

(async () => {
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');
  let box = (await canvas.boundingBox())!;
  let state: string;

  // --- Images: the toolbar Image button inserts the chosen file as a
  // block of its own -- a real PNG (drawn on an in-page canvas and
  // encoded by the browser itself, not hand-typed bytes), chosen
  // through the real hidden <input type=file>. ---
  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await page.keyboard.type('above');
  const pngB64 = await page.evaluate(() => {
    const c = document.createElement('canvas');
    c.width = 300; c.height = 200;
    const g = c.getContext('2d')!;
    g.fillStyle = 'rgb(200, 30, 60)';
    g.beginPath(); g.arc(150, 100, 90, 0, 7); g.fill();
    return c.toDataURL('image/png').split(',')[1]!;
  });
  await page.setInputFiles('#image-file-input', {
    name: 'circle.png', mimeType: 'image/png', buffer: Buffer.from(pngB64, 'base64'),
  });
  // FileReader + decode + insert are async: poll #doc-state for the
  // image block instead of guessing a fixed delay (which flakes under
  // a loaded test machine).
  // Checking the whole #doc-state string for "image" would false-positive
  // immediately on its own always-present imageFloat=/imageWrap= fields,
  // before the async decode+insert actually lands an image *block* --
  // wait for that specifically instead.
  await page.waitForFunction(() => {
    const m = document.getElementById('doc-state')!.textContent!.match(/ blocks=([^ ]+)/);
    return !!m && m[1]!.split(',').includes('image');
  }, null, { timeout: 5000 });
  state = await docState(page);
  assert(field(state, 'blocks') === 'paragraph,image,paragraph', 'inserting an image split the line around an image block, got blocks=' + field(state, 'blocks'));

  // --- Clicking the image itself selects it and enables the Float/
  // Wrap toolbar pickers (updateToolbarState) -- right after insert,
  // the cursor sits on the trailing paragraph (buffer position 7 in
  // "above\n\n"), not the image itself (position 6, its own genuinely
  // zero-width logical line -- LogicalLines' own [Start,End) span for
  // a BlockImage line always has Start == End, no placeholder rune in
  // the buffer at all), so both pickers start disabled. ---
  assert(await page.locator('#toolbar-float').isDisabled(), 'Float should start disabled -- the cursor is on the paragraph after the image, not the image itself');
  assert(await page.locator('#toolbar-wrap').isDisabled(), 'Wrap should start disabled for the same reason');
  // Find the image's own on-canvas position by moving onto it with the
  // keyboard first (ArrowLeft from the trailing paragraph lands
  // exactly on the image's own zero-width line), then reading
  // cursorX/cursorY back off #doc-state -- more robust than guessing a
  // pixel offset into the image's own row by hand.
  await page.keyboard.press('ArrowLeft');
  state = await docState(page);
  assert(field(state, 'cursor') === '6', 'ArrowLeft from the trailing paragraph should land on the image\'s own line, got cursor=' + field(state, 'cursor'));
  assert(!(await page.locator('#toolbar-float').isDisabled()), 'moving onto the image with the keyboard should enable the Float picker too, not just a click');
  const imgX = Number(field(state, 'cursorX'));
  const imgY = Number(field(state, 'cursorY'));
  await clickCanvas(canvas, 10, 10); // back onto "above", off the image
  assert(await page.locator('#toolbar-float').isDisabled(), 'moving off the image should disable Float again');
  assert(await page.locator('#toolbar-wrap').isDisabled(), 'moving off the image should disable Wrap again');
  await clickCanvas(canvas, imgX + 10, imgY); // click squarely within the image's own row
  state = await docState(page);
  assert(field(state, 'cursor') === '6', 'clicking within the image\'s own row should place the cursor on it, got cursor=' + field(state, 'cursor'));
  assert(!(await page.locator('#toolbar-float').isDisabled()), 'clicking the image should enable the Float picker');
  assert(!(await page.locator('#toolbar-wrap').isDisabled()), 'clicking the image should enable the Wrap picker');
  assert((await page.locator('#toolbar-float').inputValue()) === 'none', 'Float should reflect the clicked image\'s own current value, got ' + await page.locator('#toolbar-float').inputValue());
  assert((await page.locator('#toolbar-wrap').inputValue()) === 'box', 'Wrap should reflect the clicked image\'s own current value, got ' + await page.locator('#toolbar-wrap').inputValue());

  // The image row is 200px tall (natural size fits the 624px column),
  // so the paragraph after it sits at baseline 96 + 200 + 22 = 318 --
  // clicking there lands on that trailing paragraph, proving the row
  // really got the image's height, and typing continues below the
  // image.
  await clickCanvas(canvas, 100, 318);
  await page.keyboard.type('below');
  state = await docState(page);
  assert(field(state, 'text') === 'above\n\nbelow', 'typing after clicking under the image landed on the trailing paragraph, got: ' + JSON.stringify(field(state, 'text')));
  assert(field(state, 'blocks') === 'paragraph,image,paragraph', 'the image block survived the typing, got blocks=' + field(state, 'blocks'));

  // --- Task #159: a tall image landing as the very first row of a
  // fresh frame/page (InsertImage converts an empty first paragraph in
  // place -- model/images_test.go's own
  // TestInsertImageConvertsAnEmptyParagraphInPlace -- so a brand new,
  // empty document's own image insert is exactly that scenario) used
  // to compute its own baseline as the frame's bare top edge
  // (frames[frameIdx].Y), which -- since RowBoxTop's box extends
  // *upward* from a row's baseline by its own height -- pushed a row
  // taller than roughly a margin's worth of height off-canvas above
  // the frame entirely. model.FrameTopBaseline fixes this by shifting
  // the landing baseline down by (rowHeight - LineHeight) whenever
  // rowHeight exceeds LineHeight, capping the image's own overhang
  // above the margin at the same small amount an ordinary text row
  // already has -- leaving an ordinary (rowHeight == LineHeight)
  // document's own layout completely unchanged, only correcting the
  // oversized-row case. Proven here not by a hand-computed click
  // position (fragile against any future constant change) but by
  // reading cursorY straight off #doc-state: InsertImage leaves the
  // cursor on the fresh empty paragraph right after the image (same
  // native-test precedent above), so under the corrected math its own
  // baseline is exactly marginTop + imageRowHeight (the +LineHeight/
  // -LineHeight from the image's own shifted baseline and the
  // paragraph's own row height cancel out) -- had the bug still been
  // present, that same paragraph would have landed at only
  // marginTop + LineHeight, hundreds of pixels too high, overlapping
  // the (mostly off-canvas) image entirely instead of sitting flush
  // below it. ---
  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  const tallPngB64 = await page.evaluate(() => {
    const c = document.createElement('canvas');
    c.width = 300; c.height = 500;
    const g = c.getContext('2d')!;
    g.fillStyle = 'rgb(30, 120, 200)';
    g.fillRect(0, 0, 300, 500);
    return c.toDataURL('image/png').split(',')[1]!;
  });
  await page.setInputFiles('#image-file-input', {
    name: 'tall.png', mimeType: 'image/png', buffer: Buffer.from(tallPngB64, 'base64'),
  });
  await page.waitForFunction(() => {
    const m = document.getElementById('doc-state')!.textContent!.match(/ blocks=([^ ]+)/);
    return !!m && m[1]!.split(',').includes('image');
  }, null, { timeout: 5000 });
  state = await docState(page);
  assert(field(state, 'blocks') === 'image,paragraph', 'inserting into an empty document should convert its own paragraph in place, got blocks=' + field(state, 'blocks'));
  const marginTop = 96;
  const imageRowHeight = 500; // 300x500 fits well within the column width, so it keeps its natural (unscaled) height
  const wantCursorY = marginTop + imageRowHeight; // the +LineHeight/-LineHeight from the image's own shifted baseline and the trailing paragraph's own row height cancel out
  assert(field(state, 'cursorY') === String(wantCursorY),
    `the paragraph after a ${imageRowHeight}px-tall first-row image should land at marginTop+imageRowHeight = ${wantCursorY}, got cursorY=${field(state, 'cursorY')} (a much smaller value close to marginTop+LineHeight means the image's own row landed at the frame's bare top edge again -- task #159's bug)`);

  // --- Images: paste (Ctrl/Cmd+V with an image on the clipboard) and
  // drag-drop onto the canvas both insert through insertImageFile, the
  // same path the toolbar's own file picker uses -- exercised here via
  // a synthetic ClipboardEvent/DragEvent carrying a real File, since
  // Playwright has no native paste/drop API of its own. ---
  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await page.keyboard.type('pasted');
  const pngB64b = await page.evaluate(() => {
    const c = document.createElement('canvas');
    c.width = 40; c.height = 30;
    const g = c.getContext('2d')!;
    g.fillStyle = 'rgb(30, 120, 200)';
    g.fillRect(0, 0, 40, 30);
    return c.toDataURL('image/png').split(',')[1]!;
  });
  const pasteDefaultPrevented = await page.evaluate(async (b64) => {
    const bytes = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
    const file = new File([bytes], 'pasted.png', { type: 'image/png' });
    const dt = new DataTransfer();
    dt.items.add(file);
    const hidden = document.getElementById('editor-hidden-input')!;
    const evt = new ClipboardEvent('paste', { clipboardData: dt, bubbles: true, cancelable: true });
    hidden.dispatchEvent(evt);
    return evt.defaultPrevented;
  }, pngB64b);
  assert(pasteDefaultPrevented === true, 'pasting an image clipboard item calls preventDefault so the browser does not also insert it as text');
  // Checking the whole #doc-state string for "image" would false-positive
  // immediately on its own always-present imageFloat=/imageWrap= fields,
  // before the async decode+insert actually lands an image *block* --
  // wait for that specifically instead.
  await page.waitForFunction(() => {
    const m = document.getElementById('doc-state')!.textContent!.match(/ blocks=([^ ]+)/);
    return !!m && m[1]!.split(',').includes('image');
  }, null, { timeout: 5000 });
  state = await docState(page);
  assert(field(state, 'blocks') === 'paragraph,image,paragraph', 'pasting an image split the line around an image block, got blocks=' + field(state, 'blocks'));
  assert(field(state, 'text') === 'pasted\n\n', 'the pasted image did not also insert its own bytes/filename as text, got: ' + JSON.stringify(field(state, 'text')));

  // A text-only paste (no image item on the clipboard) is untouched --
  // preventDefault only runs once an image item is actually found, so
  // ordinary paste still reaches the existing "input"-event path this
  // synthetic ClipboardEvent doesn't otherwise trigger a real browser
  // insert for; checking defaultPrevented stayed false is as far as a
  // synthetic event can verify that without a real OS clipboard.
  const textPasteDefaultPrevented = await page.evaluate(() => {
    const dt = new DataTransfer();
    dt.setData('text/plain', 'irrelevant');
    const hidden = document.getElementById('editor-hidden-input')!;
    const evt = new ClipboardEvent('paste', { clipboardData: dt, bubbles: true, cancelable: true });
    hidden.dispatchEvent(evt);
    return evt.defaultPrevented;
  });
  assert(textPasteDefaultPrevented === false, 'a text-only paste is left alone (not preventDefault-ed) so the browser\'s own paste-into-input still happens');

  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await page.keyboard.type('dropped');
  const dropDefaultPrevented = await page.evaluate(async ({ b64, x, y }) => {
    const bytes = Uint8Array.from(atob(b64), (c) => c.charCodeAt(0));
    const file = new File([bytes], 'dropped.png', { type: 'image/png' });
    const dt = new DataTransfer();
    dt.items.add(file);
    const canvasEl = document.getElementById('editor-canvas')!;
    const opts: DragEventInit = { clientX: x, clientY: y, bubbles: true, cancelable: true, dataTransfer: dt };
    canvasEl.dispatchEvent(new DragEvent('dragover', opts));
    const dropEvt = new DragEvent('drop', opts);
    canvasEl.dispatchEvent(dropEvt);
    return dropEvt.defaultPrevented;
  }, { b64: pngB64b, x: box.x + 100, y: box.y + 20 });
  assert(dropDefaultPrevented === true, 'dropping an image file calls preventDefault on the drop event');
  // Checking the whole #doc-state string for "image" would false-positive
  // immediately on its own always-present imageFloat=/imageWrap= fields,
  // before the async decode+insert actually lands an image *block* --
  // wait for that specifically instead.
  await page.waitForFunction(() => {
    const m = document.getElementById('doc-state')!.textContent!.match(/ blocks=([^ ]+)/);
    return !!m && m[1]!.split(',').includes('image');
  }, null, { timeout: 5000 });
  state = await docState(page);
  assert(field(state, 'blocks')!.split(',').includes('image'), 'dropping an image inserted an image block, got blocks=' + field(state, 'blocks'));
  assert(field(state, 'text')!.includes('dropped'), 'the dropped image did not clobber the existing text, got: ' + JSON.stringify(field(state, 'text')));

  // --- Images: float + wrap. Center-floating the image takes it out
  // of the linear row flow and the surrounding text wraps BOTH sides
  // of its bounding box (see layout.go's exclusions/rowIntervals). ---
  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  for (let i = 1; i <= 20; i++) {
    if (i > 1) await page.keyboard.press('Enter');
    await page.keyboard.type(`Line ${i}: the quick brown fox jumps over the lazy dog again and again.`);
  }
  await resetScroll(page, canvas);
  await clickCanvas(canvas, 10, 140); // start of "Line 3"'s row
  await page.setInputFiles('#image-file-input', {
    name: 'circle.png', mimeType: 'image/png', buffer: Buffer.from(pngB64, 'base64'),
  });
  // Checking the whole #doc-state string for "image" would false-positive
  // immediately on its own always-present imageFloat=/imageWrap= fields,
  // before the async decode+insert actually lands an image *block* --
  // wait for that specifically instead.
  await page.waitForFunction(() => {
    const m = document.getElementById('doc-state')!.textContent!.match(/ blocks=([^ ]+)/);
    return !!m && m[1]!.split(',').includes('image');
  }, null, { timeout: 5000 });
  state = await docState(page);
  assert(field(state, 'blocks')!.split(',').includes('image'), 'inserted the image mid-document, got blocks=' + field(state, 'blocks'));

  // While in flow, the image row occupies the band under Line 3's
  // split point -- click near its bottom to put the cursor on the
  // image line, then float it to the center. Inserting the image
  // auto-scrolled to follow the cursor (scrollToCursor) by however
  // much the canvas's own height happens to leave the cursor's row
  // outside [0, viewportH) -- not necessarily 0 -- so this click's
  // hand-computed Y needs scrollY reset back to a known baseline
  // first, same as resetScroll's own doc comment already requires for
  // any hand-computed canvas-local Y.
  await resetScroll(page, canvas);
  await clickCanvas(canvas, 200, 330);
  state = await docState(page);
  assert(field(state, 'imageFloat') === 'none', 'the freshly inserted image starts in flow, got imageFloat=' + field(state, 'imageFloat'));
  await page.selectOption('#toolbar-float', 'center');
  state = await docState(page);
  assert(field(state, 'imageFloat') === 'center', 'the Float picker set center on the image, got imageFloat=' + field(state, 'imageFloat'));

  // With the float in place, the image's old Y band belongs to wrapped
  // text: clicking well inside the right-side span at that height must
  // land on ordinary paragraph text (a cursor position past the image
  // line's own '\n' at ~141), not on the image or its anchor line.
  await clickCanvas(canvas, 600, 200);
  state = await docState(page);
  const wrappedCursor = parseInt(field(state, 'cursor')!, 10);
  assert(wrappedCursor > 150, 'clicking beside the centered float landed in wrapped text (cursor=' + wrappedCursor + ' > 150), not on the image line');
  assert(field(state, 'imageFloat') === 'none', "the wrapped text's own line reports no float, got imageFloat=" + field(state, 'imageFloat'));

  // --- Images: contour wrap. The 300x200 PNG's circle (r=90 around
  // 150,100) leaves its bounding box's corners transparent; switching
  // the wrap from Box to Contour lets text flow into those corners.
  // The centered box spans x 258..558 with its top band around y
  // 168-190, where the circle's opaque pixels only span ~338..478 --
  // so a click at (300, 184) sits inside the box but outside the
  // circle. ---
  await clickCanvas(canvas, 300, 184);
  state = await docState(page);
  const boxCursorX = parseInt(field(state, 'cursorX')!, 10);
  assert(boxCursorX < 265, 'box wrap keeps text out of the whole bounding box: the click snapped left of it, got cursorX=' + boxCursorX);

  await clickCanvas(canvas, 260, 162); // the float's own anchor point (its line)
  state = await docState(page);
  assert(field(state, 'imageFloat') === 'center' && field(state, 'imageWrap') === 'box', 'selected the floating image (imageFloat=' + field(state, 'imageFloat') + ' imageWrap=' + field(state, 'imageWrap') + ')');
  await page.selectOption('#toolbar-wrap', 'contour');
  state = await docState(page);
  assert(field(state, 'imageWrap') === 'contour', 'the Wrap picker switched the image to contour wrap, got imageWrap=' + field(state, 'imageWrap'));

  await clickCanvas(canvas, 300, 184);
  state = await docState(page);
  const contourCursorX = parseInt(field(state, 'cursorX')!, 10);
  assert(contourCursorX > 280, 'contour wrap lets text into the transparent corner beside the circle, got cursorX=' + contourCursorX);

  // --- Strip image metadata (task #130): with the opt-in Settings
  // checkbox on, insertImageFile takes a slower ReadAsArrayBuffer ->
  // model.StripImageMetadata -> re-encode-to-base64 path instead of
  // the direct ReadAsDataURL one -- this only proves that alternate
  // path still produces a real, browser-decodable image end to end;
  // model/imagemeta_test.go's own native tests already cover
  // StripImageMetadata/ParseImageMetadata's actual byte-level EXIF/
  // XMP correctness (constructing synthetic JPEGs by hand, which a
  // real browser-generated one here doesn't need to bother with). ---
  await page.click('#toolbar-settings');
  await page.check('#settings-strip-image-metadata');
  await page.click('#settings-save');
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  const jpegB64 = await page.evaluate(() => {
    const c = document.createElement('canvas');
    c.width = 150; c.height = 100;
    const g = c.getContext('2d')!;
    g.fillStyle = 'rgb(30, 120, 200)';
    g.fillRect(0, 0, 150, 100);
    return c.toDataURL('image/jpeg', 0.9).split(',')[1]!;
  });
  await page.setInputFiles('#image-file-input', {
    name: 'strip-test.jpg', mimeType: 'image/jpeg', buffer: Buffer.from(jpegB64, 'base64'),
  });
  await page.waitForFunction(() => {
    const m = document.getElementById('doc-state')!.textContent!.match(/ blocks=([^ ]+)/);
    return !!m && m[1]!.split(',').includes('image');
  }, null, { timeout: 5000 });
  state = await docState(page);
  assert(field(state, 'blocks').split(',').includes('image'), 'a JPEG inserted via the strip-metadata path should still land as a real image block, got blocks=' + field(state, 'blocks'));

  // Reset for cleanliness, matching the rest of this suite's own
  // "leave settings as found" convention.
  await page.click('#toolbar-settings');
  await page.uncheck('#settings-strip-image-metadata');
  await page.click('#settings-save');

  // --- Shift+Enter: a soft line break wraps visually without starting
  // a new block, unlike a plain Enter ---
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('first');
  await page.keyboard.press('Shift+Enter');
  await page.keyboard.type('second');
  state = await docState(page);
  assert(field(state, 'blocks') === 'paragraph', 'Shift+Enter stayed within a single block, got blocks=' + field(state, 'blocks'));
  const softBreakText = field(state, 'text')!;
  const wantCodes = Array.from('first').map(c => c.charCodeAt(0))
    .concat([0x2028])
    .concat(Array.from('second').map(c => c.charCodeAt(0)));
  const gotCodes = Array.from(softBreakText).map(c => c.charCodeAt(0));
  assert(JSON.stringify(gotCodes) === JSON.stringify(wantCodes), 'Shift+Enter inserted a soft break (U+2028) between "first" and "second", got char codes: ' + JSON.stringify(gotCodes));

  // --- Pagination: a short document is one page; typing enough to
  // overflow the first page's content area flows onto a second ---
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('short document');
  state = await docState(page);
  assert(field(state, 'pages') === '1', 'a short document fits on a single page, got pages=' + field(state, 'pages'));

  // One short line per Enter -- plenty to overflow a page by row count
  // alone, and far fewer total keystrokes than repeating long lines.
  for (let i = 0; i < 45 && field(state, 'pages') === '1'; i++) {
    await page.keyboard.press('Enter');
    await page.keyboard.type('x');
    state = await docState(page);
  }
  assert(field(state, 'pages') === '2', 'typing enough content overflowed onto a second page, got pages=' + field(state, 'pages'));
  assert(field(state, 'text')!.endsWith('x'), 'text survived the page overflow intact');

  // --- Columns: ColumnCount is a per-block marker (see blocks.go),
  // not a document-wide setting. With no selection, the toolbar
  // Columns:N buttons write an open-ended marker on the cursor's own
  // block -- becoming the new default for every following block --
  // and "columns=" in #doc-state reports the effective count *at the
  // cursor*, not a single global value. ---
  await clearDoc(page, box);
  await page.click('#toolbar-columns-2');
  state = await docState(page);
  assert(field(state, 'columns') === '2', 'toolbar Columns:2 button set columns=2 at the cursor, got columns=' + field(state, 'columns'));

  await page.mouse.click(box.x + 10, box.y + 10);
  // The single-column pagination test above overflowed to page 2 within
  // 45 short lines; with 2 columns the same content should still fit on
  // page 1, since a page now holds two columns' worth of rows -- the
  // open-ended marker set above with no selection applies to every one
  // of these newly-typed blocks too, not just the block it was set on.
  for (let i = 0; i < 45; i++) {
    await page.keyboard.press('Enter');
    await page.keyboard.type('x');
  }
  state = await docState(page);
  assert(field(state, 'pages') === '1', '45 short lines that overflowed a single column now fit on page 1 split across 2 columns, got pages=' + field(state, 'pages'));

  // --- Columns: a click resolves to the column it visually falls
  // within, not just the nearest Y across the whole page (two columns
  // share the same Y range, so this only works if hitTest breaks that
  // tie by X distance -- see layoutmodel.go's hitTest doc comment). ---
  await resetScroll(page, canvas);
  await clickCanvas(canvas, 10, 20); // near the top of column 0
  state = await docState(page);
  assert(field(state, 'cursorCol') === '0', 'clicking near the top-left of the page landed in column 0, got cursorCol=' + field(state, 'cursorCol'));

  await clickCanvas(canvas, 400, 20); // past the column-0/1 boundary, near the top of column 1
  state = await docState(page);
  assert(field(state, 'cursorCol') === '1', 'clicking past the column boundary landed in column 1, got cursorCol=' + field(state, 'cursorCol'));

  // --- Task #136: Column Spacing. ColumnGap is a per-block marker on
  // the exact same "0 means inherit" footing as ColumnCount (see
  // BlockMeta.ColumnGap), so the toolbar's own picker mirrors
  // Columns:N's behavior -- "columnGap=" in #doc-state reports the
  // effective gap *at the cursor*, defaulting to 24 (defaultColumnGap)
  // until the picker is ever touched. ---
  assert(field(state, 'columnGap') === '24', 'a document that has never touched the Column Spacing picker reports the 24px default, got columnGap=' + field(state, 'columnGap'));
  await page.selectOption('#toolbar-columngap', '48');
  state = await docState(page);
  assert(field(state, 'columnGap') === '48', 'the Column Spacing picker set columnGap=48 at the cursor, got columnGap=' + field(state, 'columnGap'));

  // --- Task #136: asymmetric "2+1"/"1+2" column widths. ColumnWidths
  // is a per-block weight-ratio list on the same "nil means inherit/
  // even split" footing as ColumnCount/ColumnGap -- "columnWidths=" in
  // #doc-state reports the effective list *at the cursor*, empty for
  // an even split. ---
  await page.click('#toolbar-columns-2-1');
  state = await docState(page);
  assert(field(state, 'columns') === '2', 'the "2+1" button set columns=2, got columns=' + field(state, 'columns'));
  assert(field(state, 'columnWidths') === '2,1', 'the "2+1" button set columnWidths=2,1, got columnWidths=' + field(state, 'columnWidths'));

  await page.click('#toolbar-columns-1-2');
  state = await docState(page);
  assert(field(state, 'columnWidths') === '1,2', 'the "1+2" button set columnWidths=1,2, got columnWidths=' + field(state, 'columnWidths'));

  // Picking a plain N-column layout clears any asymmetric override on
  // that same block (BlockMeta.ColumnWidths' own doc comment) rather
  // than leaving a stale weight list behind it.
  await page.click('#toolbar-columns-3');
  state = await docState(page);
  assert(field(state, 'columns') === '3', 'toolbar Columns:3 applied on top of the "1+2" region, got columns=' + field(state, 'columns'));
  assert(field(state, 'columnWidths') === '', 'toolbar Columns:3 cleared the prior asymmetric override, got columnWidths=' + field(state, 'columnWidths'));

  // --- Columns: applying a column-count change to a selection bounds
  // it to just the selected blocks -- a marker restoring the prior
  // value is written to the block right after the selection, so
  // "half a page in two columns, the rest in one" is possible instead
  // of the change leaking into the rest of the document. Rows sit at
  // Y = topMargin + rowIndex*lineHeight = 96, 118, 140 for three plain
  // paragraph rows, so clicking those exact Y's (rather than
  // navigating there with arrow keys, which depends on focus surviving
  // the toolbar button click in between) lands on each one directly. ---
  await clearDoc(page, box);
  await page.keyboard.type('one');
  await page.keyboard.press('Enter');
  await page.keyboard.type('two');
  await page.keyboard.press('Enter');
  await page.keyboard.type('three');
  state = await docState(page);
  assert(field(state, 'blocks') === 'paragraph,paragraph,paragraph', 'set up three one-line paragraphs, got blocks=' + field(state, 'blocks'));

  await resetScroll(page, canvas);
  await clickCanvas(canvas, 10, 118); // "two"'s row
  await page.keyboard.press('Home');
  await page.keyboard.press('Shift+End');
  await page.click('#toolbar-columns-3');
  state = await docState(page);
  assert(field(state, 'columns') === '3', 'toolbar Columns:3 applied to the selected middle block ("two"), got columns=' + field(state, 'columns'));

  // OnMouseDown re-focuses the hidden input itself, so no explicit
  // refocus click is needed after the toolbar button click above.
  await clickCanvas(canvas, 10, 140); // "three"'s row, right after the bounded selection
  state = await docState(page);
  assert(field(state, 'columns') === '1', 'the block after the selection reverted to the prior value (1) instead of the change leaking past it, got columns=' + field(state, 'columns'));

  await clickCanvas(canvas, 10, 96); // "one"'s row, before the selection
  state = await docState(page);
  assert(field(state, 'columns') === '1', 'the block before the selection was never touched, got columns=' + field(state, 'columns'));

  // --- Columns: a region that starts partway down a page keeps its
  // *later* columns below the region's own top row (see layout.go's
  // regionTop/clampFrameChainTop). Regression: a two-column region
  // following full-width one-column lines used to lay its second
  // column's text at the page's very top, straight over those
  // full-width lines. Long intro lines matter here: they reach well
  // into column 1's x-band, so the overlap (or its absence) is
  // observable through which block a click up there resolves to. ---
  await clearDoc(page, box);
  for (let i = 1; i <= 24; i++) {
    if (i > 1) await page.keyboard.press('Enter');
    await page.keyboard.type(`Line ${i}: the quick brown fox jumps over the lazy dog again and again.`);
  }
  // Rows sit at Y = 96 + rowIndex*22 while everything is still one
  // column; "Line 8"'s row is at 96 + 7*22 = 250. Click it, then set
  // an open-ended 2-column marker there: blocks 0-6 stay full-width,
  // the 2-column region runs from block 7 on, still on page 1.
  await resetScroll(page, canvas);
  await clickCanvas(canvas, 10, 250);
  await page.click('#toolbar-columns-2');
  state = await docState(page);
  assert(field(state, 'columns') === '2', 'set up a 2-column region starting at "Line 8", got columns=' + field(state, 'columns'));

  // Click deep inside column 1's x-band at the page's top, where the
  // full-width intro lines are. With the clip in place, column 1 has
  // no characters up there, so the click resolves to the nearest
  // intro line (a 1-column block); before the fix, column 1's own
  // text sat at that exact spot and would win the hit-test instead.
  await clickCanvas(canvas, 620, 118);
  state = await docState(page);
  assert(field(state, 'cursorCol') === '0', "clicking column 1's band above the region top resolved to the full-width intro (cursorCol=0), got cursorCol=" + field(state, 'cursorCol'));
  assert(field(state, 'columns') === '1', "the block that click landed in is one of the 1-column intro lines, got columns=" + field(state, 'columns'));

  // And at the region's top itself, column 1 does hold the region's
  // own overflow content (the last line's wrapped tail lands there,
  // starting exactly at the region top row, Y=250) -- the clip must
  // start the column at the region top, not remove it altogether.
  await clickCanvas(canvas, 500, 250);
  state = await docState(page);
  assert(field(state, 'cursorCol') === '1', "clicking column 1 below the region top landed in the region's second column, got cursorCol=" + field(state, 'cursorCol'));
  assert(field(state, 'columns') === '2', 'that block is part of the 2-column region, got columns=' + field(state, 'columns'));

  // --- Columns: ArrowUp at the very top of the document clamps in
  // place rather than jumping into a different column just because
  // Line keeps increasing across the whole document regardless of
  // column (see moveVertical's doc comment in main.gox). A handful of
  // lines is enough for this -- unlike the earlier tests, this one
  // only needs a cursor sitting at document position 0, not an actual
  // column-1 overflow -- and keeps the whole document within the
  // viewport, so there's no auto-scroll to account for. ---
  await clearDoc(page, box);
  await page.click('#toolbar-columns-2');
  await page.mouse.click(box.x + 10, box.y + 10);
  for (let i = 0; i < 4; i++) {
    await page.keyboard.press('Enter');
    await page.keyboard.type('x');
  }
  await resetScroll(page, canvas);
  await clickCanvas(canvas, 10, 20); // top of column 0, the very first character
  state = await docState(page);
  assert(field(state, 'cursor') === '0', 'clicking the very first character moved the cursor to the start, got cursor=' + field(state, 'cursor'));
  assert(field(state, 'cursorCol') === '0', 'the very start of the document is in column 0, got cursorCol=' + field(state, 'cursorCol'));
  await page.keyboard.press('ArrowUp');
  state = await docState(page);
  assert(field(state, 'cursor') === '0', 'ArrowUp at the very top of column 0 stayed in place rather than jumping to column 1, got cursor=' + field(state, 'cursor'));
  assert(field(state, 'cursorCol') === '0', 'ArrowUp at the top clamped within column 0, got cursorCol=' + field(state, 'cursorCol'));

  // --- Task #136: Column Break (Ctrl/Cmd+Shift+Enter) forces an
  // unconditional jump to the next column, unlike a plain Enter/
  // Shift+Enter which only wrap within whatever room is left. Still
  // in the 2-column document set up just above (columns=2, cursor at
  // the very start, column 0). ---
  await clickCanvas(canvas, 10, 20); // top of column 0, the very first character
  state = await docState(page);
  assert(field(state, 'cursorCol') === '0', 'set up back at the very start, in column 0, got cursorCol=' + field(state, 'cursorCol'));
  await page.keyboard.press('Control+Shift+Enter');
  state = await docState(page);
  assert(field(state, 'cursorCol') === '1', 'Ctrl+Shift+Enter jumped the cursor from column 0 straight to column 1, got cursorCol=' + field(state, 'cursorCol'));
  assert(field(state, 'blocks') === 'paragraph,paragraph,paragraph,paragraph,paragraph', 'a column break stays within the same paragraph block (no new block), got blocks=' + field(state, 'blocks'));

  // A column break in a single-column region has no next column to
  // jump to, so it falls back to the next page instead.
  await clearDoc(page, box);
  await page.keyboard.type('single column');
  state = await docState(page);
  assert(field(state, 'pages') === '1', 'starting content fits on page 1, got pages=' + field(state, 'pages'));
  await page.keyboard.press('Control+Shift+Enter');
  state = await docState(page);
  assert(field(state, 'pages') === '2', 'a column break with no further column falls back to the next page, got pages=' + field(state, 'pages'));
  assert(field(state, 'cursorPage') === '1', "the cursor followed the break onto the new page (0-indexed), got cursorPage=" + field(state, 'cursorPage'));

  // --- Page size: the toolbar picker switches the document's page
  // dimensions (Letter/A4/Custom), a per-document choice. Verified
  // here, before Design mode (below) ever sets an explicit frame
  // override for column 0 -- once that happens, frameW reflects the
  // override's own fixed pixels rather than page geometry, by design
  // (an explicit override wins over the computed default). ---
  await clearDoc(page, box);
  state = await docState(page);
  assert(field(state, 'pageSize') === 'letter', 'a document starts on the default Letter page size, got pageSize=' + field(state, 'pageSize'));
  assert(field(state, 'frameW') === '624', 'Letter default frame width is 816 - 96 - 96 = 624, got frameW=' + field(state, 'frameW'));

  await page.selectOption('#toolbar-pagesize', 'a4');
  state = await docState(page);
  assert(field(state, 'pageSize') === 'a4', 'the Page Size picker switched to A4, got pageSize=' + field(state, 'pageSize'));
  assert(field(state, 'frameW') === '602', "A4's default frame width is 794 - 96 - 96 = 602, got frameW=" + field(state, 'frameW'));

  // Custom: window.Prompt fires twice in sequence (width, then
  // height); a persistent listener answers each in turn, then is
  // removed so it can't also swallow a later, unrelated dialog (the
  // Design mode Explode tool's own prompt, further down this file).
  let promptCount = 0;
  const pageSizeDialogHandler = async (d: import('playwright').Dialog) => {
    await d.accept(promptCount++ === 0 ? '4' : '6'); // 4in x 6in = 384x576px
  };
  page.on('dialog', pageSizeDialogHandler);
  await page.selectOption('#toolbar-pagesize', 'custom');
  await page.waitForTimeout(200);
  page.off('dialog', pageSizeDialogHandler);
  state = await docState(page);
  assert(field(state, 'pageSize') === 'custom', 'the Page Size picker accepted a custom size, got pageSize=' + field(state, 'pageSize'));
  assert(field(state, 'frameW') === '192', '4in (384px) custom page minus 2x96px margins is 192, got frameW=' + field(state, 'frameW'));

  await page.selectOption('#toolbar-pagesize', 'letter');
  state = await docState(page);
  assert(field(state, 'pageSize') === 'letter', 'the Page Size picker switched back to Letter, got pageSize=' + field(state, 'pageSize'));
  assert(field(state, 'frameW') === '624', 'switching back to Letter restored the default frame width, got frameW=' + field(state, 'frameW'));

  // --- Zoom: 100% (default)/50% are fixed factors; Fit Width/Fit
  // Height recompute a factor of their own against available space.
  // canvasLocal's own division by zoom (verified below via a hit-test
  // at a scaled position) is what keeps every existing pixel-based
  // interaction in this file working unchanged at any zoom, the same
  // way CSS-centering the canvas element itself needed no internal
  // offset (see resizeCanvas's doc comment). ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('zoom test');
  await page.keyboard.press('Home');
  state = await docState(page);
  assert(field(state, 'zoom') === '1', 'a document starts at 100% zoom, got zoom=' + field(state, 'zoom'));
  // boundingBox() reports the canvas's *border-inclusive* box (a 1px
  // solid border each side, see #editor-canvas's own CSS) -- every
  // width/height compared below against a page-dimension-derived
  // expectation adds this back.
  const canvasBorderPx = 2;
  let canvasBox = (await canvas.boundingBox())!;
  assert(Math.round(canvasBox.width) === 816 + canvasBorderPx, 'at 100% zoom the canvas is exactly page-width (816px) plus its border, got width=' + Math.round(canvasBox.width));

  // Clicking well past the end of the one-line ("zoom test", 9 chars)
  // document lands on the last character -- the same "click past the
  // end of the line" pattern used elsewhere in this file.
  await clickCanvas(canvas, 700, 50);
  state = await docState(page);
  assert(field(state, 'cursor') === '9', 'clicking well past the end of "zoom test" lands on the last character at 100% zoom, got cursor=' + field(state, 'cursor'));

  await page.selectOption('#toolbar-zoom', '0.5');
  state = await docState(page);
  assert(field(state, 'zoom') === '0.5', 'the zoom picker set 50%, got zoom=' + field(state, 'zoom'));
  canvasBox = (await canvas.boundingBox())!;
  assert(Math.round(canvasBox.width) === 408 + canvasBorderPx, 'at 50% zoom the canvas backing store (and so its rendered size) is half page-width (408px) plus its border, got width=' + Math.round(canvasBox.width));

  await page.keyboard.press('Home'); // move the cursor away from the end before re-testing the same click
  // The same document position -- past the end of the line -- is now
  // reached at HALF the canvas-local pixel offset that reached it at
  // 100% zoom, proving canvasLocal divides screen pixels by zoom
  // rather than the canvas just rendering everything shrunk with
  // hit-testing left unscaled (which would still land on cursor=9,
  // but only by clicking at the *same*, not halved, offset).
  await clickCanvas(canvas, 350, 25);
  state = await docState(page);
  assert(field(state, 'cursor') === '9', 'clicking at half the 100%-zoom offset lands on the same last character at 50% zoom, got cursor=' + field(state, 'cursor'));

  await page.selectOption('#toolbar-zoom', 'fit-width');
  state = await docState(page);
  const fitWidthZoom = parseFloat(field(state, 'zoom')!);
  assert(fitWidthZoom !== 1 && fitWidthZoom !== 0.5 && fitWidthZoom > 0, 'Fit Width computed a zoom factor of its own, got zoom=' + field(state, 'zoom'));
  const bodyWidth = await page.evaluate(() => document.body.clientWidth);
  canvasBox = (await canvas.boundingBox())!;
  assert(Math.abs(canvasBox.width - bodyWidth) < 2 + canvasBorderPx, 'Fit Width sized the canvas to the available body width (' + bodyWidth + '), got width=' + canvasBox.width);

  await page.selectOption('#toolbar-zoom', 'fit-height');
  state = await docState(page);
  const fitHeightZoom = parseFloat(field(state, 'zoom')!);
  assert(fitHeightZoom > 0 && fitHeightZoom !== fitWidthZoom, 'Fit Height computed its own zoom factor, independent of Fit Width\'s, got zoom=' + field(state, 'zoom'));
  canvasBox = (await canvas.boundingBox())!;
  // Fit Height picks zoom so one page's height (1056px at Letter) fits
  // the viewport height the canvas itself already occupies -- so the
  // canvas's own rendered width should equal 816 * (canvasHeight/1056)
  // within rounding.
  const expectedFitHeightWidth = 816 * (canvasBox.height / 1056);
  assert(Math.abs(canvasBox.width - expectedFitHeightWidth) < 2 + canvasBorderPx, 'Fit Height\'s canvas width (' + canvasBox.width + ') matches 816 * (canvasHeight/1056) = ' + expectedFitHeightWidth);

  await page.selectOption('#toolbar-zoom', '1');
  state = await docState(page);
  assert(field(state, 'zoom') === '1', 'switching back to 100% zoom restored zoom=1, got zoom=' + field(state, 'zoom'));
  canvasBox = (await canvas.boundingBox())!;
  assert(Math.round(canvasBox.width) === 816 + canvasBorderPx, 'switching back to 100% zoom restored the page-width canvas, got width=' + Math.round(canvasBox.width));

  // --- Design mode: breaking a column into stacked-but-linked frames
  // a layout designer can move/resize/reshape/split (multi-column
  // phase 2). All positions below are computed from the *default*
  // single-column frame (X=96, Y=96, W=624, H=864 -- leftMargin/
  // topMargin/pageWidth-leftMargin-pageMarginRight/
  // pageHeight-topMargin-pageMarginBottom on a US Letter page), so a
  // click at a specific offset always starts from a known frame, not
  // wherever it happened to be left by an earlier test. ---
  // dragFrameGesture fetches the canvas's bounding box *after*
  // hovering to the start position, not before: hover() auto-scrolls
  // the target into view if needed (the same page-scroll-drift trap
  // documented earlier around clickCanvas), and a box captured before
  // that scroll would put the drag's end position at stale coordinates.
  async function dragFrameGesture(startX: number, startY: number, endX: number, endY: number): Promise<void> {
    await canvas.hover({ position: { x: startX, y: startY } });
    const b = (await canvas.boundingBox())!;
    await page.mouse.down();
    await page.mouse.move(b.x + endX, b.y + endY, { steps: 5 });
    await page.mouse.up();
  }

  // near tolerates the +/-1px rounding a real drag gesture picks up
  // from the canvas's own fractional (sub-pixel) on-screen position --
  // the drag math itself (applyHandleDelta) is exact and already
  // covered exactly by frames_test.go's native tests; this is only
  // about mouse-event pixel measurement, not correctness.
  function near(actual: string | undefined, expected: number, tol = 2): boolean {
    return Math.abs(parseInt(actual!, 10) - expected) <= tol;
  }

  box = (await canvas.boundingBox())!; // refresh: earlier tests may have scrolled the page
  await clearDoc(page, box);
  await page.focus('#editor-hidden-input');
  await page.keyboard.type('Hello frame');
  // The click(es) above can leave ed.scrollY at a small nonzero value
  // (scrollToCursor snapping the new cursor minimally into view) --
  // every Design-mode canvas-local coordinate below is computed
  // assuming scrollY=0 (canvas-local Y == absolute document Y), so
  // reset it explicitly first, the same wheel-scroll trick the
  // scrolling regression test above uses.
  await canvas.hover();
  await page.mouse.wheel(0, -100000);
  state = await docState(page);
  assert(field(state, 'scrollY') === '0', 'scrollY reset to 0 before Design-mode coordinate math, got scrollY=' + field(state, 'scrollY'));
  assert(field(state, 'designMode') === 'false', 'Design mode starts off, got designMode=' + field(state, 'designMode'));
  assert(field(state, 'frameX') === '96' && field(state, 'frameY') === '96' && field(state, 'frameW') === '624' && field(state, 'frameH') === '864',
    'the untouched column reports the default computed frame, got frameX=' + field(state, 'frameX') + ' frameY=' + field(state, 'frameY') + ' frameW=' + field(state, 'frameW') + ' frameH=' + field(state, 'frameH'));

  await page.click('#toolbar-design');
  state = await docState(page);
  assert(field(state, 'designMode') === 'true', 'toolbar Design mode button turned it on, got designMode=' + field(state, 'designMode'));

  // --- Design mode: dragging a frame's body moves it (position only) ---
  await dragFrameGesture(200, 200, 260, 240); // +60,+40 from a point well inside the body
  state = await docState(page);
  assert(near(field(state, 'frameX'), 156) && near(field(state, 'frameY'), 136),
    'dragging the frame body moved it by the drag delta, got frameX=' + field(state, 'frameX') + ' frameY=' + field(state, 'frameY'));
  assert(near(field(state, 'frameW'), 624) && near(field(state, 'frameH'), 864), 'moving the body left its size unchanged, got frameW=' + field(state, 'frameW') + ' frameH=' + field(state, 'frameH'));

  // --- Design mode: dragging a top-right corner resizes both
  // dimensions from that corner, leaving the opposite (bottom-left)
  // corner fixed. Frame is now at ~(156, 136, 624, 864) from the move
  // above, so its top-right corner sits at ~(156+624, 136) = (780, 136). ---
  await dragFrameGesture(780, 136, 730, 186); // -50 in X, +50 in Y
  state = await docState(page);
  assert(near(field(state, 'frameX'), 156), 'resizing from the top-right corner left X unchanged, got frameX=' + field(state, 'frameX'));
  assert(near(field(state, 'frameY'), 186), 'the top-right corner\'s Y moved by the drag delta, got frameY=' + field(state, 'frameY'));
  assert(near(field(state, 'frameW'), 574), 'the top-right corner\'s width shrank by the drag delta, got frameW=' + field(state, 'frameW'));
  assert(near(field(state, 'frameH'), 814), 'shrinking from the top made height shrink too (bottom edge fixed), got frameH=' + field(state, 'frameH'));

  // --- Design mode: the Explode tool re-partitions a frame's total
  // extent into N equal stacked boxes, answered via a real prompt() ---
  page.once('dialog', async d => { await d.accept('4'); });
  await page.click('#toolbar-explode');
  await clickCanvas(canvas, 250, 300); // inside the (moved/resized) frame's body
  state = await docState(page);
  assert(near(field(state, 'frameH'), 814 / 4), 'Explode into 4 split the frame\'s ~814px height into four equal ~203.5px boxes, got frameH=' + field(state, 'frameH'));

  await page.click('#toolbar-design');
  state = await docState(page);
  assert(field(state, 'designMode') === 'false', 'toolbar Design mode button turned it back off, got designMode=' + field(state, 'designMode'));

  // --- Pageless: the toolbar toggle switches the document to one
  // continuous flow (no page breaks at all, Google Docs' "pageless"
  // view) and back. A document property, not a transient UI state. ---
  // Element-relative click first: it scrolls the canvas back into view
  // if a toolbar-button click above scrolled the page, so the fresh
  // boundingBox below is accurate for clearDoc's raw-coordinate clicks.
  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  state = await docState(page);
  assert(field(state, 'pageless') === 'false', 'a document starts in the default paged view, got pageless=' + field(state, 'pageless'));

  for (let i = 0; i < 60; i++) {
    await page.keyboard.press('Enter');
    await page.keyboard.type('x');
  }
  state = await docState(page);
  assert(field(state, 'pages') === '2', '60 short lines overflow onto a second page while paged, got pages=' + field(state, 'pages'));

  await page.click('#toolbar-pageless');
  state = await docState(page);
  assert(field(state, 'pageless') === 'true', 'toolbar Pageless button switched to the continuous view, got pageless=' + field(state, 'pageless'));
  assert(field(state, 'pages') === '1', 'pageless view has no page breaks -- the same content is one continuous flow, got pages=' + field(state, 'pages'));
  // The cursor is still at the very end of the document (typing left it
  // there); its own cursorY, in this now-pageless layout, is exactly
  // the last character's Y -- the same lay.Chars[len(lay.Chars)-1].Y
  // clampScroll's own pageless contentHeight is computed from.
  const lastCharY = parseInt(field(state, 'cursorY')!, 10);

  // Design mode is page geometry; the toggle must be a no-op here.
  await page.click('#toolbar-design');
  state = await docState(page);
  assert(field(state, 'designMode') === 'false', 'Design mode stays off in pageless view, got designMode=' + field(state, 'designMode'));

  // Scrolling clamps against the *content's* own height now, not a
  // page-count-derived height (there are no pages) -- and a click deep
  // in the continuous flow still resolves to the row actually under
  // it, where a paged-view page-number guess would point past every
  // character in the document (see document.pageAt).
  await canvas.hover();
  await page.mouse.wheel(0, 100000);
  state = await docState(page);
  const pagelessMaxScroll = parseInt(field(state, 'scrollY')!, 10);
  // Derived from the app's own reported geometry (lastCharY + the 96px
  // bottom margin clampScroll's pageless contentHeight uses, minus the
  // canvas's own current viewport height) rather than a fixed magic
  // number -- a hardcoded threshold here is exactly what silently
  // broke the last time the toolbar grew tall enough to shrink the
  // canvas's own available height (see resizeCanvas). This stays
  // correct regardless of viewport size or how many toolbar controls
  // exist.
  canvasBox = (await canvas.boundingBox())!;
  const expectedMaxScroll = (lastCharY + 96) - (canvasBox.height - canvasBorderPx);
  assert(Math.abs(pagelessMaxScroll - expectedMaxScroll) < 5, 'pageless scroll clamps to content height minus the viewport height (not a page-derived height), got scrollY=' + pagelessMaxScroll + ' want ~' + expectedMaxScroll);
  // 60 x-lines = 120 characters; the end-of-document fallback (what a
  // paged-view page-number guess degrades to, since no character
  // matches a page > 0) would put the cursor at exactly 120.
  await clickCanvas(canvas, 100, 200);
  state = await docState(page);
  const deepCursor = parseInt(field(state, 'cursor')!, 10);
  assert(deepCursor > 0 && deepCursor < 119, 'clicking deep in the continuous flow landed on the row under the pointer (not the end-of-document fallback), got cursor=' + deepCursor);
  await page.mouse.wheel(0, -100000);
  state = await docState(page);
  assert(field(state, 'scrollY') === '0', 'pageless wheel-scroll still clamps back to 0, got scrollY=' + field(state, 'scrollY'));

  await page.click('#toolbar-pageless');
  state = await docState(page);
  assert(field(state, 'pageless') === 'false', 'toolbar Pageless button toggled back to paged view, got pageless=' + field(state, 'pageless'));
  assert(field(state, 'pages') === '2', 'the paged view paginates the same content onto two pages again, got pages=' + field(state, 'pages'));

  // --- View Margins: a purely visual guide-rectangle toggle (no
  // effect on layout/pages, just what drawPages additionally paints).
  assert(field(state, 'showMargins') === 'false', 'margin guides start off, got showMargins=' + field(state, 'showMargins'));
  await page.click('#toolbar-view-margins');
  state = await docState(page);
  assert(field(state, 'showMargins') === 'true', 'toolbar View Margins button turned the guide on, got showMargins=' + field(state, 'showMargins'));
  assert(field(state, 'pages') === '2', 'toggling margin guides does not affect pagination, got pages=' + field(state, 'pages'));
  await page.click('#toolbar-view-margins');
  state = await docState(page);
  assert(field(state, 'showMargins') === 'false', 'toolbar View Margins button turned the guide back off, got showMargins=' + field(state, 'showMargins'));

  // --- Keyboard shortcut reference panel: a static cheat-sheet, no
  // document state of its own to check beyond open/close working. ---
  assert(await page.locator('#shortcuts-panel').isHidden(), 'the shortcuts panel starts hidden');
  await page.click('#toolbar-shortcuts');
  assert(await page.locator('#shortcuts-panel').isVisible(), 'toolbar Shortcuts button opened the reference panel');
  assert((await page.locator('.shortcuts-table tr').count()) > 10, 'the shortcuts table lists a real set of rows, not an empty table');
  await page.click('#shortcuts-close');
  assert(await page.locator('#shortcuts-panel').isHidden(), 'Close hid the shortcuts panel');

  // --- Document outline: lists heading blocks in order, with the
  // right level, and jumps the cursor there when clicked
  // (outlinemodel.go/outline.go). ---
  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await page.focus('#editor-hidden-input');

  await page.click('#toolbar-outline');
  assert((await page.locator('.outline-empty').count()) === 1, 'a document with no headings shows the outline\'s own empty state');
  await page.click('#outline-close');
  await page.focus('#editor-hidden-input');

  await page.keyboard.type('# Title');
  await page.keyboard.press('Enter');
  await page.keyboard.type('intro text');
  await page.keyboard.press('Enter');
  await page.keyboard.type('## Section');
  await page.keyboard.press('Enter');
  await page.keyboard.type('more text');

  await page.click('#toolbar-outline');
  const outlineItems = page.locator('.outline-item');
  assert(await outlineItems.count() === 2, 'the outline lists exactly the two heading blocks, not the plain paragraphs, got ' + await outlineItems.count());
  assert(await outlineItems.nth(0).textContent() === 'Title', 'the first outline entry is the Heading 1 block\'s own text, got ' + await outlineItems.nth(0).textContent());
  assert(await outlineItems.nth(1).textContent() === 'Section', 'the second outline entry is the Heading 2 block\'s own text, got ' + await outlineItems.nth(1).textContent());
  assert(await outlineItems.nth(0).evaluate(el => el.classList.contains('outline-level-1')), 'the Heading 1 entry carries the level-1 CSS class');
  assert(await outlineItems.nth(1).evaluate(el => el.classList.contains('outline-level-2')), 'the Heading 2 entry carries the level-2 CSS class');

  await outlineItems.nth(1).click();
  assert(await page.locator('#outline-panel').isHidden(), 'clicking an outline entry closes the panel');
  state = await docState(page);
  assert(field(state, 'cursor') === '17', 'clicking the "Section" entry moved the cursor to that heading\'s own start, got cursor=' + field(state, 'cursor'));

  // --- Command history panel (task #118): a description + timestamp
  // per recorded edit, derived by diffing undo checkpoints
  // (model/history.go's DescribeChange) -- no click-to-restore, just a
  // live read-only list. ---
  await page.click('#toolbar-history');
  assert(await page.locator('#history-panel').isVisible(), 'toolbar History button opened the panel');
  const historyItemsBefore = await page.locator('.history-item').count();
  assert(historyItemsBefore > 0, 'the history panel already lists entries for this session\'s own earlier edits, got ' + historyItemsBefore);
  const firstDescription = await page.locator('.history-item-description').first().textContent();
  assert(!!firstDescription && firstDescription.length > 0, 'the most recent history entry has a real description, got ' + JSON.stringify(firstDescription));
  const firstTime = await page.locator('.history-item-time').first().textContent();
  assert(!!firstTime && firstTime.length > 0, 'the most recent history entry has a real timestamp, got ' + JSON.stringify(firstTime));
  await page.click('#history-close');
  assert(await page.locator('#history-panel').isHidden(), 'Close hid the history panel');

  // A fresh edit after closing shows up as a new, most-recent entry
  // the next time the panel opens -- waited past undoCoalesceWindow
  // (700ms) first so this edit starts its own checkpoint instead of
  // merging into whatever group the "more text" typing above landed
  // in (model/undo.go's own coalescing rule).
  await page.focus('#editor-hidden-input');
  await page.waitForTimeout(800);
  await page.keyboard.type(' extra');
  await page.click('#toolbar-history');
  const historyItemsAfter = await page.locator('.history-item').count();
  assert(historyItemsAfter === historyItemsBefore + 1, 'typing after closing the panel added exactly one new history entry, got ' + historyItemsBefore + ' -> ' + historyItemsAfter);
  const newestDescription = await page.locator('.history-item-description').first().textContent();
  assert(newestDescription === 'Typed 6 characters', 'the newest entry describes the just-typed text, got ' + JSON.stringify(newestDescription));
  await page.click('#history-close');

  report(errors);
  await browser.close();
})().catch(e => { console.error(e); process.exit(1); });
