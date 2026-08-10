// verify_comments.ts drives task #80's own review comments end to
// end: the Add Comment dialog (toolbar-add-comment, #comment-panel),
// the comments sidebar (toolbar-comments, #comments-panel -- list,
// jump-to, Resolve/Reopen, Delete), the canvas context menu's own
// comment items, and that a comment's own anchor survives ordinary
// editing (commentmodel.go's own doc comment explains why -- the
// anchor lives on the characters themselves, the same trick a Link's
// href already uses).
import { assert, docState, field, clearDoc, clickCanvas, hasActiveClass, menuItem, refocus, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  let box = (await canvas.boundingBox())!;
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

  // --- Edit via the panel's own button: prefilled with the current
  // text, and a real edit updates it. ---
  let editDialogMessage = '';
  page.once('dialog', async d => { editDialogMessage = d.defaultValue(); await d.accept('Edited via panel'); });
  await page.locator('.comment-actions button', { hasText: 'Edit' }).click();
  await page.waitForTimeout(150);
  assert(editDialogMessage === 'Is this phrase necessary?', `expected the Edit prompt prefilled with the current text, got ${JSON.stringify(editDialogMessage)}`);
  assert((await page.locator('.comment-text').first().textContent()) === 'Edited via panel', 'Edit should update the comment\'s own text');

  // --- Cancelling the Edit prompt leaves the text unchanged. ---
  page.once('dialog', async d => { await d.dismiss(); });
  await page.locator('.comment-actions button', { hasText: 'Edit' }).click();
  await page.waitForTimeout(150);
  assert((await page.locator('.comment-text').first().textContent()) === 'Edited via panel', 'Cancel should not change the comment\'s own text');

  // --- Edit via the canvas context menu, on the same commented text. ---
  await page.click('#comments-close');
  await refocus(page);
  state = await docState(page);
  const ecx = parseFloat(field(state, 'cursorX')!);
  const ecy = parseFloat(field(state, 'cursorY')!);
  await canvas.click({ position: { x: ecx + 2, y: ecy - 5 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Edit Comment')), `expected "Edit Comment" on a right-click over commented text, got ${JSON.stringify(items)}`);
  page.once('dialog', async d => { await d.accept('Edited via context menu'); });
  await menuItem(menu, 'Edit Comment').click();
  await page.waitForTimeout(150);
  await page.click('#toolbar-comments');
  await page.waitForSelector('#comments-panel:not(.hidden)');
  assert((await page.locator('.comment-text').first().textContent()) === 'Edited via context menu', 'Edit Comment from the context menu should update the comment\'s own text');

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
  assert(!items.some(i => i.includes('Edit Comment') || i.includes('Resolve Comment') || i.includes('Delete Comment')), 'View mode should hide Edit/Resolve/Delete Comment entirely');
  await page.locator('.canvas-contextmenu-backdrop').click({ position: { x: 5, y: 5 } });
  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);

  // --- Clean up the "view mode check" comment above before starting
  // a fresh section -- otherwise it'd sit alongside every comment
  // added below and throw off the plain single-comment counts the
  // filter-tab assertions rely on. ---
  await page.click('#toolbar-comments');
  await page.waitForSelector('#comments-panel:not(.hidden)');
  while ((await page.locator('.comment-item').count()) > 0) {
    await page.locator('.comment-actions button', { hasText: 'Delete' }).first().click();
    await page.waitForTimeout(150);
  }
  await page.click('#comments-close');

  // --- Task #138: an @mention in a comment's own text renders as a
  // highlighted span, not just plain text. ---
  await refocus(page);
  await page.keyboard.press('Control+a');
  await page.keyboard.press('Backspace');
  await page.keyboard.type('hello world');
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // "hello"
  await page.click('#toolbar-add-comment');
  await page.waitForSelector('#comment-panel:not(.hidden)');
  await page.fill('#comment-text', 'cc @alice@example.com please take a look');
  await page.click('#comment-insert');
  await page.waitForTimeout(150);
  await page.click('#toolbar-comments');
  await page.waitForSelector('#comments-panel:not(.hidden)');
  const mentionText = await page.locator('.comment-mention').first().textContent();
  assert(mentionText === '@alice@example.com', `expected the mention highlighted as its own span, got ${JSON.stringify(mentionText)}`);
  const fullCommentText = await page.locator('.comment-text').first().textContent();
  assert(fullCommentText === 'cc @alice@example.com please take a look', `expected the mention span to still read as part of the comment's own full text, got ${JSON.stringify(fullCommentText)}`);

  // --- Task #137: filter tabs. All starts active and shows
  // everything; Open/Resolved split on Comment.Resolved; To Me (with
  // nobody signed in, the normal case for this e2e run -- there's no
  // live docstore/auth server here) matches nothing at all, rather
  // than either everything or throwing, since filterComments' own
  // mentionsUser never matches an empty "who am I". ---
  assert(await page.locator('#comments-filter-all').evaluate(el => el.classList.contains('active')), 'expected All to start as the active filter tab');
  assert(await page.locator('.comment-item').count() === 1, 'expected the one comment under the default All filter');

  await page.click('#comments-filter-resolved');
  await page.waitForTimeout(150);
  assert(await page.locator('#comments-filter-resolved').evaluate(el => el.classList.contains('active')), 'expected Resolved to become the active tab');
  assert(!(await page.locator('#comments-filter-all').evaluate(el => el.classList.contains('active'))), 'expected All to lose active once Resolved is picked');
  assert((await page.locator('#comments-list').textContent())!.includes('No comments match this filter'), 'expected the still-open comment hidden under Resolved');

  await page.click('#comments-filter-open');
  await page.waitForTimeout(150);
  assert(await page.locator('.comment-item').count() === 1, 'expected the still-open comment to show under Open');

  await page.click('#comments-filter-tome');
  await page.waitForTimeout(150);
  assert((await page.locator('#comments-list').textContent())!.includes('No comments match this filter'), 'expected To Me to match nothing with nobody signed in');

  await page.click('#comments-filter-all');
  await page.waitForTimeout(150);
  assert(await page.locator('.comment-item').count() === 1, 'expected All to show the comment again');
  await page.click('#comments-close');

  // --- Rich comment text (task: rich comment text): @me/@here,
  // #<N> cross-reference, **bold**/_italic_/~~strikethrough~~, and a
  // Markdown/auto-linked URL each render as their own distinctly
  // classed span/link rather than literal source characters. Cleans up
  // the mention-test comment above first (never deleted there) --
  // #<N> resolves against the document's own 1-based comment position
  // (mention.go's own CommentSegments doc comment), so a stray earlier
  // comment left in place would make "#1" below resolve to the wrong
  // target. ---
  await page.click('#toolbar-comments');
  await page.waitForSelector('#comments-panel:not(.hidden)');
  while ((await page.locator('.comment-item').count()) > 0) {
    await page.locator('.comment-actions button', { hasText: 'Delete' }).first().click();
    await page.waitForTimeout(150);
  }
  await page.click('#comments-close');

  box = (await canvas.boundingBox())!;
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('first target');
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // "first"
  await page.click('#toolbar-add-comment');
  await page.waitForSelector('#comment-panel:not(.hidden)');
  await page.fill('#comment-text', 'the original point');
  await page.click('#comment-insert');
  await page.waitForTimeout(150);

  await page.keyboard.press('End');
  await page.keyboard.type(' second target');
  await page.keyboard.press('Home');
  await page.keyboard.press('End');
  for (let i = 0; i < 6; i++) await page.keyboard.press('Shift+ArrowLeft'); // "target"
  await page.click('#toolbar-add-comment');
  await page.waitForSelector('#comment-panel:not(.hidden)');
  await page.fill('#comment-text', 'cc @me and @here, see #1: **bold** _italic_ ~~struck~~ [the spec](https://example.com/spec) and https://example.com/bare.');
  await page.click('#comment-insert');
  await page.waitForTimeout(150);

  await page.click('#toolbar-comments');
  await page.waitForSelector('#comments-panel:not(.hidden)');
  await page.click('#comments-filter-all');
  await page.waitForTimeout(150);

  // A stray earlier comment ("cc @alice@example.com...", the mention
  // test above -- never deleted, still listed) means this can't assume
  // a fixed index; matching on this block's own distinctive text is
  // robust regardless of how many other comments already exist.
  const secondItem = page.locator('.comment-item').filter({ hasText: 'struck' });
  assert((await secondItem.locator('.comment-mention-me').first().textContent()) === '@me', 'expected @me highlighted as its own mention span');
  assert((await secondItem.locator('.comment-mention-here').first().textContent()) === '@here', 'expected @here highlighted as its own mention span');
  assert((await secondItem.locator('.comment-bold').first().textContent()) === 'bold', 'expected **bold** rendered as its own bold span with markers stripped');
  assert((await secondItem.locator('.comment-italic').first().textContent()) === 'italic', 'expected _italic_ rendered as its own italic span with markers stripped');
  assert((await secondItem.locator('.comment-strike').first().textContent()) === 'struck', 'expected ~~struck~~ rendered as its own strikethrough span with markers stripped');
  const linkSpans = secondItem.locator('.comment-link');
  assert(await linkSpans.count() === 2, `expected two .comment-link spans (Markdown link + bare URL), got ${await linkSpans.count()}`);
  assert((await linkSpans.nth(0).textContent()) === 'the spec', 'expected the Markdown link\'s own label text, not its URL');
  assert((await linkSpans.nth(1).textContent()) === 'https://example.com/bare', 'expected the bare URL auto-linked with its own trailing period trimmed off');
  const refText = await secondItem.locator('.comment-ref').first().textContent();
  assert(refText === '#1', `expected #1 rendered as its own ref span, got ${JSON.stringify(refText)}`);

  // --- Clicking a #ref reveals the referenced comment (switches to
  // the All filter, same as revealComment) without also firing the
  // surrounding text's own "jump to my own anchor" click. ---
  await page.click('#comments-filter-resolved');
  await page.waitForTimeout(150);
  await page.click('#comments-filter-all');
  await page.waitForTimeout(150);
  state = await docState(page);
  const selBeforeRefClick = field(state, 'sel');
  await secondItem.locator('.comment-ref').first().click();
  await page.waitForTimeout(150);
  assert(await page.locator('#comments-filter-all').evaluate(el => el.classList.contains('active')), 'expected the #ref click to switch to (or keep) the All filter tab');
  state = await docState(page);
  assert(field(state, 'sel') === selBeforeRefClick, `expected the #ref click to leave the document selection untouched, was ${selBeforeRefClick} now ${field(state, 'sel')}`);

  // --- Clicking a link span opens its own href, the same
  // window.open("_blank", "noopener") pattern the canvas's own Open
  // Link context-menu action already uses (window.open stubbed rather
  // than letting headless Chromium spawn a real popup tab). ---
  await page.evaluate(() => {
    (window as unknown as { __openedURL: string | null }).__openedURL = null;
    window.open = (url?: string | URL) => {
      (window as unknown as { __openedURL: string | null }).__openedURL = String(url);
      return null;
    };
  });
  await secondItem.locator('.comment-link').first().click();
  await page.waitForTimeout(150);
  let openedURL = await page.evaluate(() => (window as unknown as { __openedURL: string | null }).__openedURL);
  assert(openedURL === 'https://example.com/spec', `expected clicking the Markdown link span to open its own href, got ${openedURL}`);

  await secondItem.locator('.comment-link').nth(1).click();
  await page.waitForTimeout(150);
  openedURL = await page.evaluate(() => (window as unknown as { __openedURL: string | null }).__openedURL);
  assert(openedURL === 'https://example.com/bare', `expected clicking the bare-URL link span to open its own (trimmed) href, got ${openedURL}`);

  // Clean up before the hover-tooltip section below, which assumes a
  // fresh document/comment state of its own.
  for (const btn of ['Delete', 'Delete']) {
    await page.locator('.comment-actions button', { hasText: btn }).first().click();
    await page.waitForTimeout(150);
  }
  await page.click('#comments-close');

  // --- Hover tooltip + click-to-reveal (task #139). Fresh document,
  // fresh comment: "hover me" (indices 0-8) gets commented. ---
  // Re-fetch box: task #222's own fix made hover/click-triggered
  // popups require real proximity to the actual character they're
  // about (not just whichever one HitTest's own always-snaps-
  // somewhere search resolved to, however far away), so the mouse
  // coordinates below need to be accurate -- and the canvas's own
  // on-page position can genuinely shift between this test's initial,
  // page-load-time box measurement and here, this many comment-panel-
  // opening/closing scenarios later.
  box = (await canvas.boundingBox())!;
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('hover me please');
  await page.keyboard.press('Home');
  for (let i = 0; i < 8; i++) await page.keyboard.press('Shift+ArrowRight'); // "hover me"
  await page.click('#toolbar-add-comment');
  await page.waitForSelector('#comment-panel:not(.hidden)');
  await page.fill('#comment-text', 'a hover-tooltip comment');
  await page.click('#comment-insert');
  await page.waitForTimeout(150);

  // Hovering the commented text shows its own preview tooltip -- x+130,
  // not x+100: CommentAt uses the same "immediately before pos"
  // convention LinkAt does, so hovering right at the document's very
  // start (idx=0) reports no comment even though "hover me" begins
  // there (CommentAt's own pos<=0 guard) -- x+130 lands safely inside
  // the commented range instead of right on its own leading edge.
  await page.mouse.move(box.x + 130, box.y + 100); // inside "hover me"
  await page.waitForSelector('#comment-preview:not(.hidden)');
  assert(
    (await page.locator('#comment-preview').textContent()) === 'a hover-tooltip comment',
    'the hover tooltip should show the commented range\'s own text',
  );
  // ...and moving off it hides the tooltip again.
  await page.mouse.move(box.x + 400, box.y + 100); // well past "please" -- plain, uncommented text
  await page.waitForSelector('#comment-preview.hidden', { state: 'hidden' });

  // Clicking the commented text reveals it in the sidebar -- switching
  // to the All filter first even under a mismatched tab: force the
  // Resolved tab active (this comment isn't resolved, so it wouldn't
  // otherwise show there) to actually exercise that switch, rather
  // than relying on whatever tab an earlier test block happened to
  // leave selected.
  await page.click('#toolbar-comments');
  await page.waitForSelector('#comments-panel:not(.hidden)');
  await page.click('#comments-filter-resolved');
  await page.waitForTimeout(150);
  assert(await hasActiveClass(page, '#comments-filter-resolved'), 'Resolved should be active ahead of the click-to-reveal check');
  await page.click('#comments-close');
  await refocus(page);
  assert(await page.locator('#comments-panel').isHidden(), 'the comments panel should start closed for this click-to-reveal check');
  box = (await canvas.boundingBox())!; // see the fresh-box comment above
  await page.mouse.click(box.x + 130, box.y + 100); // inside "hover me" again
  await page.waitForSelector('#comments-panel:not(.hidden)');
  assert(await hasActiveClass(page, '#comments-filter-all'), 'revealing a comment should switch to the All filter so it\'s actually visible');
  const revealed = page.locator('.comment-item', { hasText: 'a hover-tooltip comment' });
  assert(await revealed.count() === 1, 'the revealed comment should be in the (now All-filtered) list');
  const commentItemID = await revealed.first().getAttribute('id');
  assert(commentItemID !== null && commentItemID.startsWith('comment-item-'), 'each rendered comment item should carry a comment-item-<id> id, got: ' + commentItemID);
  assert(await revealed.first().evaluate(el => el.getBoundingClientRect().top >= 0 && el.getBoundingClientRect().top < window.innerHeight), 'ScrollIntoView should have brought the revealed comment into the viewport');
  await page.click('#comments-close');

  report(errors);
  await browser.close();
})();
