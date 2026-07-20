// verify_share.ts drives task #86's link-based document sharing: the
// File menu's "Share…" item opens #share-panel, which shows
// #share-unavailable (LocalStorage/IndexedDB backend -- a link would
// point nowhere anyone else's browser could reach) or the real mode
// picker + generated link (Remote backend, share.go's
// canShareByLink). No real docstore server is spun up here -- the
// link's own shape and the Copy Link button are what's under test,
// not an actual cross-browser round trip.
import { assert, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, errors } = await launchEditor(port, chromiumPath, '');

  await page.context().grantPermissions(['clipboard-read', 'clipboard-write'], { origin: `http://localhost:${port}` });

  // --- With the default LocalStorage backend, Share explains why
  // there's no link instead of showing one that would just 404. ---
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-share');
  await page.waitForTimeout(150);
  assert(await page.isVisible('#share-panel'), 'expected the Share panel to open');
  assert(await page.isVisible('#share-unavailable'), 'expected the no-remote-server explanation with the default LocalStorage backend');
  assert(!(await page.isVisible('#share-available')), 'expected the mode picker/link hidden with the default LocalStorage backend');
  await page.click('#share-close');

  // --- Switch to a Remote backend -- now Share produces a real link. ---
  await page.click('#toolbar-settings');
  await page.selectOption('#settings-storage-backend', 'remote');
  await page.fill('#settings-storage-remote-url', 'https://docs.example.com');
  await page.click('#settings-save');

  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-share');
  await page.waitForTimeout(150);
  assert(!(await page.isVisible('#share-unavailable')), 'expected the no-remote-server explanation gone once a Remote server is configured');
  assert(await page.isVisible('#share-available'), 'expected the mode picker/link visible once a Remote server is configured');

  // --- View only is the default mode, and the link reflects it. ---
  assert(await page.locator('#share-mode').inputValue() === 'view', 'expected View only as the default share mode');
  let link = await page.locator('#share-link').inputValue();
  assert(link.includes('share=view'), `expected the link to carry share=view by default, got ${JSON.stringify(link)}`);
  assert(link.includes('server=https%3A%2F%2Fdocs.example.com'), `expected the link to carry the configured server, got ${JSON.stringify(link)}`);
  assert(link.includes('doc=default'), `expected the link to carry the current (freshly-loaded, never-saved-under-another-id) document's own id, got ${JSON.stringify(link)}`);

  // --- Switching to "Can edit" updates the link live, no separate
  // Generate step. ---
  await page.selectOption('#share-mode', 'edit');
  link = await page.locator('#share-link').inputValue();
  assert(link.includes('share=edit'), `expected the link to update to share=edit, got ${JSON.stringify(link)}`);

  // --- Copy Link puts the current link on the system clipboard and
  // shows a confirmation hint. ---
  assert(!(await page.isVisible('#share-copied-hint')), 'expected the copied hint hidden before Copy Link is clicked');
  await page.click('#share-copy');
  assert(await page.isVisible('#share-copied-hint'), 'expected the copied hint to appear immediately after Copy Link (shown synchronously, before the clipboard write itself completes)');
  // The actual clipboard write happens in its own goroutine (see
  // share.go's copyShareLink -- WriteClipboardText blocks on a real
  // Promise, which can never run directly in a DOM event callback),
  // so poll for it rather than assuming it landed by the time the
  // click handler above returned.
  await page.waitForFunction(
    async (want: string) => (await navigator.clipboard.readText()) === want,
    link,
    { timeout: 5000 },
  );
  const clip = await page.evaluate(() => navigator.clipboard.readText());
  assert(clip === link, `expected the clipboard to hold the shown link, got ${JSON.stringify(clip)}`);

  await page.click('#share-close');
  assert(!(await page.isVisible('#share-panel')), 'expected the Share panel closed');

  // Reset back to the default so this script leaves no state behind
  // for whatever runs against this same server next.
  await page.click('#toolbar-settings');
  await page.selectOption('#settings-storage-backend', 'localstorage');
  await page.click('#settings-save');

  report(errors);
  await browser.close();

  // --- Opening a ?doc=&share=view link forces View mode on load,
  // regardless of whatever Edit/View state this browser last had (no
  // localStorage carries over -- launchEditor's own newPage is a fresh
  // context each call). No ?server= here on purpose: this only needs
  // to exercise newEditor's own parseShareParams/viewMode wiring, not
  // an actual cross-server document load, so it deliberately doesn't
  // need a mocked network backend either. ---
  {
    const { browser, page, errors } = await launchEditor(port, chromiumPath, '?doc=shared123&share=view');
    const viewBtnClass = await page.getAttribute('#toolbar-viewmode', 'class');
    assert(
      (viewBtnClass || '').includes('active'),
      `expected a ?share=view link to force View mode on load, got #toolbar-viewmode class=${JSON.stringify(viewBtnClass)}`,
    );
    report(errors);
    await browser.close();
  }

  // --- A plain reload (no share params) starts back in Edit mode, as
  // it always did -- confirms the share-link override doesn't leak
  // into ordinary loads. ---
  {
    const { browser, page, errors } = await launchEditor(port, chromiumPath, '');
    const viewBtnClass = await page.getAttribute('#toolbar-viewmode', 'class');
    assert(
      !(viewBtnClass || '').includes('active'),
      `expected an ordinary load (no share params) to start in Edit mode, got #toolbar-viewmode class=${JSON.stringify(viewBtnClass)}`,
    );
    report(errors);
    await browser.close();
  }
})();
