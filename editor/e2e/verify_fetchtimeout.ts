// verify_fetchtimeout.ts drives task #169's own fetch timeout/
// cancellation fix end to end: before this, gojiberry/domrt/browser's
// Fetch/FetchOpts had no AbortController/signal support at all, so a
// backend that hangs (never responds, never errors, connection just
// sits open) left the calling goroutine blocked in domrt.Await
// forever -- and with it, storage.RemoteAdapter.Save's own caller
// (flushSave/handleSaveFailure, task #161), which never gets a chance
// to fall back to LocalStorage because Save itself never returns at
// all, success or failure.
//
// Mocks a Remote backend whose own PUT never calls
// route.fulfill()/continue()/abort() -- a real hang, not a slow-but-
// eventually-answering response -- via page.route, the same "mock the
// backend, not the UI" approach verify_saveerror.ts already takes for
// an outright-failing one. Confirms the save-error fallback status
// still appears within a bounded time (storage/browser.go's own
// remoteFetchTimeout, 15s, plus margin) instead of the save simply
// hanging with no feedback until the test's own much longer timeout
// gives up -- the exact difference this fix makes.
import { assert, clearDoc, clickCanvas, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;

  // --- Configure a Remote backend whose own PUT hangs forever --
  // never fulfilled, never aborted from this side, so the only thing
  // that can ever end the request is the client's own AbortController
  // firing. ---
  let putCount = 0;
  await page.route('**/hangingdocstore.test/docs/**', async route => {
    if (route.request().method() !== 'PUT') {
      await route.fallback();
      return;
    }
    putCount++;
    await new Promise(() => {}); // never resolves -- a genuine hang, not a slow response
  });

  await page.click('#toolbar-settings');
  await page.selectOption('#settings-storage-backend', 'remote');
  await page.fill('#settings-storage-remote-url', 'https://hangingdocstore.test');
  await page.click('#settings-save');

  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('will this ever get an answer from a backend that never answers');

  // --- Once save()'s own debounce (defaultAutosaveDelayMs, 1500ms)
  // fires, the request is in flight but hasn't been aborted yet -- the
  // save status shouldn't already show the fallback (that would mean
  // the timeout fired far too early, or some other bug masked as a
  // coincidentally-correct-looking result). ---
  await page.waitForTimeout(2500);
  assert(putCount >= 1, `expected the hanging PUT to have actually been attempted, got putCount=${putCount}`);
  const statusRightAfterTyping = await page.locator('#save-status').textContent();
  assert(statusRightAfterTyping !== 'Not saved -- using local backup',
    `expected the fallback status not to appear this early (well before the 15s timeout), got ${JSON.stringify(statusRightAfterTyping)}`);

  // --- Once storage/browser.go's own remoteFetchTimeout (15s) elapses,
  // the AbortController fires, Save returns an error, and flushSave's
  // own fallback kicks in exactly as it would for any other failed
  // save -- proving the hung request actually got cancelled instead of
  // blocking its goroutine (and the fallback it was supposed to
  // trigger) forever. ---
  await page.waitForFunction(
    () => document.getElementById('save-status')!.textContent === 'Not saved -- using local backup',
    null, { timeout: 20000 },
  );
  const fallbackStored = await page.evaluate(() =>
    Object.keys(localStorage).some(k => k.startsWith('opendocs-doc-') &&
      (localStorage.getItem(k) || '').includes('will this ever get an answer from a backend that never answers')));
  assert(fallbackStored, 'expected the timed-out save\'s own bytes to have landed in the LocalStorage fallback');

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
