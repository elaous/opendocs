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
  assert(items.some(i => i.includes('Bold')) && items.some(i => i.includes('Select All')) && items.some(i => i.includes('Link…')),
    `expected the text menu's own items, got ${JSON.stringify(items)}`);
  assert(!items.some(i => i.includes('Open Link')), 'no link under the cursor, so Open Link should not be offered');
  assert(!items.some(i => i.includes('Float:')), 'a text click should not offer the image menu');

  await menuItem(menu, 'Bold').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'selBold') === 'true', `Bold from the context menu should apply to the (still-live) selection, got selBold=${field(state, 'selBold')}`);
  assert(await page.locator('.canvas-contextmenu button').count() === 0, 'the menu should close itself after an action');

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

  // --- Link…: opens the same Insert Link dialog the toolbar button
  // does. ---
  await canvas.click({ position: { x: 10, y: 10 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Link…').click();
  assert(await page.locator('#link-panel').isVisible(), 'Link… from the context menu should open the Insert Link dialog');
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
  const wantImageItems = ['Float: None', 'Float: Left', 'Float: Center', 'Float: Right', 'Wrap: Box', 'Wrap: Contour', 'Delete Image'];
  assert(items.length === wantImageItems.length && wantImageItems.every((w, i) => items[i]!.includes(w)),
    `expected the image-only menu (in order), got ${JSON.stringify(items)}`);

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

  await canvas.click({ position: { x: 20, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Delete Image').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'blocks') === 'paragraph',
    `Delete Image should remove the image's own block and keep the paragraph after it, got blocks=${field(state, 'blocks')}`);
  assert(field(state, 'text') === '', `the surviving paragraph should be empty, got text=${JSON.stringify(field(state, 'text'))}`);

  await browser.close();
  report(errors);
})().catch(err => {
  console.error(err);
  process.exit(1);
});
