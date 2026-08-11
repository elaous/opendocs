// verify_saveerror.ts drives task #161's own save-error fallback end
// to end: flushSave (main.gox) used to discard storage.Save's own
// returned error outright and always show "Saved" regardless -- a
// real, confirmed gap (see docs/ROADMAP.md's former writeup of it).
// It now falls back to a plain LocalStorageAdapter and reports a
// distinct status when the configured backend's own save fails, then
// keeps retrying that backend every few seconds (scheduleSaveRetry)
// until one succeeds. Exercised here against a Remote backend whose
// own PUT is intercepted via page.route -- the same "mock the
// backend, not the UI" approach verify_canvascontextmenu.ts's own
// configured-Translate-backend case already takes -- rather than a
// real gojiberry/docstore instance.
import { assert, docState, field, clearDoc, clickCanvas, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;

  // --- Configure a Remote backend whose own PUT always fails. ---
  let saveShouldFail = true;
  let putCount = 0;
  await page.route('**/fakedocstore.test/docs/**', async route => {
    if (route.request().method() !== 'PUT') {
      await route.fallback();
      return;
    }
    putCount++;
    if (saveShouldFail) {
      await route.fulfill({ status: 503, body: 'backend unavailable' });
    } else {
      await route.fulfill({ status: 200, contentType: 'application/json', body: '{}' });
    }
  });

  await page.click('#toolbar-settings');
  await page.selectOption('#settings-storage-backend', 'remote');
  await page.fill('#settings-storage-remote-url', 'https://fakedocstore.test');
  await page.click('#settings-save');

  // --- A failing save falls back to LocalStorage and says so --
  // never the misleading "Saved" the pre-#161 code always showed. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('will this survive a backend outage');
  await page.waitForFunction(
    () => document.getElementById('save-status')!.textContent === 'Not saved -- using local backup',
    null, { timeout: 15000 },
  );
  assert(putCount >= 1, `expected at least one failed PUT attempt, got ${putCount}`);

  // The fallback write is a real LocalStorage entry, not just a status
  // string -- confirms handleSaveFailure's own LocalStorageAdapter.Save
  // call actually landed the bytes, not merely that it was attempted.
  const fallbackStored = await page.evaluate(() =>
    Object.keys(localStorage).some(k => k.startsWith('opendocs-doc-') && (localStorage.getItem(k) || '').includes('will this survive a backend outage')));
  assert(fallbackStored, 'expected the failed save\'s own bytes to actually be sitting in LocalStorage as a fallback');

  // --- Once the backend recovers, the next automatic retry (no
  // further typing needed) clears the fallback status back to
  // "Saved". ---
  saveShouldFail = false;
  await page.waitForFunction(
    () => document.getElementById('save-status')!.textContent === 'Saved',
    null, { timeout: 15000 },
  );
  assert(await page.locator('#save-status').textContent() === 'Saved',
    'expected the automatic retry to clear the fallback status back to "Saved" once the backend recovered, with no further typing needed');

  // --- Reset to LocalStorage for cleanliness (matching every other
  // e2e script's own "leave global config as found" convention). ---
  await page.click('#toolbar-settings');
  await page.selectOption('#settings-storage-backend', 'localstorage');
  await page.click('#settings-save');

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
