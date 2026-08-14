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
//
// Also drives task OPE-44's own reconciliation check: a fallback retry
// that finds the backend reachable again first re-Loads its current
// content and compares it against this client's own last-known
// baseline before overwriting it -- a mismatch (something else wrote to
// the backend during the outage) must report a distinct conflict status
// instead of silently clobbering it, and only resolve back to "Saved"
// once the backend's content matches the baseline again.
import { assert, docState, field, clearDoc, clickCanvas, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;

  // --- Configure a Remote backend whose own PUT always fails, and
  // whose own GET answers with either its last-saved content or a
  // test-injected "something else wrote here" body. ---
  let putShouldFail = true;
  let putAttempts = 0;
  let putSuccesses = 0;
  let getCalls = 0;
  let backendContent = '';
  let conflictGetBody = '';
  await page.route('**/fakedocstore.test/docs/**', async route => {
    const method = route.request().method();
    if (method === 'PUT') {
      putAttempts++;
      if (putShouldFail) {
        await route.fulfill({ status: 503, body: 'backend unavailable' });
      } else {
        putSuccesses++;
        backendContent = route.request().postData() || '';
        await route.fulfill({ status: 200, contentType: 'application/json', body: '{}' });
      }
      return;
    }
    if (method === 'GET') {
      getCalls++;
      if (conflictGetBody) {
        await route.fulfill({ status: 200, contentType: 'application/json', body: conflictGetBody });
      } else if (backendContent) {
        await route.fulfill({ status: 200, contentType: 'application/json', body: backendContent });
      } else {
        await route.fulfill({ status: 404, body: 'not found' });
      }
      return;
    }
    await route.fallback();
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
  assert(putAttempts >= 1, `expected at least one failed PUT attempt, got ${putAttempts}`);

  // The fallback write is a real LocalStorage entry, not just a status
  // string -- confirms handleSaveFailure's own LocalStorageAdapter.Save
  // call actually landed the bytes, not merely that it was attempted.
  const fallbackStored = await page.evaluate(() =>
    Object.keys(localStorage).some(k => k.startsWith('opendocs-doc-') && (localStorage.getItem(k) || '').includes('will this survive a backend outage')));
  assert(fallbackStored, 'expected the failed save\'s own bytes to actually be sitting in LocalStorage as a fallback');

  // --- Once the backend recovers, the next automatic retry (no
  // further typing needed) clears the fallback status back to "Saved".
  // This is also this test's own baseline-establishing save -- no prior
  // save had ever succeeded against this backend yet, so OPE-44's own
  // reconciliation check has nothing to compare against and is not
  // exercised by this recovery. ---
  putShouldFail = false;
  await page.waitForFunction(
    () => document.getElementById('save-status')!.textContent === 'Saved',
    null, { timeout: 15000 },
  );
  assert(await page.locator('#save-status').textContent() === 'Saved',
    'expected the automatic retry to clear the fallback status back to "Saved" once the backend recovered, with no further typing needed');

  // --- A second outage, but this time the backend's own content
  // changes out from under it while the client is offline (simulating
  // another replica, or docstore restoring from an older snapshot). The
  // automatic retry must detect that instead of blindly overwriting
  // it. ---
  putShouldFail = true;
  await page.keyboard.type(' -- more edits made while offline');
  await page.waitForFunction(
    () => document.getElementById('save-status')!.textContent === 'Not saved -- using local backup',
    null, { timeout: 15000 },
  );
  const putSuccessesBeforeConflict = putSuccesses;

  conflictGetBody = JSON.stringify({ diverged: 'something else wrote to this document while the client was offline' });
  putShouldFail = false; // if the conflict check is skipped, this would wrongly let the retry "recover"
  await page.waitForFunction(
    () => document.getElementById('save-status')!.textContent === 'Not saved -- remote changed while offline, edits kept locally',
    null, { timeout: 15000 },
  );
  assert(getCalls >= 1, `expected the recovering retry to re-Load the backend's own content at least once, got ${getCalls} GETs`);
  assert(putSuccesses === putSuccessesBeforeConflict,
    `expected a detected conflict to skip the PUT entirely (never overwrite the backend), but put-success count went from ${putSuccessesBeforeConflict} to ${putSuccesses}`);

  const stillLocal = await page.evaluate(() =>
    Object.keys(localStorage).some(k => k.startsWith('opendocs-doc-') && (localStorage.getItem(k) || '').includes('more edits made while offline')));
  assert(stillLocal, 'expected the local edits to still be sitting safely in LocalStorage despite the conflict');

  // --- The conflict resolves itself once the backend's content matches
  // this client's own baseline again (e.g. the "other write" turns out
  // to have been transient) -- no merge, just a plain recovery once
  // there's nothing left to reconcile. ---
  conflictGetBody = '';
  await page.waitForFunction(
    () => document.getElementById('save-status')!.textContent === 'Saved',
    null, { timeout: 15000 },
  );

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
