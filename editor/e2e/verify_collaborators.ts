// verify_collaborators.ts drives task #140's own "People with access"
// section inside #share-panel: real per-user Owner/Editor/Viewer
// sharing, layered on top of task #141's identity and enforced
// server-side by gojiberry/docstore's ACL (see that repo's own
// acl.go) -- not exercised here (no live docstore/auth server in this
// e2e harness), so every /auth/* and /docs/{id}/acl call is mocked via
// page.route, the same "intercept, don't trust a real socket"
// approach verify_identity.ts's own unreachable-server case and
// verify_canvascontextmenu.ts's mocked Translate backend already
// take. What's under test is collaborators.go's own client-side
// wiring: the four mutually-exclusive People-with-access states, and
// that Invite/Remove send the right ACL back.
import { assert, report, launchEditor } from './testkit';
import type { Page } from 'playwright';

async function configureRemoteAndSignIn(page: Page, port: string): Promise<void> {
  await page.evaluate(() => localStorage.setItem('opendocs-auth-token', 'fake-token'));
  await page.click('#toolbar-settings');
  await page.selectOption('#settings-storage-backend', 'remote');
  await page.fill('#settings-storage-remote-url', 'https://fakedocstore.test');
  await page.click('#settings-save');
  // openAccountPanel's own refreshCurrentUser (identity.go) is what
  // actually resolves the mocked /auth/me into ed.currentUser --
  // opening Share alone never calls it.
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-account');
  await page.waitForFunction(() => (document.getElementById('account-content')?.textContent || '').includes('Signed in as'), null, { timeout: 5000 });
  await page.click('#account-close');
}

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;

  // --- Signed out entirely: People asks you to sign in. ---
  {
    const { browser, page, errors } = await launchEditor(port, chromiumPath, '');
    await page.route('**/fakedocstore.test/**', route => {
      const url = route.request().url();
      if (url.endsWith('/auth/me')) {
        return route.fulfill({ status: 401, body: 'sign in required' });
      }
      return route.continue();
    });
    await page.click('#toolbar-settings');
    await page.selectOption('#settings-storage-backend', 'remote');
    await page.fill('#settings-storage-remote-url', 'https://fakedocstore.test');
    await page.click('#settings-save');

    await page.click('#toolbar-file-btn');
    await page.click('#file-menu-share');
    await page.waitForTimeout(200);
    assert(await page.isVisible('#people-signin-required'), 'expected the sign-in-required People state with nobody signed in');
    assert(!(await page.isVisible('#people-content')), 'expected the real People content hidden with nobody signed in');

    report(errors);
    await browser.close();
  }

  // --- Signed in, but not this document's own Owner (403): a clear
  // message, not the management UI, and no crash. ---
  {
    const { browser, page, errors } = await launchEditor(port, chromiumPath, '');
    await page.route('**/fakedocstore.test/**', route => {
      const url = route.request().url();
      if (url.endsWith('/auth/me')) {
        return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ ID: 'test:sub', Email: 'notowner@example.com', Name: 'Not Owner' }) });
      }
      if (url.endsWith('/acl') && route.request().method() === 'GET') {
        return route.fulfill({ status: 403, body: 'forbidden' });
      }
      return route.continue();
    });
    await configureRemoteAndSignIn(page, port);

    await page.click('#toolbar-file-btn');
    await page.click('#file-menu-share');
    await page.waitForFunction(() => !document.getElementById('people-owner-only')?.classList.contains('hidden'), null, { timeout: 5000 });
    assert(await page.isVisible('#people-owner-only'), 'expected the owner-only message on a 403');
    assert(!(await page.isVisible('#people-content')), 'expected the real People content hidden on a 403');

    report(errors);
    await browser.close();
  }

  // --- Signed in as the real Owner: the collaborator list renders,
  // and Invite/Remove PUT the expected ACL back. ---
  {
    const { browser, page, errors } = await launchEditor(port, chromiumPath, '');
    let currentACL = { owner: 'owner@example.com', grants: { 'viewer@example.com': 'viewer' } as Record<string, string> };
    const putBodies: unknown[] = [];
    await page.route('**/fakedocstore.test/**', route => {
      const url = route.request().url();
      if (url.endsWith('/auth/me')) {
        return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ ID: 'test:owner-sub', Email: 'owner@example.com', Name: 'Owner' }) });
      }
      if (url.endsWith('/acl') && route.request().method() === 'GET') {
        return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(currentACL) });
      }
      if (url.endsWith('/acl') && route.request().method() === 'PUT') {
        const body = JSON.parse(route.request().postData() || '{}');
        putBodies.push(body);
        currentACL = { owner: 'owner@example.com', grants: body.grants || {} };
        return route.fulfill({ status: 204 });
      }
      return route.continue();
    });
    await configureRemoteAndSignIn(page, port);

    await page.click('#toolbar-file-btn');
    await page.click('#file-menu-share');
    await page.waitForFunction(() => !document.getElementById('people-content')?.classList.contains('hidden'), null, { timeout: 5000 });
    let listText = await page.locator('#people-list').textContent();
    assert(listText!.includes('owner@example.com') && listText!.includes('Owner'), `expected the Owner listed, got ${JSON.stringify(listText)}`);
    assert(listText!.includes('viewer@example.com') && listText!.includes('Viewer'), `expected the existing Viewer grant listed, got ${JSON.stringify(listText)}`);

    // --- Invite a new Editor. ---
    await page.fill('#people-invite-email', 'editor@example.com');
    await page.selectOption('#people-invite-role', 'editor');
    await page.click('#people-invite-add');
    await page.waitForFunction(() => (document.getElementById('people-list')?.textContent || '').includes('editor@example.com'), null, { timeout: 5000 });
    listText = await page.locator('#people-list').textContent();
    assert(listText!.includes('editor@example.com') && listText!.includes('Editor'), `expected the newly-invited Editor listed, got ${JSON.stringify(listText)}`);
    assert(listText!.includes('viewer@example.com'), 'expected the pre-existing Viewer grant to survive an unrelated invite');
    const lastPut = putBodies[putBodies.length - 1] as { owner?: string; grants?: Record<string, string> };
    assert(lastPut.grants?.['editor@example.com'] === 'editor', `expected the PUT body to carry the new grant, got ${JSON.stringify(lastPut)}`);
    assert(lastPut.grants?.['viewer@example.com'] === 'viewer', `expected the PUT body to preserve the existing grant, got ${JSON.stringify(lastPut)}`);

    // --- Remove the original Viewer. ---
    await page.locator('.people-item', { hasText: 'viewer@example.com' }).getByRole('button', { name: 'Remove' }).click();
    await page.waitForFunction(() => !(document.getElementById('people-list')?.textContent || '').includes('viewer@example.com'), null, { timeout: 5000 });
    listText = await page.locator('#people-list').textContent();
    assert(!listText!.includes('viewer@example.com'), 'expected the removed Viewer gone from the list');
    assert(listText!.includes('editor@example.com'), 'expected the unrelated Editor grant to survive the removal');

    report(errors);
    await browser.close();
  }
})();
