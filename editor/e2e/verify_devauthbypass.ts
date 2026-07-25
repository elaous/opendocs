// verify_devauthbypass.ts drives task #170's own dev/test auth-bypass
// build flag end to end, against the dedicated `main.wasm` build
// authgate_test.go's own TestDevAuthBypassEndToEnd compiles with both
// -X github.com/elaous/OnDesign/editor.requireSignInBuildFlag=1 and
// -X github.com/elaous/OnDesign/editor.devAuthBypassBuildFlag=1 (the
// same flags `make wasm-dev` sets) -- unlike every other e2e script in
// this directory, which all share the one plain build
// TestEditorEndToEnd's own httptest server serves.
import { assert, clearDoc, clickCanvas, docState, field, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  // --- The gate never shows: the dev bypass installs a fixed identity
  // in place of the sign-in requirement outright, before Main() ever
  // reaches the point where it would otherwise show #signin-gate. ---
  assert(!(await page.isVisible('#signin-gate')), 'expected #signin-gate to stay hidden under the dev auth bypass');

  // --- The rest of the app is fully wired and usable -- proving
  // Main() actually proceeded past the gate check into ed.wire() and
  // the rest of normal startup, not just that the overlay itself
  // happens to be invisible. ---
  const box = (await canvas.boundingBox())!;
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('hello from dev bypass');
  const state = await docState(page);
  assert(field(state, 'text') === 'hello from dev bypass',
    `expected typing to work normally under the dev bypass, got ${JSON.stringify(field(state, 'text'))}`);

  // --- ed.currentUser reflects the fixed, obviously-fake dev identity
  // (authgate.go's devUser), not an empty/unauthenticated state. ---
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-account');
  await page.waitForTimeout(150);
  const content = await page.locator('#account-content').textContent();
  assert(content?.includes('Signed in as Dev User'),
    `expected the fixed dev identity signed in, got ${JSON.stringify(content)}`);

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
