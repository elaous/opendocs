// verify_fontpicker.ts drives the font picker's fontserver-backed path
// end to end: opens the editor with ?fonts=<url> pointing at a real
// gojiberry/fontserver instance (started by fontpicker_e2e_test.go,
// scanning a directory with one synthetic test font), confirms the
// scanned family's name shows up once the panel's search narrows to
// it, and that clicking it applies that family to the current
// selection -- the same #doc-state selFontFamily field
// e2e/verify.js's own font-picker checks read, but here the family
// comes from a real network round trip through fontserver's
// /local/fonts endpoint rather than the four always-present builtins.
import { assert, docState, field, launchEditor, report } from './testkit';

// PORT/FONTS_URL are always set by fontpicker_e2e_test.go before
// spawning this script -- see requirePlaywright/TestFontPickerEndToEnd.
const port = process.env.PORT!;
const fontsURL = process.env.FONTS_URL!;
const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM || '/opt/pw-browsers/chromium';
const testFamily = 'E2ETestSans';

(async () => {
  const { browser, page, errors } = await launchEditor(port, chromiumPath, '?fonts=' + encodeURIComponent(fontsURL));
  await page.waitForTimeout(500); // loadFonts' background fetch to /local/fonts

  const box = (await page.locator('#editor-canvas').boundingBox())!;
  await page.mouse.click(box.x + 10, box.y + 10);
  await page.keyboard.press('Control+a');
  await page.keyboard.press('Backspace');
  await page.keyboard.type('pick me');
  await page.keyboard.press('Control+a');

  await page.click('#toolbar-fontfamily-btn');
  await page.fill('#font-picker-search', testFamily);
  const items = page.locator(`#font-picker-list .font-picker-item:text-is("${testFamily}")`);
  assert(await items.count() === 1, `the fontserver-scanned family "${testFamily}" appeared in the picker after searching for it`);

  const itemFontFamily = await items.evaluate(el => getComputedStyle(el).fontFamily);
  assert(itemFontFamily.includes(testFamily), `the picker item's own CSS font-family references "${testFamily}" (its injected @font-face), got: ${itemFontFamily}`);

  await items.click();
  const state = await docState(page);
  assert(field(state, 'selFontFamily') === testFamily,
    `clicking the fontserver family applied it to the selection, got selFontFamily=${field(state, 'selFontFamily')}`);

  report(errors);
  await browser.close();
})().catch(e => { console.error(e); process.exit(1); });
