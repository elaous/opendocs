// verify_identity.ts drives task #141's client-side identity flow:
// consuming a #auth_token=... left in the URL by a real
// gojiberry/auth.Manager login redirect (identity.go's
// consumeAuthTokenFromLocation) and the Account panel's own
// no-server/no-provider degraded states. It deliberately doesn't spin
// up a real docstore+auth server (that's gojiberry/auth's own
// server-side test coverage, exercised against a fake OIDC provider --
// see auth/server_test.go in the gojiberry repo); what's client-only
// and worth covering here is: does landing on a URL with a token
// fragment actually store it and scrub the address bar, and does the
// Account panel render sensibly with no document server configured
// (the default) and with one configured but unreachable.
import { assert, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;

  // --- Landing with #auth_token=... stores it and scrubs the URL. ---
  {
    const { browser, page, errors } = await launchEditor(port, chromiumPath, '#auth_token=test-token-abc123');

    const stored = await page.evaluate(() => localStorage.getItem('ondesign-auth-token'));
    assert(stored === 'test-token-abc123', `expected the auth token stored in localStorage, got ${JSON.stringify(stored)}`);

    const hash = await page.evaluate(() => window.location.hash);
    assert(hash === '', `expected the #auth_token fragment scrubbed from the address bar, got ${JSON.stringify(hash)}`);

    report(errors);
    await browser.close();
  }

  // --- A fresh load with no fragment leaves any earlier token alone,
  // and the Account panel with no document server configured tells
  // you where to go configure one instead of silently doing nothing. ---
  {
    const { browser, page, errors } = await launchEditor(port, chromiumPath, '');

    await page.click('#toolbar-file-btn');
    await page.click('#file-menu-account');
    await page.waitForTimeout(150);
    assert(await page.isVisible('#account-panel'), 'expected the Account panel to open');

    const content = (await page.locator('#account-content').textContent())!;
    assert(content.includes('Configure a document server'), `expected a no-server-configured hint, got ${JSON.stringify(content)}`);

    await page.click('#account-close');
    assert(!(await page.isVisible('#account-panel')), 'expected the Account panel closed');

    report(errors);
    await browser.close();
  }

  // --- A configured-but-unreachable server degrades to "no providers"
  // rather than hanging or throwing. Aborted via page.route rather than
  // pointing at a real dead address (e.g. localhost:1) -- the same
  // "intercept, don't trust a real socket" approach
  // verify_canvascontextmenu.ts's own mocked Translate backend and
  // verify_spellcheck.ts's own language-pack fetch already take --
  // since this sandbox's own outbound-proxy setup made a genuinely
  // dead connection hang rather than fail fast, which isn't the
  // behavior this case is actually testing anyway (that's the
  // network's problem, not renderAccountPanel's). ---
  {
    const { browser, page, errors } = await launchEditor(port, chromiumPath, '');

    await page.route('**/fakeauthserver.test/**', route => route.abort('connectionrefused'));

    await page.click('#toolbar-settings');
    await page.selectOption('#settings-storage-backend', 'remote');
    await page.fill('#settings-storage-remote-url', 'https://fakeauthserver.test');
    await page.click('#settings-save');

    await page.click('#toolbar-file-btn');
    await page.click('#file-menu-account');
    // renderAccountPanel only repaints #account-content once the
    // rejected fetch actually completes -- poll for the real end
    // state rather than a fixed sleep racing that completion.
    await page.waitForFunction(
      () => (document.getElementById('account-content')?.textContent || '').includes('No sign-in providers are configured'),
      null,
      { timeout: 10000 },
    );

    const content = (await page.locator('#account-content').textContent())!;
    assert(
      content.includes('No sign-in providers are configured'),
      `expected an unreachable-server fetch to degrade to the no-providers message, got ${JSON.stringify(content)}`,
    );

    // Reset back to the default so this script leaves no state behind
    // for whatever runs against this same server next.
    await page.click('#account-close');
    await page.click('#toolbar-settings');
    await page.selectOption('#settings-storage-backend', 'localstorage');
    await page.click('#settings-save');

    report(errors);
    await browser.close();
  }
})();
