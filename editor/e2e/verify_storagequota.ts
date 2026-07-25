// verify_storagequota.ts drives task #177's own storage-quota display
// end to end: #settings-storage-quota (ui/settingspanel.gox,
// config.go's refreshStorageQuota) reports the *currently saved*
// backend's own storage.QuotaReporter answer -- LocalStorage's own
// (the default backend, so no Settings-panel save is even needed to
// exercise it) via the browser's real Storage API
// (navigator.storage.estimate(), gojiberry/domrt/browser's
// EstimateStorage), which Playwright's own bundled Chromium supports,
// so this expects a real "X used of Y" answer, not "not available".
import { assert, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, errors } = await launchEditor(port, chromiumPath, '');

  await page.click('#toolbar-settings');
  const quotaEl = page.locator('#settings-storage-quota');

  // Starts as a placeholder the instant the panel opens (the real
  // check runs in its own goroutine, config.go's own doc comment on
  // why), then resolves to a real answer -- waited for rather than
  // asserted on the placeholder itself, since how long that takes is
  // not this test's own concern and asserting on it would be flaky.
  await page.waitForFunction(() => {
    const t = document.getElementById('settings-storage-quota')?.textContent || '';
    return t.startsWith('Storage: ') && t.includes(' used of ') && !t.includes('checking');
  }, null, { timeout: 10000 });

  const text = await quotaEl.textContent();
  assert(!!text && / used of /.test(text),
    `expected #settings-storage-quota to report a real "X used of Y" answer for the default LocalStorage backend, got ${JSON.stringify(text)}`);
  assert(!text!.includes("isn't available"),
    `expected a real answer, not "not available", for LocalStorage in a real browser -- got ${JSON.stringify(text)}`);

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
