// verify_signing.ts drives Digital signatures (task #98,
// model/signing.go's ECDSA sign/verify, signing.go's panel wiring) end
// to end: signing a document through the real File menu and panel
// dialog really appends a verifiable signature (read back via
// #doc-state's own signatures= field, main.gox's updateDebugState),
// editing the document afterward really flips it to "tampered" (the
// signature no longer verifies against the now-different content, not
// a separate dirty flag), and Remove really deletes one.
import { assert, docState, field, clearDoc, clickCanvas, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await clickCanvas(canvas, 10, 10);
  await page.keyboard.type('This is a contract.');

  async function openSigningPanel(): Promise<void> {
    await page.click('#toolbar-file-btn');
    await page.click('#file-menu-signing');
    await page.waitForSelector('#signing-panel:not(.hidden)');
  }

  await openSigningPanel();
  await page.waitForSelector('.signing-empty');
  assert((await page.locator('.signing-empty').textContent())!.includes('No signatures'),
    'an unsigned document should say so, not show a blank list');
  let fingerprint1 = (await page.locator('#signing-fingerprint').textContent())!;
  assert(fingerprint1.includes('fingerprint'), 'the panel should show the document\'s own current content fingerprint');

  // Sign the document, through the real Window.Prompt dialog.
  page.once('dialog', async d => { await d.accept('Alice'); });
  await page.click('#signing-sign-now');
  await page.waitForSelector('.signing-item');
  let items = page.locator('.signing-item');
  assert(await items.count() === 1, `expected 1 signature after signing, got ${await items.count()}`);
  assert((await items.first().locator('.signing-item-label').textContent()) === 'Alice',
    'the signature should show the name entered in the prompt');
  assert(await items.first().locator('.signing-item-status-valid').count() === 1,
    'a fresh, unmodified signature should show as Verified');

  let state = await docState(page);
  assert(field(state, 'signatures') === '1/valid', `expected signatures=1/valid, got ${field(state, 'signatures')}`);

  // A cancelled prompt signs nothing.
  page.once('dialog', async d => { await d.dismiss(); });
  await page.click('#signing-sign-now');
  await page.waitForTimeout(200);
  items = page.locator('.signing-item');
  assert(await items.count() === 1, 'a cancelled sign prompt should not add a signature');

  // Editing the document after signing flips the existing signature to
  // Tampered -- re-verified live, not a separate "was it edited" flag.
  await page.click('#signing-close');
  await clickCanvas(canvas, 10, 10);
  await page.keyboard.press('End');
  await page.keyboard.type(' Amended.');

  await openSigningPanel();
  await page.waitForSelector('.signing-item');
  assert(await page.locator('.signing-item-status-invalid').count() === 1,
    'editing the document after signing should show the existing signature as Tampered');
  state = await docState(page);
  assert(field(state, 'signatures') === '1/invalid', `expected signatures=1/invalid after editing, got ${field(state, 'signatures')}`);

  let fingerprint2 = (await page.locator('#signing-fingerprint').textContent())!;
  assert(fingerprint2 !== fingerprint1, 'the content fingerprint should change once the document\'s own content changes');

  // Remove (after confirming the browser dialog it raises) deletes it.
  page.once('dialog', async d => { await d.accept(); });
  await page.click('.signing-item button');
  await page.waitForSelector('.signing-empty');
  items = page.locator('.signing-item');
  assert(await items.count() === 0, 'Remove should delete the signature entirely');
  state = await docState(page);
  assert(field(state, 'signatures') === '', `expected no signatures= field once every signature is removed, got ${JSON.stringify(field(state, 'signatures'))}`);

  await browser.close();
  report(errors);
})().catch(err => {
  console.error(err);
  process.exit(1);
});
