// verify_versions.ts drives Document versioning end to end (task #157,
// storage/versions.go's own IndexedDBVersionStore, versions.go's own
// panel wiring): "Save Version Now" (a Window.Prompt dialog, the same
// pattern verify_tags.ts's own Tag prompt already exercises) really
// persists a snapshot of the document's current text, the panel lists
// every saved version newest first with its own label (or "Unlabeled"
// when the prompt was left blank/cancelled), Restore (after confirming
// the browser dialog it raises) really replaces the live document's own
// text with that version's, and Delete (after its own confirmation)
// really removes one from the list. The panel opens through the File
// menu's own Version History… item -- there's no standalone toolbar
// button for it, the same posture task #127 already established for
// Open Documents…/Language…/Account…/Share….
import { assert, docState, field, clearDoc, clickCanvas, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await clickCanvas(canvas, 10, 10);
  await page.keyboard.type('First version text');

  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-versions');
  await page.waitForSelector('#version-panel:not(.hidden)');

  // Nothing saved yet.
  await page.waitForSelector('.version-empty');
  assert((await page.locator('.version-empty').textContent())!.includes('No versions saved'),
    'an empty version history should say so, not show a blank list');

  // Save Version Now, labeled.
  page.once('dialog', async d => { await d.accept('Draft one'); });
  await page.click('#version-save-now');
  await page.waitForSelector('.version-item');
  let items = page.locator('.version-item');
  assert(await items.count() === 1, `expected 1 saved version, got ${await items.count()}`);
  assert((await items.first().locator('.version-item-label').textContent()) === 'Draft one',
    'the saved version should show the label entered in the prompt');

  // Edit the document, then save a second, unlabeled version (a
  // cancelled/blank prompt still saves -- see saveNamedVersion's own
  // doc comment for why that's not treated as "abort" the way an empty
  // Tags prompt is).
  await page.click('#version-close');
  await clickCanvas(canvas, 10, 10);
  await page.keyboard.press('Control+a');
  await page.keyboard.type('Second version text');

  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-versions');
  await page.waitForSelector('#version-panel:not(.hidden)');
  page.once('dialog', async d => { await d.dismiss(); });
  await page.click('#version-save-now');
  await page.waitForFunction(() => document.querySelectorAll('.version-item').length === 2);
  items = page.locator('.version-item');
  assert(await items.count() === 2, `expected 2 saved versions, got ${await items.count()}`);
  // Newest first: the just-saved, unlabeled version is item 0.
  assert((await items.nth(0).locator('.version-item-label').textContent()) === 'Unlabeled',
    'a cancelled/blank label prompt should still save, shown as "Unlabeled"');
  assert((await items.nth(1).locator('.version-item-label').textContent()) === 'Draft one',
    'the earlier labeled version should still be listed, one row down');

  // Restore the older ("Draft one") version -- after confirming the
  // browser dialog restoreVersion raises -- and check the live
  // document's own text really reverted.
  page.once('dialog', async d => { await d.accept(); });
  await items.nth(1).locator('button', { hasText: 'Restore' }).click();
  await page.waitForSelector('#version-panel.hidden', { state: 'hidden' });
  await page.waitForTimeout(300);
  let state = await docState(page);
  assert(field(state, 'text') === 'First version text',
    `expected the restored document's own text, got text=${JSON.stringify(field(state, 'text'))}`);

  // The restore itself was also saved through ed.storage -- reloading
  // the page (simulated here by re-opening the document manager and
  // confirming nothing crashed/reverted the restore) is out of scope
  // for this file; verify_docmanager.ts's own reload-adjacent coverage
  // is the closest existing precedent, not duplicated here.

  // Delete the now-current-again "Draft one" version.
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-versions');
  await page.waitForSelector('#version-panel:not(.hidden)');
  await page.waitForSelector('.version-item');
  items = page.locator('.version-item');
  assert(await items.count() === 2, `expected both versions still listed before delete, got ${await items.count()}`);
  page.once('dialog', async d => { await d.accept(); });
  await items.nth(1).locator('button', { hasText: 'Delete' }).click();
  await page.waitForFunction(() => document.querySelectorAll('.version-item').length === 1);
  items = page.locator('.version-item');
  assert(await items.count() === 1, `expected 1 saved version after delete, got ${await items.count()}`);
  assert((await items.first().locator('.version-item-label').textContent()) === 'Unlabeled',
    'the remaining version after delete should be the one that was not deleted');

  await browser.close();
  report(errors);
})().catch(err => {
  console.error(err);
  process.exit(1);
});
