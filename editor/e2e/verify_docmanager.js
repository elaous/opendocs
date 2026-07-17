// verify_docmanager.js drives the document manager panel end to end
// (task #81, documentmanagermodel.go/documentmanager.go): the panel
// lists the currently-open document, "New Document" starts a real
// blank document that becomes the new current one, "Open" switches
// back to a different saved document (and its own text really comes
// back), "Duplicate" adds a real copy, "Delete" (after confirming the
// browser dialog it raises) really removes one, the search box really
// filters the grid by title, and the sort control really reorders it
// -- not just that clicking each control didn't throw.
'use strict';

const { assert, docState, field, clearDoc, clickCanvas, report, launchEditor } = require('./testkit');

// docCard locates the one .docmanager-card whose own title matches
// text exactly -- every card's Duplicate/Delete buttons share the same
// class across cards with no id of their own, so each card's own
// button is only reachable scoped to that card.
function docCard(page, text) {
  return page.locator('.docmanager-card', { has: page.locator('.docmanager-title', { hasText: text }) });
}

// cardTitles reads every currently-rendered card's own title, in DOM
// order -- used to assert the sort control's actual effect on
// rendering order, not just which cards exist.
async function cardTitles(page) {
  return await page.locator('.docmanager-title').allTextContents();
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
  await page.waitForSelector('.docmanager-card');
  let cards = page.locator('.docmanager-card');
  assert(await cards.count() === 1, `expected 1 listed document before New Document, got ${await cards.count()}`);
  assert(await docCard(page, 'Original document').evaluate(el => el.classList.contains('docmanager-current')),
    'the only document should be marked current');
  assert(await docCard(page, 'Original document').locator('button:text("Open")').count() === 0,
    'the current document should show no Open button');
  assert((await docCard(page, 'Original document').locator('.docmanager-preview').textContent()).includes('Original document'),
    'the card preview should show a snippet of the document\'s own text');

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
  await page.waitForSelector('.docmanager-card');
  cards = page.locator('.docmanager-card');
  assert(await cards.count() === 2, `expected 2 listed documents, got ${await cards.count()}`);
  assert(await docCard(page, 'Second document').evaluate(el => el.classList.contains('docmanager-current')),
    'the new document should be marked current');
  assert(await docCard(page, 'Original document').locator('button:text("Open")').count() === 1,
    'the non-current document should offer an Open button');

  // Search filters the grid by title, live, and clearing it restores
  // the full list.
  await page.fill('#docmanager-search', 'Original');
  await page.waitForFunction(() => document.querySelectorAll('.docmanager-card').length === 1);
  assert(await docCard(page, 'Original document').count() === 1, 'search "Original" should keep the matching card');
  assert(await docCard(page, 'Second document').count() === 0, 'search "Original" should hide the non-matching card');

  await page.fill('#docmanager-search', 'zzz-no-match');
  await page.waitForSelector('.docmanager-empty');
  assert((await page.locator('.docmanager-empty').textContent()).includes('No documents match'),
    'a query with no matches should show a "no matches" message, not an empty grid');

  await page.fill('#docmanager-search', '');
  await page.waitForFunction(() => document.querySelectorAll('.docmanager-card').length === 2);

  // Sort by Name orders the grid alphabetically by title.
  await page.selectOption('#docmanager-sort', 'name');
  await page.waitForTimeout(200);
  let titles = await cardTitles(page);
  assert(titles[0] === 'Original document' && titles[1] === 'Second document',
    `sort by Name should order alphabetically, got ${JSON.stringify(titles)}`);

  // Sort by Last modified still renders every document (LocalStorage,
  // this suite's default backend, tracks no real timestamp -- see
  // StorageMeta's own doc comment -- so the exact order isn't asserted
  // here, just that switching back doesn't drop or duplicate a card).
  await page.selectOption('#docmanager-sort', 'modified');
  await page.waitForTimeout(200);
  titles = await cardTitles(page);
  assert(titles.length === 2 && titles.includes('Original document') && titles.includes('Second document'),
    `sort by Last modified should still show both documents, got ${JSON.stringify(titles)}`);

  // Open switches back to the original document -- its own text
  // really comes back, not just #doc-state going blank/erroring.
  await docCard(page, 'Original document').locator('button:text("Open")').click();
  await page.waitForSelector('#docmanager-panel.hidden', { state: 'hidden' });
  await page.waitForTimeout(300);
  state = await docState(page);
  assert(field(state, 'text') === 'Original document',
    `expected to be back on the original document, got text=${JSON.stringify(field(state, 'text'))}`);

  // Duplicate adds a real, independent copy.
  await page.click('#toolbar-docmanager');
  await page.waitForSelector('.docmanager-card');
  await docCard(page, 'Original document').locator('button:text("Duplicate")').click();
  await page.waitForFunction(() => document.querySelectorAll('.docmanager-card').length === 3);
  cards = page.locator('.docmanager-card');
  assert(await cards.count() === 3, `expected 3 listed documents after Duplicate, got ${await cards.count()}`);

  // Delete (after accepting the confirmation dialog it raises) removes
  // the second document entirely.
  page.once('dialog', async d => { await d.accept(); });
  await docCard(page, 'Second document').locator('button:text("Delete")').click();
  await page.waitForFunction(() => document.querySelectorAll('.docmanager-card').length === 2);
  cards = page.locator('.docmanager-card');
  assert(await cards.count() === 2, `expected 2 listed documents after Delete, got ${await cards.count()}`);
  assert(await docCard(page, 'Second document').count() === 0, 'the deleted document should no longer be listed');

  await browser.close();
  report(errors);
})().catch(err => {
  console.error(err);
  process.exit(1);
});
