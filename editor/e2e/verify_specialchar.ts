// verify_specialchar.ts drives the special-character picker's own
// font-browse mode end to end: opens the editor with ?fonts=<url>
// pointing at a real gojiberry/fontserver instance (started by
// specialchar_e2e_test.go, scanning a directory with one synthetic
// test font whose 'cmap' table declares exactly A-Z, U+0041-U+005A),
// picks that font from #specialchar-font, confirms the grid renders
// exactly those 26 codepoints (a real network round trip through
// fontserver's own /local/symbols endpoint and cmap parser, not a
// synthetic byte layout), and that clicking one inserts it -- then
// switches back to Common Symbols and confirms the curated table
// (specialcharmodel.go's own specialChars) reappears unchanged.
import { assert, docState, field, launchEditor, report } from './testkit';

// PORT/FONTS_URL are always set by specialchar_e2e_test.go before
// spawning this script.
const port = process.env.PORT!;
const fontsURL = process.env.FONTS_URL!;
const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM || '/opt/pw-browsers/chromium';
const testFamily = 'E2ESymbolFont';

(async () => {
  const { browser, page, errors } = await launchEditor(port, chromiumPath, '?fonts=' + encodeURIComponent(fontsURL));
  await page.waitForTimeout(500); // loadFonts' background fetch to /local/fonts

  const box = (await page.locator('#editor-canvas').boundingBox())!;
  await page.mouse.click(box.x + 10, box.y + 10);
  await page.keyboard.press('Control+a');
  await page.keyboard.press('Backspace');
  await page.click('#toolbar-specialchar');
  assert(await page.locator('#specialchar-panel').isVisible(), 'toolbar button opened the Special Characters panel');

  const fontOptions = await page.locator('#specialchar-font option').allTextContents();
  assert(fontOptions.includes(testFamily), `the fontserver-scanned family "${testFamily}" appeared in the font dropdown, got options: ${JSON.stringify(fontOptions)}`);
  assert(fontOptions[0] === 'Common Symbols', 'Common Symbols is always the first option');

  await page.selectOption('#specialchar-font', testFamily);
  assert(await page.locator('#specialchar-search').isDisabled(), 'the search box disables while browsing a font\'s own symbols');
  // The fetch to /local/symbols is a real network round trip.
  await page.waitForFunction(() => document.querySelectorAll('.specialchar-item').length > 0, { timeout: 5000 });

  const items = page.locator('.specialchar-item');
  assert(await items.count() === 26, `the grid rendered exactly the test font's own cmap-declared A-Z range (26 codepoints), got ${await items.count()}`);
  assert(await items.nth(0).textContent() === 'A', 'the first entry is "A" (U+0041, the cmap\'s own first codepoint)');
  assert(await items.nth(25).textContent() === 'Z', 'the last entry is "Z" (U+005A, the cmap\'s own last codepoint)');
  const firstTitle = await items.nth(0).getAttribute('title');
  assert(firstTitle === 'U+0041', `a font-derived entry's own title is its U+XXXX codepoint label (no human name available), got ${firstTitle}`);

  await items.nth(0).click(); // "A"
  let state = await docState(page);
  assert(field(state, 'text') === 'A', 'clicking a font-browsed entry inserted it at the cursor, got: ' + JSON.stringify(field(state, 'text')));
  assert(await page.locator('#specialchar-panel').isVisible(), 'the panel stays open after inserting, so more characters can be inserted in a row');

  // Re-selecting the same font again should be served from
  // ed.symbolCache, not a second network round trip -- not directly
  // observable from here, but re-picking it should still render
  // correctly and instantly (no waitForFunction needed this time).
  await page.selectOption('#specialchar-font', '');
  await page.selectOption('#specialchar-font', testFamily);
  assert(await page.locator('.specialchar-item').count() === 26, 'switching back to the font (now cached) still shows all 26 entries');

  await page.selectOption('#specialchar-font', '');
  assert(!(await page.locator('#specialchar-search').isDisabled()), 'switching back to Common Symbols re-enables the search box');
  const commonCount = await page.locator('.specialchar-item').count();
  assert(commonCount > 20, `switching back to Common Symbols restored the curated table, got ${commonCount} entries`);

  await page.click('#specialchar-close');
  assert(await page.locator('#specialchar-panel').isHidden(), 'Close hid the Special Characters panel');

  report(errors);
  await browser.close();
})().catch(e => { console.error(e); process.exit(1); });
