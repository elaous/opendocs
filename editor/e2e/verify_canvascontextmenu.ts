// verify_canvascontextmenu.ts drives the canvas/editor surface's own
// right-click context menu end to end (task #112,
// canvascontextmenu.go): a right-click inside an existing selection
// keeps it (rather than collapsing it out from under the menu, the
// bug this file's own setup once caught -- see main.gox's OnMouseDown
// doc comment for why mousedown has to ignore non-primary buttons),
// one outside it moves the cursor there instead, the text menu's own
// actions (Bold/Select All/Link.../Open Link when the click landed on
// one) reach the same functions the toolbar already exposes, and the
// image menu's own actions (Float/Wrap/Delete Image) do too --
// including that Delete Image really removes the image's own block
// and nothing else (deleteImageBlock's own bug, also caught by this
// file's original manual smoke test before this real one existed).
//
// Also covers task #133's Edit/View mode toggle (the toolbar's own
// disabled-controls state plus the context menu's mode-gated item
// set) and its own Copy/Cut/Paste/Paste as text/Define/Search/
// Translate/Clear context-menu actions (clipboard.go), including
// pasting a URL over a selection turning it into a link.
import { assert, docState, field, clearDoc, clickCanvas, menuItem, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  const menu = page.locator('.canvas-contextmenu');

  // --- Right-click inside a selection keeps it; the text menu's
  // actions act on it. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('hello world');
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // select "hello"
  let state = await docState(page);
  assert(field(state, 'sel') === '0-5', `expected "hello" selected before right-click, got sel=${field(state, 'sel')}`);

  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  state = await docState(page);
  assert(field(state, 'sel') === '0-5', `right-clicking inside the selection should keep it, got sel=${field(state, 'sel')}`);
  let items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Bold')) && items.some(i => i.includes('Select All')) && items.some(i => i.includes('Add Link')),
    `expected the text menu's own items, got ${JSON.stringify(items)}`);
  assert(!items.some(i => i.includes('Open Link')), 'no link under the cursor, so Open Link should not be offered');
  assert(!items.some(i => i.includes('Float:')), 'a text click should not offer the image menu');

  await menuItem(menu, 'Bold').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'selBold') === 'true', `Bold from the context menu should apply to the (still-live) selection, got selBold=${field(state, 'selBold')}`);
  assert(await page.locator('.canvas-contextmenu button').count() === 0, 'the menu should close itself after an action');

  // --- Task #155's own "Add Cursors to Line Ends" item: only offered
  // with a real selection, and reaches the same AddCursorsToLineEnds
  // the keyboard shortcut does. ---
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // re-select "hello"
  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Add Cursors to Line Ends')), `expected the Add Cursors to Line Ends item with a real selection, got ${JSON.stringify(items)}`);
  await menuItem(menu, 'Add Cursors to Line Ends').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  // "hello world" is one logical line (no '\n' anywhere in it), so even
  // though only "hello" (0-5) was selected, the cursor lands at the
  // *line's* own end (11) -- the same line-granularity (not selection-
  // boundary) behavior TestAddCursorsToLineEndsSingleLineCollapsesToItsEnd
  // covers natively.
  assert(field(state, 'cursors') === '11-11', `the context menu item collapsed to one cursor at "hello world"'s own line end, got cursors=${field(state, 'cursors')}`);

  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(!items.some(i => i.includes('Add Cursors to Line Ends')), `expected no Add Cursors to Line Ends item with no selection (cursor collapsed by the previous action), got ${JSON.stringify(items)}`);
  await page.locator('.canvas-contextmenu-backdrop').click({ position: { x: 5, y: 5 } });
  await page.waitForSelector('.canvas-contextmenu button', { state: 'hidden' });

  // --- Task #156's own "Select All Occurrences" item. ---
  await clearDoc(page, box);
  await page.keyboard.type('cat dog cat');
  await page.keyboard.press('Home');
  for (let i = 0; i < 3; i++) await page.keyboard.press('Shift+ArrowRight'); // selects the first "cat"
  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Select All Occurrences')), `expected the Select All Occurrences item with a real selection, got ${JSON.stringify(items)}`);
  await menuItem(menu, 'Select All Occurrences').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'cursors') === '0-3,8-11', `the context menu item selected both "cat"s, got cursors=${field(state, 'cursors')}`);

  // --- Right-click outside the selection collapses it there instead
  // (a plain click's own effect, matching OnMouseDown). ---
  await canvas.click({ position: { x: 250, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  state = await docState(page);
  const [lo, hi] = field(state, 'sel')!.split('-').map(Number);
  assert(lo === hi, `right-clicking outside the old selection should collapse it to a plain cursor, got sel=${field(state, 'sel')}`);
  assert(lo! > 5, `the collapsed cursor should land near the click (past "hello"), got sel=${field(state, 'sel')}`);
  // An explicit corner position, not a bare click -- the backdrop's
  // own default click point is the *viewport's* center, which the
  // menu itself (anchored near the right-click, `min-width: 10em` and
  // no white-space:nowrap) can grow into and occlude, especially with
  // each item's own icon ligature name showing as literal fallback
  // text rather than a small glyph whenever the icon font hasn't
  // loaded (as in this suite's own sandboxed CI browser -- see
  // docs/ROADMAP.md's own "Toolbar/menu icons" entry).
  await page.locator('.canvas-contextmenu-backdrop').click({ position: { x: 5, y: 5 } });
  await page.waitForSelector('.canvas-contextmenu button', { state: 'hidden' });

  // --- Select All from the context menu. ---
  await canvas.click({ position: { x: 250, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Select All').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'sel') === `0-${field(state, 'text')!.length}`,
    `Select All from the context menu should select the whole document, got sel=${field(state, 'sel')} text=${JSON.stringify(field(state, 'text'))}`);

  // --- Add Link: opens the same Insert Link dialog the toolbar button
  // does (labeled "Add Link" here since Select All above left the
  // whole document selected, and this right-click at the very start
  // of it stays inside that selection -- the same "right-click inside
  // a selection keeps it" behavior this file's own first block
  // already covers). ---
  await canvas.click({ position: { x: 10, y: 10 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Add Link').click();
  assert(await page.locator('#link-panel').isVisible(), 'Add Link from the context menu should open the Insert Link dialog');
  await page.click('#link-cancel');
  assert(await page.locator('#link-panel').isHidden(), 'Cancel closed the dialog without inserting anything');

  // --- Open Link: shows up only over an actual link, and really opens
  // the href (window.open is stubbed rather than letting headless
  // Chromium try to spawn a real popup tab). ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('hello world');
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // select "hello"
  await page.click('#toolbar-link');
  await page.fill('#link-href', 'https://example.com/hello');
  await page.click('#link-insert');
  await page.waitForSelector('#link-panel', { state: 'hidden' });

  await page.evaluate(() => {
    (window as unknown as { __openedURL: string | null }).__openedURL = null;
    window.open = (url?: string | URL) => {
      (window as unknown as { __openedURL: string | null }).__openedURL = String(url);
      return null;
    };
  });
  // linkAt(idx) (linkmodel.go) checks the character just *before* idx --
  // the same convention the hover-preview e2e coverage already has to
  // work around (verify_editing.ts) -- so the click needs to resolve to
  // an index solidly inside "hello"'s own [0, 5) run, not its very start
  // (idx 0, where hit-testing's nearest-pixel snapping can easily land):
  // place the cursor at index 3 first and click its own on-screen
  // position rather than guessing canvas pixels.
  await page.keyboard.press('Home');
  for (let i = 0; i < 3; i++) await page.keyboard.press('ArrowRight');
  state = await docState(page);
  const linkX = box.x + parseInt(field(state, 'cursorX')!, 10);
  const linkY = box.y + parseInt(field(state, 'cursorY')!, 10) + 5;
  await page.mouse.click(linkX, linkY, { button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Open Link')), `expected Open Link over a link, got ${JSON.stringify(items)}`);
  await menuItem(menu, 'Open Link').click();
  await page.waitForTimeout(150);
  const openedURL = await page.evaluate(() => (window as unknown as { __openedURL: string | null }).__openedURL);
  assert(openedURL === 'https://example.com/hello', `Open Link should have opened the link's own href, got ${openedURL}`);

  await canvas.click({ position: { x: 250, y: 20 }, button: 'right' }); // past "world", off the link
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(!items.some(i => i.includes('Open Link')), `expected no Open Link off the link, got ${JSON.stringify(items)}`);
  await page.locator('.canvas-contextmenu-backdrop').click({ position: { x: 5, y: 5 } });
  await page.waitForSelector('.canvas-contextmenu button', { state: 'hidden' });

  // --- Image menu: Float/Wrap/Delete Image. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  const pngB64 = await page.evaluate(() => {
    const c = document.createElement('canvas');
    c.width = 100; c.height = 80;
    const g = c.getContext('2d')!;
    g.fillStyle = 'blue'; g.fillRect(0, 0, 100, 80);
    return c.toDataURL('image/png').split(',')[1]!;
  });
  await page.setInputFiles('#image-file-input', {
    name: 'x.png', mimeType: 'image/png', buffer: Buffer.from(pngB64, 'base64'),
  });
  await page.waitForFunction(() => document.getElementById('doc-state')!.textContent!.includes('image'), null, { timeout: 5000 });
  state = await docState(page);
  assert(field(state, 'blocks') === 'image,paragraph', `expected an image block plus the fresh paragraph after it, got blocks=${field(state, 'blocks')}`);

  await canvas.click({ position: { x: 20, y: 20 }, button: 'right' }); // onto the image's own line
  await page.waitForSelector('.canvas-contextmenu');
  state = await docState(page);
  assert(field(state, 'blocks') === 'image,paragraph', 'right-clicking the image should not itself change the document');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  const wantImageItems = [
    'Download Image',
    'Float: None', 'Float: Left', 'Float: Center', 'Float: Right', 'Wrap: Box', 'Wrap: Contour',
    'Rotate 90°',
    'Crop Top +', 'Crop Top -', 'Crop Right +', 'Crop Right -', 'Crop Bottom +', 'Crop Bottom -', 'Crop Left +', 'Crop Left -',
    'Replace Image…', 'Edit Caption…', 'Delete Image',
  ];
  assert(items.length === wantImageItems.length && wantImageItems.every((w, i) => items[i]!.includes(w)),
    `expected the image-only menu (in order), got ${JSON.stringify(items)}`);
  assert(!items.some(i => i.includes('Reset Crop')), 'Reset Crop should not show up before any crop is applied');

  await menuItem(menu, 'Float: Center').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'imageFloat') === 'center', `Float: Center from the context menu should stick, got imageFloat=${field(state, 'imageFloat')}`);

  await canvas.click({ position: { x: 20, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Wrap: Contour').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'imageWrap') === 'contour', `Wrap: Contour from the context menu should stick, got imageWrap=${field(state, 'imageWrap')}`);

  // --- Rotate: cycles 0 -> 90 -> 180 -> 270 -> 0 (task #108). ---
  for (const want of [90, 180, 270, 0]) {
    await canvas.click({ position: { x: 20, y: 20 }, button: 'right' });
    await page.waitForSelector('.canvas-contextmenu');
    await menuItem(menu, 'Rotate 90°').click();
    await page.waitForTimeout(150);
    state = await docState(page);
    assert(field(state, 'imageRotation') === String(want), `Rotate 90° should cycle to ${want}, got imageRotation=${field(state, 'imageRotation')}`);
  }

  // --- Crop: each +/- click steps one edge by the fixed 5% step, and
  // Reset Crop only shows up once some crop is applied and clears it
  // back to zero on all four edges. ---
  await canvas.click({ position: { x: 20, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Crop Top +').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'imageClipTop') === '0.05', `Crop Top + should step imageClipTop to 0.05, got ${field(state, 'imageClipTop')}`);

  await canvas.click({ position: { x: 20, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Reset Crop')), `expected Reset Crop to show up once a crop is applied, got ${JSON.stringify(items)}`);
  await menuItem(menu, 'Crop Left +').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'imageClipLeft') === '0.05', `Crop Left + should step imageClipLeft to 0.05, got ${field(state, 'imageClipLeft')}`);

  await canvas.click({ position: { x: 20, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Crop Top -').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'imageClipTop') === '0', `Crop Top - should step imageClipTop back to 0, got ${field(state, 'imageClipTop')}`);

  await canvas.click({ position: { x: 20, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Reset Crop').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'imageClipTop') === '0' && field(state, 'imageClipRight') === '0' &&
    field(state, 'imageClipBottom') === '0' && field(state, 'imageClipLeft') === '0',
    `Reset Crop should clear all four edges, got top=${field(state, 'imageClipTop')} right=${field(state, 'imageClipRight')} bottom=${field(state, 'imageClipBottom')} left=${field(state, 'imageClipLeft')}`);

  await canvas.click({ position: { x: 20, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(!items.some(i => i.includes('Reset Crop')), 'Reset Crop should disappear again once back at zero crop');
  await page.locator('.canvas-contextmenu-backdrop').click({ position: { x: 5, y: 5 } });
  await page.waitForSelector('.canvas-contextmenu button', { state: 'hidden' });

  // --- Edit Caption… / Clear Caption (task #158): a Window.Prompt
  // dialog, the same pattern verify_layout.ts's own page-size dialog
  // handler uses -- accept with real text to set a caption, accept
  // with "" (Cancel's own return value too, per Window.Prompt's own
  // doc comment) to confirm that's treated as "no change," then
  // Clear Caption to remove it outright. ---
  state = await docState(page);
  assert(field(state, 'imageCaption') === '', `a freshly-inserted image should start with no caption, got imageCaption=${field(state, 'imageCaption')}`);

  await canvas.click({ position: { x: 20, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(!items.some(i => i.includes('Clear Caption')), 'Clear Caption should not show up before any caption is set');
  const captionDialogHandler = async (d: import('playwright').Dialog) => { await d.accept('A blue rectangle'); };
  page.on('dialog', captionDialogHandler);
  await menuItem(menu, 'Edit Caption…').click();
  await page.waitForTimeout(150);
  page.off('dialog', captionDialogHandler);
  state = await docState(page);
  assert(field(state, 'imageCaption') === 'A blue rectangle', `Edit Caption… should stick, got imageCaption=${field(state, 'imageCaption')}`);

  // A cancelled (or blanked) prompt is a no-op, not a clear.
  const cancelDialogHandler = async (d: import('playwright').Dialog) => { await d.dismiss(); };
  page.on('dialog', cancelDialogHandler);
  await canvas.click({ position: { x: 20, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Edit Caption…').click();
  await page.waitForTimeout(150);
  page.off('dialog', cancelDialogHandler);
  state = await docState(page);
  assert(field(state, 'imageCaption') === 'A blue rectangle', `a cancelled Edit Caption… prompt should leave the caption untouched, got imageCaption=${field(state, 'imageCaption')}`);

  await canvas.click({ position: { x: 20, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Clear Caption')), `expected Clear Caption to show up once a caption is set, got ${JSON.stringify(items)}`);
  await menuItem(menu, 'Clear Caption').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'imageCaption') === '', `Clear Caption should remove the caption, got imageCaption=${field(state, 'imageCaption')}`);

  await canvas.click({ position: { x: 20, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(!items.some(i => i.includes('Clear Caption')), 'Clear Caption should disappear again once the caption is empty');
  await page.locator('.canvas-contextmenu-backdrop').click({ position: { x: 5, y: 5 } });
  await page.waitForSelector('.canvas-contextmenu button', { state: 'hidden' });

  // --- Download Image / Replace Image… (task #119): the "edit with an
  // external editor" round trip -- downloading the current image so it
  // can be edited elsewhere, then picking the edited file back in to
  // replace it in place. Download Image is a real browser download
  // (Playwright's own download event, same pattern verify_export.ts
  // uses for File > Export), not window.open, so no stubbing needed.
  // Replace Image… itself opens image-replace-file-input via a plain
  // Click() -- exercised directly via page.setInputFiles below rather
  // than actually clicking the menu item, the same "skip the native
  // file-picker dialog entirely" shortcut this file's own image-insert
  // setup above already takes with #image-file-input. ---
  await canvas.click({ position: { x: 20, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  const [download] = await Promise.all([
    page.waitForEvent('download'),
    menuItem(menu, 'Download Image').click(),
  ]);
  assert(download.suggestedFilename() === 'image.png',
    `Download Image suggestedFilename() = ${download.suggestedFilename()}, want image.png`);
  state = await docState(page);
  assert(field(state, 'blocks') === 'image,paragraph', 'Download Image should not itself change the document');

  const replacementPngB64 = await page.evaluate(() => {
    const c = document.createElement('canvas');
    c.width = 40; c.height = 20;
    const g = c.getContext('2d')!;
    g.fillStyle = 'lime'; g.fillRect(0, 0, 40, 20);
    return c.toDataURL('image/png').split(',')[1]!;
  });
  await page.setInputFiles('#image-replace-file-input', {
    name: 'edited.png', mimeType: 'image/png', buffer: Buffer.from(replacementPngB64, 'base64'),
  });
  await page.waitForFunction(() => {
    const s = document.getElementById('doc-state')!.textContent || '';
    return /imageFloat=center/.test(s) && /imageWrap=contour/.test(s);
  }, null, { timeout: 5000 });
  state = await docState(page);
  assert(field(state, 'blocks') === 'image,paragraph', `Replace Image… should keep the same block shape, got blocks=${field(state, 'blocks')}`);
  // float/wrap/rotation are whatever the earlier steps in this test
  // left them at (center/contour/0, the Rotate loop's own last step) --
  // confirming they're still exactly that after the replace is the
  // point: ReplaceImageSrc only ever touches ImageSrc/ImageW/ImageH.
  assert(field(state, 'imageFloat') === 'center' && field(state, 'imageWrap') === 'contour' && field(state, 'imageRotation') === '0',
    `Replace Image… should keep float/wrap/rotation, got imageFloat=${field(state, 'imageFloat')} imageWrap=${field(state, 'imageWrap')} imageRotation=${field(state, 'imageRotation')}`);

  await canvas.click({ position: { x: 20, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Delete Image').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'blocks') === 'paragraph',
    `Delete Image should remove the image's own block and keep the paragraph after it, got blocks=${field(state, 'blocks')}`);
  assert(field(state, 'text') === '', `the surviving paragraph should be empty, got text=${JSON.stringify(field(state, 'text'))}`);

  // --- Task #119's own View-mode split: Download Image (read-only)
  // stays offered in View mode, while every mutating image action
  // (including the new Replace Image…) is hidden like the rest of the
  // submenu already is. ---
  await page.setInputFiles('#image-file-input', {
    name: 'y.png', mimeType: 'image/png', buffer: Buffer.from(pngB64, 'base64'),
  });
  await page.waitForFunction(() => document.getElementById('doc-state')!.textContent!.includes('image'), null, { timeout: 5000 });
  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);
  await page.evaluate(() => document.getElementById('editor-hidden-input')!.focus());
  await canvas.click({ position: { x: 20, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.length === 1 && items[0]!.includes('Download Image'),
    `View mode's own image menu should offer only Download Image, got ${JSON.stringify(items)}`);
  await page.locator('.canvas-contextmenu-backdrop').click({ position: { x: 5, y: 5 } });
  await page.waitForSelector('.canvas-contextmenu button', { state: 'hidden' });
  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);
  await page.evaluate(() => document.getElementById('editor-hidden-input')!.focus());

  // --- Task #133: Edit/View mode toggle. View mode disables every
  // mutating toolbar control and narrows the context menu's own item
  // set to the ones docs/ROADMAP.md's own entry lists as available in
  // both modes; typing itself is a no-op. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('view mode text');
  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);
  assert(await page.locator('#toolbar-viewmode').evaluate(el => el.classList.contains('active')),
    'the View mode toggle button should show active once switched on');
  assert(await page.locator('#toolbar-bold').isDisabled(), 'Bold should be disabled in View mode');
  assert(!(await page.locator('#toolbar-find').isDisabled()), 'Find is view-safe and should stay enabled in View mode');

  await page.evaluate(() => document.getElementById('editor-hidden-input')!.focus());
  await page.keyboard.type('SHOULD_NOT_APPEAR');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(!field(state, 'text')!.includes('SHOULD_NOT_APPEAR'), 'typing in View mode should be a no-op');

  await page.keyboard.press('Home');
  for (let i = 0; i < 4; i++) await page.keyboard.press('Shift+ArrowRight'); // select "view"
  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Copy')) && items.some(i => i.includes('Select All')) &&
    items.some(i => i.includes('Define')) && items.some(i => i.includes('Search')) &&
    items.some(i => i.includes('Add Link')) && items.some(i => i.includes('Clear')),
    `expected View mode's own always-available items, got ${JSON.stringify(items)}`);
  assert(!items.some(i => i.includes('Bold')) && !items.some(i => i.includes('Cut')) &&
    !items.some(i => i.includes('Paste')) && !items.some(i => i.includes('Translate')),
    `View mode should hide every Edit-only item, got ${JSON.stringify(items)}`);
  await page.locator('.canvas-contextmenu-backdrop').click({ position: { x: 5, y: 5 } });
  await page.waitForSelector('.canvas-contextmenu button', { state: 'hidden' });

  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);
  assert(!(await page.locator('#toolbar-viewmode').evaluate(el => el.classList.contains('active'))),
    'the View mode toggle button should drop active once switched back to Edit mode');
  assert(!(await page.locator('#toolbar-bold').isDisabled()), 'Bold should be re-enabled back in Edit mode');

  // --- Copy/Cut/Paste/Paste as text (task #133): read/write the real
  // system clipboard, so this test's own browser context needs
  // permission for it -- launchEditor's shared page doesn't grant this
  // by default, since most other verify_*.ts files never need it. ---
  await page.context().grantPermissions(['clipboard-read', 'clipboard-write'], { origin: `http://localhost:${port}` });

  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('hello world');
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // select "hello"

  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Copy').click();
  await page.waitForTimeout(150);
  let clip = await page.evaluate(() => navigator.clipboard.readText());
  assert(clip === 'hello', `Copy should put the selection's own text on the clipboard, got ${JSON.stringify(clip)}`);
  state = await docState(page);
  assert(field(state, 'text') === 'hello world', 'Copy should not itself change the document');

  // --- Copy as Markdown (right alongside plain Copy above): the same
  // selection, but formatted -- confirming the clipboard gets real
  // Markdown syntax, not the plain text plain Copy already covered. ---
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // select "hello" again
  await page.click('#toolbar-bold');
  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Copy as Markdown').click();
  await page.waitForTimeout(150);
  clip = await page.evaluate(() => navigator.clipboard.readText());
  assert(clip === '**hello**\n', `Copy as Markdown should preserve the selection's own Bold formatting, got ${JSON.stringify(clip)}`);
  state = await docState(page);
  assert(field(state, 'text') === 'hello world', 'Copy as Markdown should not itself change the document');
  await page.click('#toolbar-bold'); // toggle Bold back off before Cut below

  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Cut').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'text') === ' world', `Cut should delete the selection after copying it, got ${JSON.stringify(field(state, 'text'))}`);
  clip = await page.evaluate(() => navigator.clipboard.readText());
  assert(clip === 'hello', `Cut should have copied "hello" to the clipboard, got ${JSON.stringify(clip)}`);

  await page.evaluate(async () => { await navigator.clipboard.writeText('pasted'); });
  await page.keyboard.press('Home');
  await canvas.click({ position: { x: 10, y: 10 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  // menuItem's own getByRole match is substring, not exact -- "Paste"
  // also matches "Paste as text"'s accessible name, so this one needs
  // an exact match to stay unambiguous between the two.
  await menu.getByRole('button', { name: 'Paste', exact: true }).click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'text') === 'pasted world', `Paste should insert the clipboard text at the cursor, got ${JSON.stringify(field(state, 'text'))}`);

  await page.evaluate(async () => { await navigator.clipboard.writeText('!'); });
  await page.keyboard.press('End');
  await canvas.click({ position: { x: 250, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Paste as text').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'text') === 'pasted world!', `Paste as text should still insert the clipboard text, got ${JSON.stringify(field(state, 'text'))}`);
  // insertPlain's own format-inheritance difference from insert() is
  // covered natively (model_test.go's TestInsertInheritsFormatButInsertPlainDoesNot)
  // rather than re-proven end to end here.

  // --- Define/Search/Translate (task #133): all three just open a new
  // tab via openLinkURL -- window.open is stubbed the same way Open
  // Link's own coverage above already does, rather than letting
  // headless Chromium try to spawn a real (network-less, in this
  // sandbox) popup tab. ---
  await page.evaluate(() => {
    (window as unknown as { __opens: unknown[] }).__opens = [];
    window.open = (...args: unknown[]) => {
      (window as unknown as { __opens: unknown[] }).__opens.push(args);
      return null;
    };
  });
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('serendipity');
  await page.keyboard.press('Home');
  for (let i = 0; i < 11; i++) await page.keyboard.press('Shift+ArrowRight');

  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Define').click();
  await page.waitForTimeout(150);
  let opens = await page.evaluate(() => (window as unknown as { __opens: unknown[] }).__opens);
  assert(opens.length === 1 && String((opens[0] as unknown[])[0]).includes('define:serendipity'),
    `Define should open a define: search for the selection, got ${JSON.stringify(opens)}`);

  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Search').click();
  await page.waitForTimeout(150);
  opens = await page.evaluate(() => (window as unknown as { __opens: unknown[] }).__opens);
  assert(opens.length === 2 && String((opens[1] as unknown[])[0]).includes('q=serendipity'),
    `Search should open a web search for the selection, got ${JSON.stringify(opens)}`);

  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Translate').click();
  await page.waitForTimeout(150);
  opens = await page.evaluate(() => (window as unknown as { __opens: unknown[] }).__opens);
  assert(opens.length === 3 && String((opens[2] as unknown[])[0]).includes('translate.google.com'),
    `Translate should open Google Translate for the selection, got ${JSON.stringify(opens)}`);

  // --- Clear (task #133): deletes the selection, same as Cut but
  // without touching the clipboard. ---
  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Clear').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'text') === '', `Clear should delete the selection, got ${JSON.stringify(field(state, 'text'))}`);

  // --- Translate with a real backend configured (task #106): rather
  // than the Google Translate fallback tab covered above, a configured
  // ed.config.TranslateBackendURL makes Translate replace the
  // selection with the backend's own response in place -- mocked here
  // via page.route (no real DeepL key/network in this sandbox), the
  // same "intercept, don't trust the UI alone" approach
  // verify_spellcheck.ts's own language-pack fetch-counting test
  // takes. ---
  let translateRequests: unknown[] = [];
  await page.route('**/faketranslateserver.test/translate', async route => {
    translateRequests.push(JSON.parse(route.request().postData() || '{}'));
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ translatedText: 'bonjour le monde', detectedSourceLanguage: 'EN' }),
    });
  });

  await page.click('#toolbar-settings');
  await page.fill('#settings-translate-backend-url', 'https://faketranslateserver.test');
  await page.selectOption('#settings-translate-target-lang', 'FR');
  await page.click('#settings-save');

  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('hello world');
  await page.keyboard.press('Home');
  for (let i = 0; i < 11; i++) await page.keyboard.press('Shift+ArrowRight');

  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Translate').click();
  await page.waitForFunction(() => {
    const s = document.getElementById('doc-state')!.textContent || '';
    return /text=bonjour le monde/.test(s);
  }, null, { timeout: 15000 });
  state = await docState(page);
  assert(field(state, 'text') === 'bonjour le monde', `Translate with a configured backend should replace the selection with the translated text, got ${JSON.stringify(field(state, 'text'))}`);
  assert(translateRequests.length === 1 && (translateRequests[0] as { text: string; targetLang: string }).text === 'hello world' && (translateRequests[0] as { text: string; targetLang: string }).targetLang === 'FR',
    `expected exactly one /translate request for "hello world" targeting FR, got ${JSON.stringify(translateRequests)}`);
  const opensBeforeBackendTranslate = await page.evaluate(() => (window as unknown as { __opens: unknown[] }).__opens.length);
  assert(opensBeforeBackendTranslate === 3, 'a configured backend should replace the selection in place, not also open a Google Translate tab');

  // Reset the backend URL back to unconfigured so it doesn't leak into
  // any other test file sharing this same browser profile/storage.
  await page.click('#toolbar-settings');
  await page.fill('#settings-translate-backend-url', '');
  await page.selectOption('#settings-translate-target-lang', 'EN-US');
  await page.click('#settings-save');

  // --- Pasting a URL over a selection (Ctrl/Cmd+V) inserts a link
  // instead of replacing the selection with the raw URL text -- the
  // one behavior task #133's own spec calls out as reachable through
  // paste itself, not just the context menu's own Add Link item. Exercised
  // via a real keyboard paste (dispatched through main.gox's own
  // "paste" listener), not the context menu's Paste item -- Paste
  // itself is a plain literal paste, by design (see clipboard.go). ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('click here');
  await page.keyboard.press('Home');
  for (let i = 0; i < 10; i++) await page.keyboard.press('Shift+ArrowRight'); // select "click here"
  await page.evaluate(async () => { await navigator.clipboard.writeText('https://example.com/'); });
  await page.keyboard.press('Control+v');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'text') === 'click here', 'pasting a URL over a selection keeps the selection\'s own text as the link label');
  await page.keyboard.press('Home');
  await page.keyboard.press('Shift+ArrowRight');
  state = await docState(page);
  assert(field(state, 'selStyleName') === 'Link' && field(state, 'selHref') === 'https://example.com/',
    `expected the pasted URL applied as a link over the selection, got selStyleName=${field(state, 'selStyleName')} selHref=${field(state, 'selHref')}`);

  // A text-only paste (not a URL) is left completely alone -- native
  // paste-into-the-hidden-input still runs normally.
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('before ');
  await page.evaluate(async () => { await navigator.clipboard.writeText('after'); });
  await page.keyboard.press('Control+v');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'text') === 'before after', `an ordinary text paste should still work normally, got ${JSON.stringify(field(state, 'text'))}`);

  // --- Spell checker (task #79): a misspelled word gets flagged
  // (spellRanges, exposed via #doc-state rather than reading squiggle
  // pixels off the canvas), the context menu offers suggestions to
  // replace it plus "Add to Dictionary", and applying either clears
  // the flag. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('a qwikkkzzz word');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'spellCheckEnabled') === 'true', 'spell checking should default to on');
  assert(field(state, 'spellRanges') === '2-11', `expected "qwikkkzzz" (indices 2-11) flagged as misspelled, got spellRanges=${field(state, 'spellRanges')}`);

  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('ArrowRight'); // land inside "qwikkkzzz"
  state = await docState(page);
  const spellX = box.x + parseInt(field(state, 'cursorX')!, 10);
  const spellY = box.y + parseInt(field(state, 'cursorY')!, 10) + 5;
  await page.mouse.click(spellX, spellY, { button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Add to Dictionary')), `expected Add to Dictionary over a misspelled word, got ${JSON.stringify(items)}`);

  await menuItem(menu, 'Add to Dictionary').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'spellRanges') === '', `Add to Dictionary should clear the flag immediately, got spellRanges=${field(state, 'spellRanges')}`);
  assert(field(state, 'text') === 'a qwikkkzzz word', 'Add to Dictionary should not itself change the document text');

  // A real typo has a known-good suggestion among the menu's items,
  // and clicking it replaces the misspelled word in place.
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('the wrold is big');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'spellRanges') === '4-9', `expected "wrold" (indices 4-9) flagged, got spellRanges=${field(state, 'spellRanges')}`);

  await page.keyboard.press('Home');
  for (let i = 0; i < 6; i++) await page.keyboard.press('ArrowRight'); // land inside "wrold"
  state = await docState(page);
  const wrX = box.x + parseInt(field(state, 'cursorX')!, 10);
  const wrY = box.y + parseInt(field(state, 'cursorY')!, 10) + 5;
  await page.mouse.click(wrX, wrY, { button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('world')), `expected "world" among the suggestions for "wrold", got ${JSON.stringify(items)}`);

  await menuItem(menu, 'world').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'text') === 'the world is big', `clicking the "world" suggestion should replace "wrold", got ${JSON.stringify(field(state, 'text'))}`);
  assert(field(state, 'spellRanges') === '', `no more misspelled words after applying the suggestion, got spellRanges=${field(state, 'spellRanges')}`);

  // In View mode, suggestions are hidden (they'd mutate the document)
  // but Add to Dictionary still shows (it only touches config).
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('zzxxqqbaddd word');
  await page.waitForTimeout(150);
  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);
  await page.evaluate(() => document.getElementById('editor-hidden-input')!.focus());
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('ArrowRight');
  state = await docState(page);
  const vmX = box.x + parseInt(field(state, 'cursorX')!, 10);
  const vmY = box.y + parseInt(field(state, 'cursorY')!, 10) + 5;
  await page.mouse.click(vmX, vmY, { button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Add to Dictionary')), `expected Add to Dictionary to still show in View mode, got ${JSON.stringify(items)}`);
  await page.locator('.canvas-contextmenu-backdrop').click({ position: { x: 5, y: 5 } });
  await page.waitForSelector('.canvas-contextmenu button', { state: 'hidden' });
  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);

  await browser.close();
  report(errors);
})().catch(err => {
  console.error(err);
  process.exit(1);
});
