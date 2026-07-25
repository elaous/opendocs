// verify_electron_fonts.ts drives task #175's own local-machine font
// enumeration follow-on: main.js's 'list-fonts' IPC handler (backed by
// the font-list npm package) feeds fontpicker.go's own
// loadSystemFonts, which merges the real fonts installed in this
// sandbox (fc-list-backed on Linux) into the picker's list, Source
// "system" -- alongside the existing builtin/local/google entries,
// with no @font-face/stylesheet needed since an installed system font
// is already resolvable by family name.
import { _electron as electron } from 'playwright';
import * as path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const electronDir = path.join(__dirname, '..');

function assert(cond: boolean, msg: string): void {
  if (!cond) throw new Error('FAIL: ' + msg);
  console.log('ok:', msg);
}

(async () => {
  const app = await electron.launch({
    args: ['.', '--no-sandbox'],
    cwd: electronDir,
    timeout: 30000,
  });
  const page = await app.firstWindow({ timeout: 30000 });
  await page.waitForSelector('#editor-canvas', { timeout: 15000 });
  await page.waitForTimeout(800);

  // This sandbox's own fc-list-backed fonts (confirmed by hand:
  // node -e "require('font-list').getFonts(...)" before writing this
  // test) always include DejaVu Sans -- present on essentially every
  // Linux box with fontconfig's default fonts package, not something
  // that needed installing for this test to work.
  const testFamily = 'DejaVu Sans';

  await page.click('#toolbar-fontfamily-btn');
  await page.fill('#font-picker-search', testFamily);
  const item = page.locator(`#font-picker-list .font-picker-item:text-is("${testFamily}")`);
  await item.waitFor({ timeout: 10000 });
  assert(await item.count() === 1, `expected exactly one "${testFamily}" entry in the font picker, a real installed system font`);
  // Close without picking (Escape, per wireFontPicker's own doc
  // comment) -- leaving the panel open here would make the next
  // #toolbar-fontfamily-btn click below *close* it instead of
  // reopening it, since that button is a plain visibility toggle.
  await page.keyboard.press('Escape');

  const canvas = page.locator('#editor-canvas');
  const box = (await canvas.boundingBox())!;
  await page.mouse.click(box.x + 10, box.y + 10);
  await page.keyboard.press('Control+a');
  await page.keyboard.press('Backspace');
  await page.keyboard.type('pick a system font');
  await page.keyboard.press('Control+a');

  await page.click('#toolbar-fontfamily-btn');
  await page.fill('#font-picker-search', testFamily);
  await page.click(`#font-picker-list .font-picker-item:text-is("${testFamily}")`);

  const state = await page.locator('#doc-state').textContent();
  assert(!!state && state.includes('selFontFamily=' + testFamily), `expected the picked system font to apply to the selection, got ${JSON.stringify(state)}`);

  console.log('ALL CHECKS PASSED');
  await app.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
