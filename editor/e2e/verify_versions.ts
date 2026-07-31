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

  // --- Task #226's own periodic autosave: a version gets saved
  // automatically on a timer, not only via the manual "Save Version
  // Now" button, but only when the document actually changed since
  // the last snapshot (manual or automatic) -- see
  // autoSaveVersionIfDirty's own doc comment (versions.go). A fresh
  // editor instance with ?versionAutosaveMs= (versionAutosaveIntervalMs's
  // own doc comment, main.gox) drives the real periodic code path on a
  // short interval instead of production's 10-minute default, which
  // would be far too long to actually wait out here. ---
  // 3s (not something as short as 500ms): a typed edit needs to
  // finish comfortably inside a single tick's own window, or the timer
  // could legitimately catch it mid-edit and save a *different*,
  // real, non-duplicate snapshot of the in-progress text -- correct,
  // expected behavior for a periodic snapshot mechanism (any interval
  // has this same property, including production's own 10-minute one,
  // just far less likely to ever land mid-keystroke there), not
  // something this test should be flaky against.
  const periodicIntervalMs = 4000;
  const periodic = await launchEditor(port, chromiumPath, `?versionAutosaveMs=${periodicIntervalMs}`);
  await clearDoc(periodic.page, (await periodic.canvas.boundingBox())!);
  await clickCanvas(periodic.canvas, 10, 10);
  await periodic.page.keyboard.type('content worth snapshotting');

  await periodic.page.click('#toolbar-file-btn');
  await periodic.page.click('#file-menu-versions');
  await periodic.page.waitForSelector('#version-panel:not(.hidden)');
  await periodic.page.waitForSelector('.version-item', { timeout: periodicIntervalMs + 4000 });
  let periodicItems = periodic.page.locator('.version-item');
  assert(await periodicItems.count() === 1, `expected the periodic timer to save exactly 1 version once, got ${await periodicItems.count()}`);
  assert((await periodicItems.first().locator('.version-item-label').textContent()) === 'Autosaved',
    'the periodic version should be labeled "Autosaved", distinguishing it from a manually-saved one');

  // No further edits happened -- waiting out several more ticks should
  // not add a second, identical "Autosaved" version (autoSaveVersionIfDirty's
  // own dedup against lastVersionSnapshotText).
  await periodic.page.waitForTimeout(periodicIntervalMs * 3 + 1000);
  periodicItems = periodic.page.locator('.version-item');
  assert(await periodicItems.count() === 1, `expected no duplicate version from an unedited document, got ${await periodicItems.count()}`);

  // Edit again, close the panel (so the next tick's own "only refresh
  // an open panel" branch is exercised too, not just the always-open
  // case above), then confirm a second periodic version lands once
  // it's reopened.
  await periodic.page.click('#version-close');
  await clickCanvas(periodic.canvas, 10, 10);
  await periodic.page.keyboard.press('End');
  await periodic.page.keyboard.type(' -- edited again');
  await periodic.page.waitForTimeout(periodicIntervalMs + 1000);
  await periodic.page.click('#toolbar-file-btn');
  await periodic.page.click('#file-menu-versions');
  await periodic.page.waitForSelector('#version-panel:not(.hidden)');
  await periodic.page.waitForFunction(() => document.querySelectorAll('.version-item').length === 2, null, { timeout: periodicIntervalMs + 4000 });
  periodicItems = periodic.page.locator('.version-item');
  assert(await periodicItems.count() === 2, `expected a second periodic version after a further edit, got ${await periodicItems.count()}`);

  await periodic.browser.close();

  report([...errors, ...periodic.errors]);
})().catch(err => {
  console.error(err);
  process.exit(1);
});
