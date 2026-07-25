// verify_electron.ts drives task #175's own Electron shell
// (electron/main.js) through Playwright's real Electron-application
// support (`playwright._electron`) -- launching the actual packaged
// app (not a bare browser tab pointed at editor/index.html) and
// asserting the canvas-rendered editor genuinely boots and accepts
// real input inside it, the same "real e2e coverage, not just
// packaging exists" bar every other e2e script in this repo holds
// itself to.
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

  // Deliberately no executablePath: passing one skips Playwright's own
  // `-r loader.js` preload hook (electron.js's own launch() only adds
  // it in the plain `require('electron')` auto-resolution path), and
  // without that hook firstWindow() below hangs forever racing against
  // main.js's own app.whenReady().then(createWindow) -- confirmed by
  // hand (an executablePath-based launch reliably hung on
  // app.firstWindow() past a 30s timeout every time, even though the
  // exact same binary opened a real, working window when launched
  // directly outside Playwright). Node's own module resolution walks
  // from e2e/node_modules up through electron/node_modules (this
  // project's own devDependency, ../package.json), so no separate
  // electron/e2e-local install is needed for `require('electron')` to
  // succeed here.
  //
  // --no-sandbox: this test (and its own CI) runs as root in a
  // container with no setuid sandbox helper configured, the same
  // reason testkit.ts's own launchEditor passes --no-sandbox to plain
  // Chromium. main.js itself never sets this -- a real end-user
  // install runs unprivileged and keeps the sandbox on.
  console.log('launching electron...');
  const app = await electron.launch({
    args: ['.', '--no-sandbox'],
    cwd: electronDir,
    timeout: 30000,
  });
  console.log('electron launched, waiting for first window...');

  const page = await app.firstWindow({ timeout: 30000 });
  console.log('first window acquired');
  page.on('console', msg => { if (msg.type() === 'error') errors.push(msg.text()); });
  page.on('pageerror', err => errors.push(String(err)));

  await page.waitForSelector('#editor-canvas', { timeout: 15000 });
  await page.waitForTimeout(800);

  const appName = await app.evaluate(async ({ app: electronApp }) => electronApp.getName());
  assert(typeof appName === 'string' && appName.length > 0, `expected a non-empty Electron app name, got ${JSON.stringify(appName)}`);

  const isPackaged = await app.evaluate(async ({ app: electronApp }) => electronApp.isPackaged);
  assert(isPackaged === false, `expected isPackaged=false for this dev-mode launch, got ${JSON.stringify(isPackaged)}`);

  const canvas = page.locator('#editor-canvas');
  const box = (await canvas.boundingBox())!;
  await page.mouse.click(box.x + 10, box.y + 10);
  await page.keyboard.press('Control+a');
  await page.keyboard.press('Backspace');
  await page.keyboard.type('Hello from Electron');
  await page.waitForTimeout(200);

  const state = await page.locator('#doc-state').textContent();
  assert(!!state && state.includes('Hello from Electron'), `expected typed text reflected in #doc-state, got ${JSON.stringify(state)}`);

  if (errors.length > 0) {
    throw new Error('FAIL: console/page errors: ' + errors.join(' | '));
  }

  console.log('ALL CHECKS PASSED');
  await app.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
