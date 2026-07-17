// verify_docmanager.js drives the document manager panel end to end
// (task #81, documentmanagermodel.go/documentmanager.go): the panel
// lists the currently-open document, "New Document" starts a real
// blank document that becomes the new current one, "Open" switches
// back to a different saved document (and its own text really comes
// back), "Duplicate" adds a real copy, and "Delete" (after confirming
// the browser dialog it raises) really removes one -- not just that
// clicking each button didn't throw.
'use strict';

const { assert, docState, field, clearDoc, clickCanvas, report, launchEditor } = require('./testkit');

// docItem locates the one .docmanager-item row whose own title matches
// text exactly -- every row's Duplicate/Delete buttons share the same
// class across rows with no id of their own, so each row's own button
// is only reachable scoped to that row.
function docItem(page, text) {
  return page.locator('.docmanager-item', { has: page.locator('.docmanager-title', { hasText: text }) });
}

(async () => {
  const port = process.env.PORT;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = await canvas.boundingBox();
  await clearDoc(page, box);
  await clickCanvas(canvas, 10, 10);
  await page.keyboard.type('Original document');
  // Autosave is debounced (defaultAutosaveDelayMs = 1500ms) -- wait for
  // it to actually flush to storage before the manager panel lists it.
  await page.waitForTimeout(1700);

  await page.click('#toolbar-docmanager');
  await page.waitForSelector('.docmanager-item');
  let items = page.locator('.docmanager-item');
  assert(await items.count() === 1, `expected 1 listed document before New Document, got ${await items.count()}`);
  assert(await docItem(page, 'Original document').evaluate(el => el.classList.contains('docmanager-current')),
    'the only document should be marked current');
  assert(await docItem(page, 'Original document').locator('button:text("Open")').count() === 0,
    'the current document should show no Open button');

  await page.click('#docmanager-new');
  // state: 'hidden' (not the default 'visible') -- the panel matches
  // this selector once it's closed, at which point it's exactly the
  // opposite of visible (display: none via the .hidden class).
  await page.waitForSelector('#docmanager-panel.hidden', { state: 'hidden' });
  let state = await docState(page);
  assert(field(state, 'text') === '', `new document should start blank, got text=${JSON.stringify(field(state, 'text'))}`);

  await clickCanvas(canvas, 10, 10);
  await page.keyboard.type('Second document');
  await page.waitForTimeout(1700);

  await page.click('#toolbar-docmanager');
  await page.waitForSelector('.docmanager-item');
  items = page.locator('.docmanager-item');
  assert(await items.count() === 2, `expected 2 listed documents, got ${await items.count()}`);
  assert(await docItem(page, 'Second document').evaluate(el => el.classList.contains('docmanager-current')),
    'the new document should be marked current');
  assert(await docItem(page, 'Original document').locator('button:text("Open")').count() === 1,
    'the non-current document should offer an Open button');

  // Open switches back to the original document -- its own text
  // really comes back, not just #doc-state going blank/erroring.
  await docItem(page, 'Original document').locator('button:text("Open")').click();
  // state: 'hidden' (not the default 'visible') -- the panel matches
  // this selector once it's closed, at which point it's exactly the
  // opposite of visible (display: none via the .hidden class).
  await page.waitForSelector('#docmanager-panel.hidden', { state: 'hidden' });
  await page.waitForTimeout(300);
  state = await docState(page);
  assert(field(state, 'text') === 'Original document',
    `expected to be back on the original document, got text=${JSON.stringify(field(state, 'text'))}`);

  // Duplicate adds a real, independent copy.
  await page.click('#toolbar-docmanager');
  await page.waitForSelector('.docmanager-item');
  await docItem(page, 'Original document').locator('button:text("Duplicate")').click();
  await page.waitForFunction(() => document.querySelectorAll('.docmanager-item').length === 3);
  items = page.locator('.docmanager-item');
  assert(await items.count() === 3, `expected 3 listed documents after Duplicate, got ${await items.count()}`);

  // Delete (after accepting the confirmation dialog it raises) removes
  // the second document entirely.
  page.once('dialog', async d => { await d.accept(); });
  await docItem(page, 'Second document').locator('button:text("Delete")').click();
  await page.waitForFunction(() => document.querySelectorAll('.docmanager-item').length === 2);
  items = page.locator('.docmanager-item');
  assert(await items.count() === 2, `expected 2 listed documents after Delete, got ${await items.count()}`);
  assert(await page.locator('.docmanager-item', { has: page.locator('.docmanager-title', { hasText: 'Second document' }) }).count() === 0,
    'the deleted document should no longer be listed');

  await browser.close();
  report(errors);
})().catch(err => {
  console.error(err);
  process.exit(1);
});
