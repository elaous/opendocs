// verify_signingate.ts drives task #170's own login-gate build flag
// end to end, against the dedicated `main.wasm` build
// authgate_test.go's own TestSignInGateEndToEnd compiles with
// -X github.com/elaous/opendocs/editor.requireSignInBuildFlag=1 (the
// same flag `make wasm-signin-required` sets, with no dev bypass) --
// unlike every other e2e script in this directory, which all share
// the one plain build TestEditorEndToEnd's own httptest server serves.
//
// Doesn't use testkit's launchEditor: with the gate up, Main() returns
// before ed.wire() ever runs, so the Settings panel's own UI (which
// every other test configuring StorageRemoteURL relies on) is never
// wired either. AppConfig.StorageRemoteURL has to be seeded into
// localStorage directly, before the page's own scripts run
// (page.addInitScript, not page.evaluate after navigation -- Main()
// reads it synchronously at boot, well before any post-navigation
// test code could get a word in).
import { chromium } from 'playwright';
import { assert, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;

  // --- With no document server configured at all, the gate still
  // shows (sign-in is required, but there's nothing to sign in
  // against) with a message explaining why, the same degraded-state
  // posture the Account panel already takes in verify_identity.ts. ---
  {
    const browser = await chromium.launch({ executablePath: chromiumPath, args: ['--no-sandbox'] });
    const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
    const errors: string[] = [];
    page.on('console', msg => { if (msg.type() === 'error') errors.push(msg.text()); });
    page.on('pageerror', err => errors.push(String(err)));

    await page.goto(`http://localhost:${port}/index.html`, { waitUntil: 'networkidle' });
    await page.waitForTimeout(800);

    assert(await page.isVisible('#signin-gate'), 'expected #signin-gate visible with no document server configured');
    const content = await page.locator('#signin-gate-content').textContent();
    assert(content?.includes('no document server is configured'),
      `expected a no-server-configured explanation, got ${JSON.stringify(content)}`);

    report(errors);
    await browser.close();
  }

  // --- With a document server configured and a provider registered,
  // the gate lists a real "Sign in with ..." button, and clicking it
  // navigates the whole page to that provider's own login URL --
  // exactly identity.go's beginSignIn, reused as-is by the gate. ---
  {
    const browser = await chromium.launch({ executablePath: chromiumPath, args: ['--no-sandbox'] });
    const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
    const errors: string[] = [];
    page.on('console', msg => { if (msg.type() === 'error') errors.push(msg.text()); });
    page.on('pageerror', err => errors.push(String(err)));

    await page.route('**/fakedocstore.test/auth/providers', route => route.fulfill({
      status: 200, contentType: 'application/json',
      body: JSON.stringify([{ name: 'google', displayName: 'Google' }]),
    }));
    await page.route('**/fakedocstore.test/auth/google/login**', route => route.fulfill({
      status: 200, contentType: 'text/html', body: '<html><body>mock provider login page</body></html>',
    }));

    await page.addInitScript((cfg) => {
      localStorage.setItem('opendocs-editor-config', JSON.stringify(cfg));
    }, { storageRemoteURL: 'https://fakedocstore.test' });

    await page.goto(`http://localhost:${port}/index.html`, { waitUntil: 'networkidle' });
    await page.waitForTimeout(800);

    assert(await page.isVisible('#signin-gate'), 'expected #signin-gate visible with a document server configured but nobody signed in');
    const content = await page.locator('#signin-gate-content').textContent();
    assert(content?.includes('Sign in with Google'), `expected a Google sign-in button, got ${JSON.stringify(content)}`);

    await page.click('#signin-gate-content button');
    await page.waitForURL('**/auth/google/login**', { timeout: 5000 });
    assert(page.url().includes('/auth/google/login'),
      `expected clicking the provider button to navigate to its own login URL, got ${page.url()}`);

    report(errors);
    await browser.close();
  }
})().catch(err => {
  console.error(err);
  process.exit(1);
});
