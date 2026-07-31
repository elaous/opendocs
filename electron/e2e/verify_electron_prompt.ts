// verify_electron_prompt.ts drives task #225/#232's own leading
// candidate fix under a real Electron app, not just plain Chromium:
// tasks #225 ("saving a version crashes the wasm runtime") and #232
// ("intermittent total unresponsiveness with the same wasm crash")
// were both root-caused, but never independently confirmed, to the
// same mechanism task #237 fixed with real evidence -- window.prompt()
// throwing "prompt() is not supported" under Electron's own Chromium,
// which syscall/js turns into an uncaught Go panic that takes the
// whole wasm program down (see prompt.go's own doc comment). Every
// other e2e script in this repo (including editor/e2e/verify_versions.ts,
// which drives the exact same "Save Version Now" flow this script
// does) runs against plain Playwright Chromium, where window.prompt()
// works completely normally -- so promptText's own tryNativePrompt
// fast path always succeeds there, and the in-app #prompt-modal
// fallback this test actually needs to exercise never even engages.
// Only a real Electron app can prove the fallback itself works and
// that no crash happens -- exactly what this script drives.
import { _electron as electron } from 'playwright';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const electronDir = path.join(__dirname, '..');

function assert(cond: boolean, msg: string): void {
  if (!cond) throw new Error('FAIL: ' + msg);
  console.log('ok:', msg);
}

(async () => {
  const errors: string[] = [];

  // See verify_electron.ts's own doc comment for why executablePath is
  // deliberately omitted and --no-sandbox is passed.
  const app = await electron.launch({
    args: ['.', '--no-sandbox'],
    cwd: electronDir,
    timeout: 30000,
  });

  const page = await app.firstWindow({ timeout: 30000 });
  page.on('console', msg => { if (msg.type() === 'error') errors.push(msg.text()); });
  page.on('pageerror', err => errors.push(String(err)));

  await page.waitForSelector('#editor-canvas', { timeout: 15000 });
  await page.waitForTimeout(800);

  const canvas = page.locator('#editor-canvas');
  const box = (await canvas.boundingBox())!;
  await page.mouse.click(box.x + 10, box.y + 10);
  await page.keyboard.press('Control+a');
  await page.keyboard.press('Backspace');
  await page.keyboard.type('version text under Electron');

  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-versions');
  await page.waitForSelector('#version-panel:not(.hidden)');
  await page.waitForSelector('.version-empty');

  // Race the two ways "Save Version Now" can play out: a real native
  // dialog (page.on('dialog') only ever fires for one -- if Electron's
  // own window.prompt() genuinely works in this build, harmless, just
  // answer it) or promptText's own in-app #prompt-modal fallback
  // (the expected path if window.prompt() throws here, task #237's
  // own diagnosis). Either is an acceptable, non-crashing outcome;
  // what actually matters is that *one* of them happens and the
  // version really gets saved -- not which.
  let sawNativeDialog = false;
  page.once('dialog', async d => {
    sawNativeDialog = true;
    await d.accept('Electron draft');
  });
  await page.click('#version-save-now');

  const modal = page.locator('#prompt-modal:not(.hidden)');
  try {
    await modal.waitFor({ state: 'visible', timeout: 3000 });
  } catch {
    // No modal appeared -- fine, as long as the native dialog handler
    // above already answered it (checked below).
  }
  if (await page.locator('#prompt-modal:not(.hidden)').isVisible().catch(() => false)) {
    assert(!sawNativeDialog, 'the in-app prompt modal and a native dialog should never both appear for the same prompt');
    await page.fill('#prompt-input', 'Electron draft');
    await page.click('#prompt-ok');
  }

  await page.waitForSelector('.version-item', { timeout: 5000 });
  const items = page.locator('.version-item');
  assert(await items.count() === 1, `expected 1 saved version, got ${await items.count()}`);
  assert((await items.first().locator('.version-item-label').textContent()) === 'Electron draft',
    'the saved version should carry the label entered through whichever prompt path fired');

  if (sawNativeDialog) {
    console.log('note: window.prompt() worked natively in this Electron build -- the in-app modal fallback path was not exercised');
  } else {
    console.log('note: window.prompt() was unavailable as expected -- the in-app modal fallback handled it, confirming task #237\'s own fix covers tasks #225/#232 too');
  }

  if (errors.length > 0) {
    throw new Error('FAIL: console/page errors (a crash would show up here): ' + errors.join(' | '));
  }

  console.log('ALL CHECKS PASSED');
  await app.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
