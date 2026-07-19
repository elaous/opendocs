// verify_tags.ts drives task #83's own tag system end to end: the
// toolbar's Tag button (a Window.Prompt dialog, tag.go's
// openBlockTagPrompt) tagging every block the current selection spans,
// the canvas context menu's own "Clear Tag" item, and the document
// manager's own per-document tags (Edit Tags… context menu item,
// tag chips on each card, and the tag filter dropdown).
import type { Locator, Page } from 'playwright';
import { assert, docState, field, clearDoc, clickCanvas, menuItem, refocus, report, launchEditor } from './testkit';

function docCard(page: Page, text: string): Locator {
  return page.locator('.docmanager-card', { has: page.locator('.docmanager-title', { hasText: text }) });
}

async function openDocManager(page: Page): Promise<void> {
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-open');
}

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  const menu = page.locator('.canvas-contextmenu');

  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);

  // --- No tag on a fresh block. ---
  await page.keyboard.type('Intro paragraph');
  let state = await docState(page);
  assert(field(state, 'blockTag') === '', `expected no block tag yet, got ${JSON.stringify(field(state, 'blockTag'))}`);

  // --- Toolbar Tag button, prefilled empty, sets a tag. ---
  page.once('dialog', async d => { await d.accept('Chapter1'); });
  await page.click('#toolbar-tag');
  await page.waitForTimeout(150);
  await refocus(page);
  state = await docState(page);
  assert(field(state, 'blockTag') === 'Chapter1', `expected blockTag=Chapter1, got ${field(state, 'blockTag')}`);

  // --- Re-opening the prompt is prefilled with the current tag, and
  // dismissing it (Cancel) leaves the tag unchanged -- not cleared. ---
  let dialogMessage = '';
  page.once('dialog', async d => { dialogMessage = d.defaultValue(); await d.dismiss(); });
  await page.click('#toolbar-tag');
  await page.waitForTimeout(150);
  await refocus(page);
  assert(dialogMessage === 'Chapter1', `expected the prompt prefilled with "Chapter1", got ${JSON.stringify(dialogMessage)}`);
  state = await docState(page);
  assert(field(state, 'blockTag') === 'Chapter1', 'Cancel should not clear an existing tag');

  // --- The canvas context menu's own "Clear Tag" item removes it. ---
  state = await docState(page);
  const cx = parseFloat(field(state, 'cursorX')!);
  const cy = parseFloat(field(state, 'cursorY')!);
  await canvas.click({ position: { x: cx - 5, y: cy - 5 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  let items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Clear Tag')), `expected "Clear Tag" on a right-click over a tagged paragraph, got ${JSON.stringify(items)}`);
  await menuItem(menu, 'Clear Tag').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'blockTag') === '', `expected the tag cleared, got ${field(state, 'blockTag')}`);

  // --- A right-click on an untagged paragraph offers no Clear Tag. ---
  await canvas.click({ position: { x: cx - 5, y: cy - 5 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(!items.some(i => i.includes('Clear Tag')), 'an untagged paragraph should not offer Clear Tag');
  await page.locator('.canvas-contextmenu-backdrop').click({ position: { x: 5, y: 5 } });

  // --- Tagging a selection spanning two blocks tags both. ---
  await refocus(page);
  await page.keyboard.press('Control+a');
  await page.keyboard.press('Backspace');
  await page.keyboard.type('First\nSecond');
  await page.keyboard.press('ArrowUp');   // end of "First" (clamped)
  await page.keyboard.press('ArrowLeft'); // "Fi|rst"
  await page.keyboard.press('ArrowLeft'); // "F|irst"
  await page.keyboard.press('Shift+ArrowDown'); // extends into "Se|cond"
  page.once('dialog', async d => { await d.accept('Span'); });
  await page.click('#toolbar-tag');
  await page.waitForTimeout(150);
  await refocus(page);
  await page.keyboard.press('Home');
  await page.keyboard.press('ArrowUp'); // block 0 ("First")
  state = await docState(page);
  assert(field(state, 'blockTag') === 'Span', `expected block 0's own tag Span, got ${field(state, 'blockTag')}`);
  await page.keyboard.press('ArrowDown'); // block 1 ("Second")
  state = await docState(page);
  assert(field(state, 'blockTag') === 'Span', `expected block 1's own tag Span, got ${field(state, 'blockTag')}`);

  // --- View mode hides the Tag toolbar button's effect (disabled via
  // mutatingToolbarIDs) and the Clear Tag context menu item. ---
  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);
  assert(await page.locator('#toolbar-tag').isDisabled(), 'View mode should disable the Tag toolbar button');
  state = await docState(page);
  const vx = parseFloat(field(state, 'cursorX')!);
  const vy = parseFloat(field(state, 'cursorY')!);
  await canvas.click({ position: { x: vx + 5, y: vy - 5 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(!items.some(i => i.includes('Clear Tag')), 'View mode should hide Clear Tag entirely');
  await page.locator('.canvas-contextmenu-backdrop').click({ position: { x: 5, y: 5 } });
  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);

  // --- Document tags: a fresh document starts untagged. ---
  await refocus(page);
  await page.keyboard.press('Control+a');
  await page.keyboard.press('Backspace');
  await page.keyboard.type('Tagged Doc');
  await page.waitForTimeout(1700); // autosave debounce

  await openDocManager(page);
  await page.waitForSelector('.docmanager-card');
  assert(await page.locator('.docmanager-tag').count() === 0, 'a fresh document should have no tag chips yet');

  // --- Edit Tags… (right-click card) sets the document's own tags,
  // which then render as chips. ---
  const card = docCard(page, 'Tagged Doc');
  await card.click({ button: 'right' });
  await menuItem(page.locator('#docmanager-contextmenu'), 'Edit Tags…').waitFor();
  page.once('dialog', async d => { await d.accept('Work, Draft'); });
  await menuItem(page.locator('#docmanager-contextmenu'), 'Edit Tags…').click();
  await page.waitForFunction(() => document.querySelectorAll('.docmanager-tag').length >= 2, null, { timeout: 5000 });
  const chipTexts = await page.locator('.docmanager-tag').allTextContents();
  assert(chipTexts.includes('Work') && chipTexts.includes('Draft'), `expected Work/Draft chips, got ${JSON.stringify(chipTexts)}`);

  // --- Cancelling a re-opened Edit Tags… prompt leaves tags
  // unchanged -- same Cancel-is-a-no-op posture the block Tag prompt
  // takes. ---
  let docDialogMessage = '';
  await card.click({ button: 'right' });
  await menuItem(page.locator('#docmanager-contextmenu'), 'Edit Tags…').waitFor();
  page.once('dialog', async d => { docDialogMessage = d.defaultValue(); await d.dismiss(); });
  await menuItem(page.locator('#docmanager-contextmenu'), 'Edit Tags…').click();
  await page.waitForTimeout(150);
  assert(docDialogMessage === 'Work, Draft', `expected the prompt prefilled with "Work, Draft", got ${JSON.stringify(docDialogMessage)}`);
  assert((await page.locator('.docmanager-tag').allTextContents()).length === 2, 'Cancel should not clear the document\'s own tags');

  // --- The tag filter dropdown offers every tag in use, and narrows
  // the grid to just matching documents. ---
  await page.click('#docmanager-new'); // an untagged second document
  await page.waitForSelector('#docmanager-panel.hidden', { state: 'hidden' });
  await clickCanvas(canvas, 10, 10);
  await page.keyboard.type('Untagged Doc');
  await page.waitForTimeout(1700);
  await openDocManager(page);
  await page.waitForSelector('.docmanager-card');

  const filterOptions = await page.locator('#docmanager-tag-filter option').allTextContents();
  assert(filterOptions.includes('Work') && filterOptions.includes('Draft'), `expected Work/Draft in the tag filter, got ${JSON.stringify(filterOptions)}`);

  await page.selectOption('#docmanager-tag-filter', 'Work');
  await page.waitForFunction(() => document.querySelectorAll('.docmanager-card').length === 1, null, { timeout: 5000 });
  assert(await docCard(page, 'Tagged Doc').isVisible(), 'filtering by Work should still show the tagged document');
  assert(await page.locator('.docmanager-card').count() === 1, 'filtering by Work should hide the untagged document');

  await page.selectOption('#docmanager-tag-filter', '');
  await page.waitForFunction(() => document.querySelectorAll('.docmanager-card').length === 2, null, { timeout: 5000 });

  report(errors);
  await browser.close();
})();
