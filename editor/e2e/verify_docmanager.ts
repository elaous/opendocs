// verify_docmanager.ts drives the document manager panel end to end
// (task #81, documentmanagermodel.go/documentmanager.go): the panel
// lists the currently-open document, "New Document" starts a real
// blank document that becomes the new current one, clicking a card
// opens it (its own text really comes back), a right-click's own
// context menu Duplicate adds a real copy, that same menu's Delete
// (after confirming the browser dialog it raises) really removes one,
// the search box really filters the grid by title, and the sort
// control really reorders it -- not just that clicking each control
// didn't throw. Task #126 moved Duplicate/Delete off an always-visible
// button row into that context menu and made the card itself the open
// affordance -- this file exercises the same right-click path
// (Element.OnContextMenu) real desktop use would; the long-press touch
// path shares openDocManagerMenu underneath, not separately covered
// here. Task #127's own File menu made the toolbar's standalone
// Documents button redundant with its own Open Documents… item (both
// call openDocumentManager) -- the button is gone, so this file opens
// the panel through the File menu (openDocManager, below) instead.
import type { Locator, Page } from 'playwright';
import { assert, docState, field, clearDoc, clickCanvas, menuItem, report, launchEditor } from './testkit';

// docCard locates the one .docmanager-card whose own title matches
// text exactly -- context-menu items share the same class across
// cards with no id of their own, so each card's own menu is only
// reachable scoped to that card's own right-click.
function docCard(page: Page, text: string): Locator {
  return page.locator('.docmanager-card', { has: page.locator('.docmanager-title', { hasText: text }) });
}

// openDocManager opens the document manager panel through the File
// menu's own Open Documents… item -- the toolbar's own standalone
// Documents button no longer exists (see this file's own doc comment).
async function openDocManager(page: Page): Promise<void> {
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-open');
}

// cardTitles reads every currently-rendered card's own title, in DOM
// order -- used to assert the sort control's actual effect on
// rendering order, not just which cards exist.
async function cardTitles(page: Page): Promise<string[]> {
  return await page.locator('.docmanager-title').allTextContents();
}

// openCardMenu right-clicks card and waits for its own context menu
// to render into #docmanager-contextmenu (openDocManagerMenu rebuilds
// that container fresh each time, so waiting for the Duplicate button
// specifically confirms this card's own menu, not a stale one from a
// previous right-click). Located by accessible name (menuItem, from
// testkit) rather than a plain :text() selector -- Duplicate/Delete
// each carry a leading aria-hidden Material Symbols icon span now, and
// :text() doesn't match across that element boundary the way it does
// a single text node, even though the two nodes' combined textContent
// visibly contains the label.
async function openCardMenu(page: Page, card: Locator): Promise<void> {
  await card.click({ button: 'right' });
  await menuItem(page.locator('#docmanager-contextmenu'), 'Duplicate').waitFor();
}

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await clickCanvas(canvas, 10, 10);
  await page.keyboard.type('Original document');
  // Autosave is debounced (defaultAutosaveDelayMs = 1500ms) -- wait for
  // it to actually flush to storage before the manager panel lists it.
  await page.waitForTimeout(1700);

  await openDocManager(page);
  await page.waitForSelector('.docmanager-card');
  let cards = page.locator('.docmanager-card');
  assert(await cards.count() === 1, `expected 1 listed document before New Document, got ${await cards.count()}`);
  assert(await docCard(page, 'Original document').evaluate(el => el.classList.contains('docmanager-current')),
    'the only document should be marked current');
  assert((await docCard(page, 'Original document').locator('.docmanager-preview').textContent())!.includes('Original document'),
    'the card preview should show a snippet of the document\'s own text');

  // A right-click on the current document's own card still offers a
  // context menu (Duplicate/Delete both already support acting on the
  // currently-open document -- see duplicateDocument/deleteDocument's
  // own doc comments) -- close it again via the backdrop without
  // acting, so it doesn't affect the assertions below.
  await openCardMenu(page, docCard(page, 'Original document'));
  await page.click('.docmanager-contextmenu-backdrop');
  await page.waitForSelector('#docmanager-contextmenu button', { state: 'hidden' });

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

  await openDocManager(page);
  await page.waitForSelector('.docmanager-card');
  cards = page.locator('.docmanager-card');
  assert(await cards.count() === 2, `expected 2 listed documents, got ${await cards.count()}`);
  assert(await docCard(page, 'Second document').evaluate(el => el.classList.contains('docmanager-current')),
    'the new document should be marked current');

  // Search filters the grid by title, live, and clearing it restores
  // the full list.
  await page.fill('#docmanager-search', 'Original');
  await page.waitForFunction(() => document.querySelectorAll('.docmanager-card').length === 1);
  assert(await docCard(page, 'Original document').count() === 1, 'search "Original" should keep the matching card');
  assert(await docCard(page, 'Second document').count() === 0, 'search "Original" should hide the non-matching card');

  await page.fill('#docmanager-search', 'zzz-no-match');
  await page.waitForSelector('.docmanager-empty');
  assert((await page.locator('.docmanager-empty').textContent())!.includes('No documents match'),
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

  // Clicking a non-current card opens it directly -- its own text
  // really comes back, not just #doc-state going blank/erroring.
  await docCard(page, 'Original document').click();
  await page.waitForSelector('#docmanager-panel.hidden', { state: 'hidden' });
  await page.waitForTimeout(300);
  state = await docState(page);
  assert(field(state, 'text') === 'Original document',
    `expected to be back on the original document, got text=${JSON.stringify(field(state, 'text'))}`);

  // Duplicate (from the context menu) adds a real, independent copy.
  await openDocManager(page);
  await page.waitForSelector('.docmanager-card');
  await openCardMenu(page, docCard(page, 'Original document'));
  await menuItem(page.locator('#docmanager-contextmenu'), 'Duplicate').click();
  await page.waitForFunction(() => document.querySelectorAll('.docmanager-card').length === 3);
  cards = page.locator('.docmanager-card');
  assert(await cards.count() === 3, `expected 3 listed documents after Duplicate, got ${await cards.count()}`);
  assert(await page.locator('#docmanager-contextmenu button').count() === 0,
    'the context menu should close itself after an action, not stay open');

  // Delete (after accepting the confirmation dialog it raises) removes
  // the second document entirely.
  page.once('dialog', async d => { await d.accept(); });
  await openCardMenu(page, docCard(page, 'Second document'));
  await menuItem(page.locator('#docmanager-contextmenu'), 'Delete').click();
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
