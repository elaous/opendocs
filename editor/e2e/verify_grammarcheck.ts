// verify_grammarcheck.ts drives the grammar checker (task #115) end to
// end: #doc-state's own grammarRanges field flags a repeated word,
// extra spaces, and a missing capital after a sentence-ending period;
// the canvas context menu's own single "Fix: ..." item (no candidate
// list the way spelling suggestions get -- GrammarIssue's own doc
// comment, grammar.go, explains why) applies the right replacement for
// each; the Settings panel's own "Grammar check" checkbox round-trips
// and actually gates the squiggle; and View mode hides the Fix item
// like every other mutating context-menu action.
import { assert, docState, field, clearDoc, clickCanvas, menuItem, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  const menu = page.locator('.canvas-contextmenu');

  // --- Flagging: repeated word, extra spaces, missing capitalization,
  // each surfaced via #doc-state's own grammarRanges field (the same
  // "read internal state, not squiggle pixels" convention spellRanges
  // already established). ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('I saw the the dog.');
  await page.waitForTimeout(150);
  let state = await docState(page);
  assert(field(state, 'grammarCheckEnabled') === 'true', 'grammar checking should default to on');
  assert(field(state, 'grammarRanges') === '9-13', `expected " the" (indices 9-13) flagged as repeated, got grammarRanges=${field(state, 'grammarRanges')}`);

  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('hello  world');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'grammarRanges') === '5-7', `expected the double space (indices 5-7) flagged, got grammarRanges=${field(state, 'grammarRanges')}`);

  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('Hello world. this is wrong.');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'grammarRanges') === '13-14', `expected "t" (index 13) flagged for capitalization, got grammarRanges=${field(state, 'grammarRanges')}`);

  // --- Context menu: a single "Fix: ..." item, applying the exact
  // replacement grammar.go's own rule computed. ---
  await page.keyboard.press('Home');
  for (let i = 0; i < 14; i++) await page.keyboard.press('ArrowRight'); // land inside "this"
  state = await docState(page);
  const gx = box.x + parseInt(field(state, 'cursorX')!, 10);
  const gy = box.y + parseInt(field(state, 'cursorY')!, 10) + 5;
  await page.mouse.click(gx, gy, { button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  let items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Fix: Sentence should start with a capital letter')),
    `expected the capitalization Fix item, got ${JSON.stringify(items)}`);

  await menuItem(menu, 'Fix: Sentence should start with a capital letter').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'text') === 'Hello world. This is wrong.',
    `Fix should capitalize "this", got ${JSON.stringify(field(state, 'text'))}`);
  assert(field(state, 'grammarRanges') === '', `no more issues after applying the fix, got grammarRanges=${field(state, 'grammarRanges')}`);

  // Repeated-word Fix deletes the duplicate (an empty Suggestion)
  // rather than replacing it with anything.
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('a big big dog');
  await page.waitForTimeout(150);
  await page.keyboard.press('Home');
  for (let i = 0; i < 7; i++) await page.keyboard.press('ArrowRight'); // land inside the second "big"
  state = await docState(page);
  const rx = box.x + parseInt(field(state, 'cursorX')!, 10);
  const ry = box.y + parseInt(field(state, 'cursorY')!, 10) + 5;
  await page.mouse.click(rx, ry, { button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Fix: Repeated word')), `expected the repeated-word Fix item, got ${JSON.stringify(items)}`);
  await menuItem(menu, 'Fix: Repeated word').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'text') === 'a big dog', `Fix should remove the repeated word, got ${JSON.stringify(field(state, 'text'))}`);

  // --- View mode: the Fix item mutates, so it's hidden like every
  // other mutating context-menu action (task #133). ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('the the dog');
  await page.waitForTimeout(150);
  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);
  await page.evaluate(() => document.getElementById('editor-hidden-input')!.focus());
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('ArrowRight');
  state = await docState(page);
  const vx = box.x + parseInt(field(state, 'cursorX')!, 10);
  const vy = box.y + parseInt(field(state, 'cursorY')!, 10) + 5;
  await page.mouse.click(vx, vy, { button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(!items.some(i => i.includes('Fix:')), `View mode should hide the grammar Fix item, got ${JSON.stringify(items)}`);
  await page.locator('.canvas-contextmenu-backdrop').click({ position: { x: 5, y: 5 } });
  await page.waitForSelector('.canvas-contextmenu button', { state: 'hidden' });
  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);

  // --- Settings panel: "Grammar check" checkbox round-trips and
  // actually gates grammarRanges/the squiggle. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('the the dog');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'grammarRanges') !== '', 'sanity check: the repeated word should be flagged before disabling');

  await page.click('#toolbar-settings');
  assert(await page.locator('#settings-grammar-check-enabled').isChecked(), 'Grammar check should default to checked in the Settings panel');
  await page.locator('#settings-grammar-check-enabled').uncheck();
  await page.click('#settings-save');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'grammarCheckEnabled') === 'false', 'unchecking Grammar check in Settings should turn it off');
  assert(field(state, 'grammarRanges') === '', `grammarRanges should be empty once disabled, got ${field(state, 'grammarRanges')}`);

  await page.click('#toolbar-settings');
  assert(!(await page.locator('#settings-grammar-check-enabled').isChecked()), 'reopening Settings should show the persisted unchecked state');
  await page.locator('#settings-grammar-check-enabled').check();
  await page.click('#settings-save');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'grammarCheckEnabled') === 'true', 're-checking Grammar check in Settings should turn it back on');
  assert(field(state, 'grammarRanges') !== '', 'the repeated word should be flagged again once re-enabled');

  await browser.close();
  report(errors);
})().catch(err => {
  console.error(err);
  process.exit(1);
});
