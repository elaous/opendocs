// verify_fontpicker.js drives the font picker's fontserver-backed path
// end to end: opens the editor with ?fonts=<url> pointing at a real
// gojiberry/fontserver instance (started by fontpicker_e2e_test.go,
// scanning a directory with one synthetic test font), confirms the
// scanned family's name shows up once the panel's search narrows to
// it, and that clicking it applies that family to the current
// selection -- the same #doc-state selFontFamily field
// e2e/verify.js's own font-picker checks read, but here the family
// comes from a real network round trip through fontserver's
// /local/fonts endpoint rather than the four always-present builtins.
const { chromium } = require('playwright');

const port = process.env.PORT;
const fontsURL = process.env.FONTS_URL;
const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM || '/opt/pw-browsers/chromium';
const testFamily = 'E2ETestSans';

function assert(cond, msg) {
  if (!cond) throw new Error('FAIL: ' + msg);
  console.log('ok:', msg);
}

async function docState(page) {
  return await page.locator('#doc-state').textContent();
}

function field(state, name) {
  const m = state.match(new RegExp(name + '=([^ ]*)'));
  return m ? m[1] : undefined;
}

(async () => {
  const browser = await chromium.launch({ executablePath: chromiumPath, args: ['--no-sandbox'] });
  const errors = [];
  const context = await browser.newContext({ viewport: { width: 900, height: 700 } });
  const page = await context.newPage();
  page.on('console', msg => { if (msg.type() === 'error') errors.push(msg.text()); });
  page.on('pageerror', err => errors.push(String(err)));

  const url = `http://localhost:${port}/index.html?fonts=${encodeURIComponent(fontsURL)}`;
  await page.goto(url, { waitUntil: 'networkidle' });
  await page.waitForTimeout(500); // loadFonts' background fetch to /local/fonts

  const box = await page.locator('#editor-canvas').boundingBox();
  await page.mouse.click(box.x + 10, box.y + 10);
  await page.keyboard.press('Control+a');
  await page.keyboard.press('Backspace');
  await page.keyboard.type('pick me');
  await page.keyboard.press('Control+a');

  await page.click('#toolbar-fontfamily-btn');
  await page.fill('#font-picker-search', testFamily);
  const items = await page.locator(`#font-picker-list .font-picker-item:text-is("${testFamily}")`);
  assert(await items.count() === 1, `the fontserver-scanned family "${testFamily}" appeared in the picker after searching for it`);

  const itemFontFamily = await items.evaluate(el => getComputedStyle(el).fontFamily);
  assert(itemFontFamily.includes(testFamily), `the picker item's own CSS font-family references "${testFamily}" (its injected @font-face), got: ${itemFontFamily}`);

  await items.click();
  const state = await docState(page);
  assert(field(state, 'selFontFamily') === testFamily,
    `clicking the fontserver family applied it to the selection, got selFontFamily=${field(state, 'selFontFamily')}`);

  const realErrors = errors.filter(e => !e.includes('Failed to load resource'));
  if (realErrors.length) {
    console.error('console/page errors encountered:', realErrors);
    process.exitCode = 1;
  } else {
    console.log('\nALL CHECKS PASSED');
  }
  await browser.close();
})().catch(e => { console.error(e); process.exit(1); });
