// verify_guard.ts drives task #164's own double-fire guards end to
// end: the Link/Insert Table panels' own capture-at-open behavior
// (link.go/table.go, guard.go's clampInt) -- a non-modal panel stays
// open while the canvas underneath is still clickable, so committing
// it must act on the selection/cursor that was live when it *opened*,
// not wherever the live cursor has since drifted to -- and the
// tryBeginAsync/endAsync re-entrancy guard itself (guard.go), proven
// against documentmanager.go's own duplicateDocument: firing the same
// action twice back-to-back (bypassing the context menu's own
// close-on-click, which would otherwise make a second real click
// impossible) must produce exactly one duplicate, not two.
import { assert, docState, field, clearDoc, clickCanvas, menuItem, resetScroll, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;

  // --- Link panel: openLinkPanel captures the selection live when it
  // opens (ed.linkPanelLo/linkPanelHi); commitLinkPanel must restore
  // that onto the document before calling InsertLink, not use
  // whatever the cursor has since moved to by clicking elsewhere on
  // the still-clickable canvas underneath. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('Hello');
  await page.keyboard.press('Enter');
  await page.keyboard.type('foo');
  await resetScroll(page, canvas);

  // Select all of "Hello" (row 0, y=96 -- the same topMargin this
  // suite's sibling files already rely on, see verify_layout.ts's own
  // doc comment on Y = topMargin + rowIndex*lineHeight).
  await clickCanvas(canvas, 10, 96);
  await page.keyboard.press('Home');
  await page.keyboard.press('Shift+End');

  await page.click('#toolbar-link');
  await page.waitForSelector('#link-panel:not(.hidden)');
  assert(await page.inputValue('#link-label') === 'Hello',
    `openLinkPanel should prefill the label from the live selection, got ${JSON.stringify(await page.inputValue('#link-label'))}`);

  // Click into "foo" (row 1, y=118) -- the panel is non-modal, so this
  // must both move the live cursor AND leave the panel open.
  await clickCanvas(canvas, 10, 118);
  assert(!(await page.locator('#link-panel').evaluate(el => el.classList.contains('hidden'))),
    'clicking the canvas underneath a non-modal panel should not close it');

  await page.fill('#link-href', 'https://example.com/original');
  await page.click('#link-insert');
  await page.waitForTimeout(150);

  let state = await docState(page);
  assert(field(state, 'text') === 'Hello\nfoo',
    `InsertLink should replace the originally-selected "Hello" with itself (same text), not insert a second copy wherever the cursor had drifted to, got text=${JSON.stringify(field(state, 'text'))}`);

  // selHref is only populated with an actual (non-collapsed)
  // selection (updateDebugState's own FmtAt(lo) call) -- re-select
  // each word rather than just collapsing the cursor into it.
  await clickCanvas(canvas, 10, 96);
  await page.keyboard.press('Home');
  await page.keyboard.press('Shift+End');
  state = await docState(page);
  assert(field(state, 'selHref') === 'https://example.com/original',
    `"Hello" (where the panel was opened) should carry the new link, got selHref=${JSON.stringify(field(state, 'selHref'))}`);

  await clickCanvas(canvas, 10, 118);
  await page.keyboard.press('Home');
  await page.keyboard.press('Shift+End');
  state = await docState(page);
  assert(!field(state, 'selHref'),
    `"foo" (where the cursor drifted to while the panel sat open) should carry no link, got selHref=${JSON.stringify(field(state, 'selHref'))}`);

  // --- Insert Table panel: same capture-at-open contract
  // (tablePanelCursor) -- proven here via block order rather than
  // exact cursor offset, since InsertTable keys off which *line* the
  // cursor sits on (model/blocks.go's LineContaining), not the exact
  // character offset within it. Capturing the "MARK1" line and then
  // drifting to "MARK2" before committing must insert the table
  // relative to "MARK1"'s own line, landing before MARK2 in block
  // order -- landing after it (regression: 'paragraph,paragraph,
  // tableCell,paragraph') would mean the live, drifted-to cursor won
  // instead. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('MARK1');
  await page.keyboard.press('Enter');
  await page.keyboard.type('MARK2');
  await resetScroll(page, canvas);

  await clickCanvas(canvas, 10, 96); // MARK1's row
  await page.click('#toolbar-insert-table');
  await page.waitForSelector('#table-panel:not(.hidden)');

  await clickCanvas(canvas, 10, 118); // MARK2's row -- panel stays open
  assert(!(await page.locator('#table-panel').evaluate(el => el.classList.contains('hidden'))),
    'clicking the canvas underneath a non-modal panel should not close it');

  await page.fill('#table-rows', '1');
  await page.fill('#table-cols', '1');
  await page.click('#table-insert');
  await page.waitForTimeout(150);

  state = await docState(page);
  assert(field(state, 'blocks') === 'paragraph,tableCell,paragraph,paragraph',
    `Insert Table should land relative to the cursor captured when the panel opened (MARK1's own line), got blocks=${field(state, 'blocks')}`);

  // --- tryBeginAsync/endAsync: firing duplicateDocument twice back-
  // to-back (documentmanager.go, guard key "doc-duplicate") must only
  // duplicate once. The context menu's own Duplicate button normally
  // closes the menu (and so removes itself from the DOM) the instant
  // it's clicked, making a genuine second UI click impossible -- this
  // reaches the still-attached JS element reference directly to fire
  // its own click listener a second time regardless, the same "two
  // overlapping calls queued up before the first async op lands"
  // shape a truly fast double-click would produce.
  //
  // Needs the IndexedDB backend, not this suite's default
  // LocalStorage: LocalStorageAdapter's Save is a synchronous browser
  // call with no channel/Await for the Go scheduler to ever suspend
  // on, so "go func(){ ...; defer endAsync(...) }()" runs to full
  // completion (including endAsync) inline, within the very same
  // scheduler turn that dispatched the first click, before a second,
  // separately-dispatched click's own tryBeginAsync ever runs -- there
  // is no actual window for two calls to overlap, so both fully
  // succeed in sequence and the guard (correctly) never has anything
  // to reject. IndexedDBAdapter's Save genuinely suspends the
  // goroutine on a request's own onsuccess event (a real trip through
  // the browser's task queue), which is exactly the overlap window
  // this guard exists for -- reproduced here by setting appConfig's
  // own storageBackend (config.go's configStorageKey) before a reload,
  // the same pre-seed-then-reload shape verify_identity.ts's own
  // #auth_token fragment case uses. ---
  await page.evaluate(() => {
    localStorage.setItem('ondesign-editor-config', JSON.stringify({ storageBackend: 'indexeddb' }));
  });
  await page.reload({ waitUntil: 'networkidle' });
  await page.waitForTimeout(800);

  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('Guard test doc');
  await page.waitForTimeout(1700); // autosave debounce, so the doc manager lists it

  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-open');
  await page.waitForSelector('.docmanager-card');
  assert(await page.locator('.docmanager-card').count() === 1,
    `expected 1 listed document before duplicating, got ${await page.locator('.docmanager-card').count()}`);

  await page.locator('.docmanager-card').first().click({ button: 'right' });
  await menuItem(page.locator('#docmanager-contextmenu'), 'Duplicate').waitFor();
  await page.evaluate(() => {
    const btns = Array.from(document.querySelectorAll('#docmanager-contextmenu button'));
    const dup = btns.find(b => b.textContent?.includes('Duplicate')) as HTMLButtonElement;
    dup.click();
    dup.click(); // fired again immediately, well before the first Save could land
  });
  await page.waitForTimeout(1000); // let both the guarded (no-op) and the real Save settle
  assert(await page.locator('.docmanager-card').count() === 2,
    `two back-to-back Duplicate clicks should still only produce 1 duplicate (2 documents total), got ${await page.locator('.docmanager-card').count()}`);

  // The guard must release once that first duplicate's own Save
  // completed -- a later, genuinely separate Duplicate still works.
  await page.locator('.docmanager-card').first().click({ button: 'right' });
  await menuItem(page.locator('#docmanager-contextmenu'), 'Duplicate').waitFor();
  await menuItem(page.locator('#docmanager-contextmenu'), 'Duplicate').click();
  await page.waitForFunction(() => document.querySelectorAll('.docmanager-card').length === 3);
  assert(await page.locator('.docmanager-card').count() === 3,
    `the guard should release after the first duplicate finished, allowing a later one, got ${await page.locator('.docmanager-card').count()}`);

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
