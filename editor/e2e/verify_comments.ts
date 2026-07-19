// verify_comments.ts drives task #80's own review comments end to
// end: the Add Comment dialog (toolbar-add-comment, #comment-panel),
// the comments sidebar (toolbar-comments, #comments-panel -- list,
// jump-to, Resolve/Reopen, Delete), the canvas context menu's own
// comment items, and that a comment's own anchor survives ordinary
// editing (commentmodel.go's own doc comment explains why -- the
// anchor lives on the characters themselves, the same trick a Link's
// href already uses).
import { assert, docState, field, clearDoc, clickCanvas, menuItem, refocus, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  const menu = page.locator('.canvas-contextmenu');

  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);

  // --- Add Comment needs a real selection: the toolbar button is a
  // no-op with a collapsed cursor. ---
  await page.keyboard.type('The quick brown fox');
  await page.keyboard.press('Home');
  await page.click('#toolbar-add-comment');
  await page.waitForTimeout(150);
  assert(await page.locator('#comment-panel').isHidden(), 'Add Comment should stay closed with no selection to anchor to');
  await refocus(page);

  // --- With a real selection, the dialog opens and committing it
  // anchors the comment to that range. ---
  for (let i = 0; i < 9; i++) await page.keyboard.press('Shift+ArrowRight'); // "The quick"
  await page.click('#toolbar-add-comment');
  await page.waitForSelector('#comment-panel:not(.hidden)');
  await page.fill('#comment-text', 'Is this phrase necessary?');
  await page.click('#comment-insert');
  await page.waitForTimeout(150);
  assert(await page.locator('#comment-panel').isHidden(), 'committing the dialog closed it');

  // --- The comments sidebar lists it. ---
  await page.click('#toolbar-comments');
  await page.waitForSelector('#comments-panel:not(.hidden)');
  assert(await page.locator('.comment-item').count() === 1, 'the comments panel should list exactly one comment');
  assert((await page.locator('.comment-author').first().textContent()) === 'You', 'the comment author should default to "You"');
  assert((await page.locator('.comment-text').first().textContent()) === 'Is this phrase necessary?', 'the comment text should match what was typed');
  assert(!(await page.locator('.comment-item').first().evaluate(el => el.classList.contains('comment-resolved'))), 'a freshly-added comment should not start resolved');

  // --- Typing inside the commented range grows its own anchor
  // (commentmodel.go's own "survives typing inside it" behavior). ---
  await page.click('#comments-close');
  await refocus(page);
  await page.keyboard.press('Home');
  for (let i = 0; i < 3; i++) await page.keyboard.press('ArrowRight'); // inside "The"
  await page.keyboard.type('XX');
  await page.waitForTimeout(150);
  let state = await docState(page);
  assert(field(state, 'text')!.startsWith('TheXX quick'), `expected the typed text inside the commented range, got ${JSON.stringify(field(state, 'text'))}`);

  // --- The context menu's own comment items appear when the click
  // lands on commented text: right-click at the cursor's own current
  // position (still inside the commented range after the insert
  // above). ---
  state = await docState(page);
  const cx = parseFloat(field(state, 'cursorX')!);
  const cy = parseFloat(field(state, 'cursorY')!);
  await canvas.click({ position: { x: cx + 2, y: cy - 5 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  let items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Resolve Comment')), `expected "Resolve Comment" on a right-click over commented text, got ${JSON.stringify(items)}`);
  assert(items.some(i => i.includes('Delete Comment')), `expected "Delete Comment" on a right-click over commented text, got ${JSON.stringify(items)}`);

  await menuItem(menu, 'Resolve Comment').click();
  await page.waitForTimeout(150);
  await page.click('#toolbar-comments');
  await page.waitForSelector('#comments-panel:not(.hidden)');
  assert(await page.locator('.comment-item').first().evaluate(el => el.classList.contains('comment-resolved')), 'Resolve Comment should mark the comment resolved');
  assert((await page.locator('.comment-actions button').first().textContent()) === 'Reopen', 'a resolved comment\'s own button should now read "Reopen"');

  // --- Reopen via the panel's own button. ---
  await page.locator('.comment-actions button', { hasText: 'Reopen' }).click();
  await page.waitForTimeout(150);
  assert(!(await page.locator('.comment-item').first().evaluate(el => el.classList.contains('comment-resolved'))), 'Reopen should clear the resolved state');

  // --- Clicking a comment's own text in the panel jumps the cursor
  // to its anchor and closes the panel. ---
  await page.locator('.comment-text').first().click();
  await page.waitForTimeout(150);
  assert(await page.locator('#comments-panel').isHidden(), 'clicking a comment jumped and closed the panel');
  state = await docState(page);
  assert(field(state, 'cursor') === '0', `expected the cursor to jump to the comment's own anchor start (0), got cursor=${field(state, 'cursor')}`);

  // --- Delete Comment removes it from the panel and clears its
  // highlight. ---
  await canvas.click({ position: { x: cx + 2, y: cy - 5 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Delete Comment').click();
  await page.waitForTimeout(150);
  await page.click('#toolbar-comments');
  await page.waitForSelector('#comments-panel:not(.hidden)');
  assert(await page.locator('.comment-item').count() === 0, 'Delete Comment should remove it from the panel');
  assert((await page.locator('#comments-list').textContent())!.includes('No comments yet'), 'the panel should show its own empty state once the last comment is gone');
  await page.click('#comments-close');

  // --- Backspace deleting the entire selection under a comment's
  // reach isn't guarded (a documented v1 scope limit) -- deliberately
  // not exercised here; the delete-and-clear-anchor path above is
  // Delete Comment's own explicit action instead.

  // --- View mode hides both the Add Comment toolbar button's own
  // effect and the context menu's comment items entirely, the same
  // posture the image/table submenus already take (task #133). ---
  await refocus(page);
  await page.keyboard.press('Home');
  for (let i = 0; i < 3; i++) await page.keyboard.press('Shift+ArrowRight');
  await page.click('#toolbar-add-comment');
  await page.waitForSelector('#comment-panel:not(.hidden)');
  await page.fill('#comment-text', 'view mode check');
  await page.click('#comment-insert');
  await page.waitForTimeout(150);

  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);
  state = await docState(page);
  const vx = parseFloat(field(state, 'cursorX')!);
  const vy = parseFloat(field(state, 'cursorY')!);
  await canvas.click({ position: { x: vx - 10, y: vy - 5 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(!items.some(i => i.includes('Add Comment')), 'View mode should hide Add Comment entirely');
  assert(!items.some(i => i.includes('Resolve Comment') || i.includes('Delete Comment')), 'View mode should hide Resolve/Delete Comment entirely');
  await page.click('.canvas-contextmenu-backdrop');
  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);

  report(errors);
  await browser.close();
})();
