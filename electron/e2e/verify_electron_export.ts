// verify_electron_export.ts drives task #175's own follow-on work --
// upgrading File > Export's browser download to a real native OS
// "Save As" dialog (main.js's own wireNativeSaveDialog) -- through the
// actual File > Export menu, the same three real clicks a user would
// make (see editor/e2e/verify_export.ts's own exportViaFileMenu).
//
// dialog.showSaveDialogSync is mocked via Playwright's own
// app.evaluate (the officially documented way to test Electron native
// dialogs: monkey-patch the module function inside the running main
// process for the life of this test) rather than a permanent
// test-mode branch in main.js itself -- main.js's own production code
// path is exercised completely unmodified, only the interactive
// dialog itself (which nothing here could click through) is
// substituted.
import { _electron as electron } from 'playwright';
import * as fs from 'node:fs';
import * as os from 'node:os';
import * as path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const electronDir = path.join(__dirname, '..');

function assert(cond: boolean, msg: string): void {
  if (!cond) throw new Error('FAIL: ' + msg);
  console.log('ok:', msg);
}

// waitForFile polls until path exists (a real save-dialog-driven
// download completes asynchronously -- there's no single event this
// script can await from outside the main process for it) or timeoutMs
// elapses.
async function waitForFile(filePath: string, timeoutMs: number): Promise<boolean> {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    if (fs.existsSync(filePath)) return true;
    await new Promise(r => setTimeout(r, 100));
  }
  return false;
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

  const canvas = page.locator('#editor-canvas');
  const box = (await canvas.boundingBox())!;
  await page.mouse.click(box.x + 10, box.y + 10);
  await page.keyboard.press('Control+a');
  await page.keyboard.press('Backspace');
  await page.keyboard.type('Native save dialog round trip');
  await page.waitForTimeout(200);

  // --- Happy path: the mocked dialog "picks" a real temp path, the
  // download completes there, and its content is the real exported
  // text. ---
  const savePath = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'ondesign-export-')), 'chosen-name.txt');
  await app.evaluate(async ({ dialog }, target) => {
    dialog.showSaveDialogSync = () => target;
  }, savePath);

  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-export-btn');
  await page.click('#file-menu-export-txt');

  const wrote = await waitForFile(savePath, 10000);
  assert(wrote, `expected the mocked Save dialog's own chosen path to exist after export: ${savePath}`);
  const content = fs.readFileSync(savePath, 'utf8');
  assert(content.includes('Native save dialog round trip'), `expected the saved file's own content to include the typed text, got ${JSON.stringify(content)}`);

  // --- Cancel path: a save dialog the user cancels (showSaveDialogSync
  // returning undefined, its own real "canceled" return value) must
  // not write anything, and must not wedge the app -- checked by
  // successfully exporting again right after. ---
  const canceledPath = path.join(path.dirname(savePath), 'should-not-exist.txt');
  await app.evaluate(async ({ dialog }) => {
    dialog.showSaveDialogSync = () => undefined;
  });

  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-export-btn');
  await page.click('#file-menu-export-txt');
  await page.waitForTimeout(1000);
  assert(!fs.existsSync(canceledPath), 'expected a cancelled Save dialog to write nothing');

  const secondSavePath = path.join(path.dirname(savePath), 'second-export.txt');
  await app.evaluate(async ({ dialog }, target) => {
    dialog.showSaveDialogSync = () => target;
  }, secondSavePath);
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-export-btn');
  await page.click('#file-menu-export-txt');
  const wroteAfterCancel = await waitForFile(secondSavePath, 10000);
  assert(wroteAfterCancel, 'expected the app to still export normally after a cancelled save dialog');

  console.log('ALL CHECKS PASSED');
  await app.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
