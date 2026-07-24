// verify_hyphenation.ts drives task #97's own word-lookahead end to
// end, redesigned to be on-request and scoped to whatever text was
// selected when "Hyphenate" was invoked (CharFormat.Hyphenatable, see
// that field's own doc comment in model/document.go) rather than a
// single always-on document-wide toggle: #doc-state's own hyphens
// field (a count of the current redraw's Layout.Hyphens, editor/
// layout.go's own soft, computed-at-layout-time break points)
// confirms a long English word narrowed into a tight column only
// actually gets a hyphenated break once its own text has been marked
// via the canvas context menu's "Hyphenate" action -- never
// automatically, and never for text that was never selected when
// Hyphenate was clicked, even if it overflows its own row just as
// badly. Right-clicking inside an already-live selection (and
// clicking a context-menu item) keeps that selection live -- the same
// "still-live selection" behavior verify_canvascontextmenu.ts's own
// Bold coverage already relies on -- so this never needs to re-select
// between marking a range Hyphenatable and reading the result back.
import { assert, docState, field, clearDoc, clickCanvas, menuItem, refocus, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  const menu = page.locator('.canvas-contextmenu');
  const longWords = 'some text internationalization and more internationalization words extraordinary communication';

  // selectRange selects [lo, hi) of the current (single-block, no hard
  // line breaks) document from scratch. This app's own Home moves to
  // the *current visual row's* own start, not the document's (no
  // Ctrl+Home "go to document start" binding exists) -- verify_editing.ts's
  // own "aa\nbb\ncc" test reaches row 0 with two ArrowUps because each
  // of its three rows is its own hard-broken logical line, a 1:1 row
  // count known in advance. longWords has no hard breaks at all, so
  // under the narrowed 4-column layout it soft-wraps across however
  // many visual rows its width happens to produce -- an unknown count,
  // so ArrowUp is pressed a generous 20 times (clamps harmlessly at row
  // 0 once there) rather than a guessed fixed number, before Home lands
  // on true position 0, then ArrowRight lo times to reach the range's
  // own start, then Shift+ArrowRight the rest of the way. refocus() is
  // required immediately before this any time the previous action was
  // a button click (toolbar or context-menu) that stole DOM focus from
  // the hidden input capturing these key events. selectChars(count) is
  // just the common case, selectRange(0, count).
  const selectRange = async (lo: number, hi: number) => {
    await refocus(page);
    for (let i = 0; i < 20; i++) await page.keyboard.press('ArrowUp');
    await page.keyboard.press('Home');
    for (let i = 0; i < lo; i++) await page.keyboard.press('ArrowRight');
    for (let i = 0; i < hi - lo; i++) await page.keyboard.press('Shift+ArrowRight');
    const state = await docState(page);
    assert(field(state, 'sel') === `${lo}-${hi}`, `selectRange(${lo}, ${hi}) should select [${lo}, ${hi}), got sel=${field(state, 'sel')}`);
  };
  const selectChars = (count: number) => selectRange(0, count);

  // rightClickAtCursor right-clicks the canvas at the current cursor's
  // own position (docState's cursorX/cursorY, the same document-space
  // coordinates canvas.click positions already use -- see
  // verify_comments.ts's own "Edit via the canvas context menu" case)
  // -- landing inside whatever range was just selected, since
  // Shift+ArrowRight leaves the cursor sitting at the selection's own
  // end, unlike a fixed hand-picked (x, y) that only happens to fall
  // inside a selection anchored at the document's own start.
  const rightClickAtCursor = async () => {
    const state = await docState(page);
    const cx = parseFloat(field(state, 'cursorX')!);
    const cy = parseFloat(field(state, 'cursorY')!);
    await canvas.click({ position: { x: cx + 2, y: cy - 5 }, button: 'right' });
    await page.waitForSelector('.canvas-contextmenu');
  };

  // --- Not always active: narrowing a long, unhyphenated document to
  // 4 columns still forces at least one row to overflow, but with
  // nothing ever marked Hyphenatable, layoutDocument falls all the way
  // back to the plain character-level wrap -- hyphens stays 0. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type(longWords);
  await page.click('#toolbar-columns-4');
  await page.waitForTimeout(150);
  let state = await docState(page);
  assert(field(state, 'hyphens') === '0', `expected no hyphenation with nothing marked Hyphenatable yet, got hyphens=${field(state, 'hyphens')}`);

  // --- On request: selecting the text and invoking "Hyphenate" from
  // the canvas context menu marks it, and the very next redraw
  // actually uses a hyphenated break where the plain wrap used to
  // land. ---
  await selectChars(longWords.length);
  state = await docState(page);
  assert(field(state, 'selHyphenatable') === 'false', 'freshly-typed text should not start out Hyphenatable');

  await rightClickAtCursor();
  const items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Hyphenate')), `expected a Hyphenate item with a real selection, got ${JSON.stringify(items)}`);
  await menuItem(menu, 'Hyphenate').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'selHyphenatable') === 'true', 'Hyphenate from the context menu should mark the (still-live) selection Hyphenatable');
  const hyphenatedCount = parseInt(field(state, 'hyphens')!, 10);
  assert(hyphenatedCount > 0, `expected at least one hyphenated break once the narrowed text was marked Hyphenatable, got hyphens=${field(state, 'hyphens')}`);

  // --- Toggling again on the same (still-live, already-Hyphenatable)
  // selection turns it back off, the same first-character-decides
  // toggle rule Bold/Italic/etc. already use. ---
  await rightClickAtCursor();
  await menuItem(menu, 'Hyphenate').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'hyphens') === '0', `expected hyphens back to 0 after toggling Hyphenate back off, got hyphens=${field(state, 'hyphens')}`);

  // --- Scoped to selected text: hyphenating only the document's first
  // half leaves an equally-overflowing second half on the plain
  // character wrap, not hyphenated just because *some* text nearby
  // is. ---
  await clearDoc(page, box);
  await page.keyboard.type(longWords + ' ' + longWords);
  await page.click('#toolbar-columns-4');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'hyphens') === '0', `expected no hyphenation before marking anything, got hyphens=${field(state, 'hyphens')}`);

  // Select just the first copy of longWords (position 0 through its
  // own length).
  await selectChars(longWords.length);
  await rightClickAtCursor();
  await menuItem(menu, 'Hyphenate').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  const firstHalfOnly = parseInt(field(state, 'hyphens')!, 10);
  assert(firstHalfOnly > 0, `expected the marked first half to hyphenate, got hyphens=${field(state, 'hyphens')}`);

  // Now mark just the still-unmarked second copy (skipping the space
  // separator at position longWords.length) and confirm hyphens goes
  // up further -- proving the second copy really was contributing
  // nothing before this. Deliberately NOT re-selecting the whole
  // document here: ToggleSelectionFormatAllCursors decides direction
  // from the *first* selected character (the same rule Bold/Italic
  // use), so a selection starting at position 0 -- already
  // Hyphenatable from the step above -- would toggle everything back
  // OFF instead of extending it onto the second copy.
  await selectRange(longWords.length + 1, longWords.length * 2 + 1);
  await rightClickAtCursor();
  await menuItem(menu, 'Hyphenate').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  const wholeDocument = parseInt(field(state, 'hyphens')!, 10);
  assert(wholeDocument > firstHalfOnly, `expected marking the second copy too to add more hyphenated breaks (had ${firstHalfOnly}, now ${wholeDocument})`);

  await page.click('#toolbar-columns-1');

  // --- No selection: the context menu offers no Hyphenate item at all
  // (ToggleSelectionFormatAllCursors would just be a no-op anyway). ---
  await clearDoc(page, box);
  await page.keyboard.type('short');
  await canvas.click({ position: { x: 250, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  const noSelItems = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(!noSelItems.some(i => i.includes('Hyphenate')), `expected no Hyphenate item with no selection, got ${JSON.stringify(noSelItems)}`);
  await page.locator('.canvas-contextmenu-backdrop').click({ position: { x: 5, y: 5 } });
  await page.waitForSelector('.canvas-contextmenu button', { state: 'hidden' });

  // --- Settings panel no longer carries a Hyphenation toggle at all
  // -- the whole point of this redesign. ---
  await page.click('#toolbar-settings');
  assert(await page.locator('#settings-hyphenation-enabled').count() === 0, 'the Settings panel should no longer have a Hyphenation checkbox');
  await page.click('#settings-close');

  await browser.close();
  report(errors);
})().catch(err => {
  console.error(err);
  process.exit(1);
});
