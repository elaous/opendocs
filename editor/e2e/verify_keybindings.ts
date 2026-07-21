// verify_keybindings.ts drives task #125's own rebindable key-binding
// table end to end: the Shortcuts panel's new Commands section
// (#shortcuts-panel, keybindings.go/editor/model/keybinding.go)
// reflects each command's real current binding, a "Change" button
// actually captures the next keydown as a new binding (verified both
// by the panel's own displayed text and by the *old* key no longer
// firing while the *new* one does), a conflicting combination is
// rejected rather than silently double-bound, Escape cancels an
// in-progress capture, Reset to Defaults restores every command at
// once, and a rebind survives a reload (LocalStorage, not just this
// session's own in-memory state).
import { assert, clearDoc, hasActiveClass, refocus, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  let { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  let box = (await canvas.boundingBox())!;
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('hello world');
  await page.keyboard.press('Control+a');

  // --- The panel shows Bold's own real default binding, not a blank
  // placeholder. ---
  await page.click('#toolbar-shortcuts');
  await page.waitForSelector('#shortcuts-panel:not(.hidden)');
  assert(
    (await page.locator('#keybinding-bold-value').textContent()) === 'Ctrl+B',
    'Bold should show its own default binding Ctrl+B',
  );

  // --- Rebinding Bold to Ctrl+M takes effect: the panel shows the new
  // binding, the *new* key toggles Bold, and the *old* key (Ctrl+B) no
  // longer does. ---
  await page.click('#keybinding-bold-change');
  await page.waitForSelector('#keybinding-recording-hint:not(.hidden)');
  await page.keyboard.press('Control+m');
  assert(
    (await page.locator('#keybinding-bold-value').textContent()) === 'Ctrl+M',
    'Bold should show its own newly-recorded binding Ctrl+M',
  );
  await page.click('#shortcuts-close');
  await refocus(page);

  assert(!(await hasActiveClass(page, '#toolbar-bold')), 'Bold starts unpressed before exercising the new binding');
  await page.keyboard.press('Control+b');
  assert(!(await hasActiveClass(page, '#toolbar-bold')), 'the old Ctrl+B binding should no longer toggle Bold');
  await page.keyboard.press('Control+m');
  assert(await hasActiveClass(page, '#toolbar-bold'), 'the newly-recorded Ctrl+M should toggle Bold');
  await page.keyboard.press('Control+m');
  assert(!(await hasActiveClass(page, '#toolbar-bold')), 'Ctrl+M toggles Bold back off too');

  // --- Trying to rebind Italic to the same Ctrl+M is rejected: the
  // hint names the conflicting command, and Italic's own binding
  // doesn't change. ---
  await page.click('#toolbar-shortcuts');
  await page.waitForSelector('#shortcuts-panel:not(.hidden)');
  const italicBefore = await page.locator('#keybinding-italic-value').textContent();
  await page.click('#keybinding-italic-change');
  await page.keyboard.press('Control+m');
  const hint = (await page.locator('#keybinding-recording-hint').textContent()) || '';
  assert(hint.includes('Bold'), `expected the conflict hint to name Bold, got: ${hint}`);
  assert(
    (await page.locator('#keybinding-italic-value').textContent()) === italicBefore,
    'Italic should keep its own prior binding after a rejected conflicting capture',
  );

  // --- Escape cancels the still-in-progress capture from above
  // without applying anything. ---
  await page.keyboard.press('Escape');
  await page.waitForSelector('#keybinding-recording-hint.hidden', { state: 'hidden' });
  assert(
    (await page.locator('#keybinding-italic-value').textContent()) === italicBefore,
    'Italic should be untouched after Escape cancels the capture',
  );

  // --- Reset to Defaults restores Bold's own original Ctrl+B, not
  // just Italic's (which was never actually changed above). ---
  await page.click('#keybindings-reset');
  assert(
    (await page.locator('#keybinding-bold-value').textContent()) === 'Ctrl+B',
    'Reset to Defaults should restore Bold to Ctrl+B',
  );
  await page.click('#shortcuts-close');
  await refocus(page);
  await page.keyboard.press('Control+b');
  assert(await hasActiveClass(page, '#toolbar-bold'), 'Ctrl+B should toggle Bold again after Reset to Defaults');
  await page.keyboard.press('Control+b');

  // --- A rebind survives a reload -- LocalStorage, not just this
  // session's own in-memory ed.keyBindings. ---
  await page.click('#toolbar-shortcuts');
  await page.waitForSelector('#shortcuts-panel:not(.hidden)');
  await page.click('#keybinding-bold-change');
  await page.waitForSelector('#keybinding-recording-hint:not(.hidden)');
  await page.keyboard.press('Control+m');
  assert(
    (await page.locator('#keybinding-bold-value').textContent()) === 'Ctrl+M',
    'Bold should show Ctrl+M right after this second rebind, before reloading',
  );
  await page.click('#shortcuts-close');

  await page.reload({ waitUntil: 'networkidle' });
  await page.waitForTimeout(800);
  await page.click('#toolbar-shortcuts');
  await page.waitForSelector('#shortcuts-panel:not(.hidden)');
  assert(
    (await page.locator('#keybinding-bold-value').textContent()) === 'Ctrl+M',
    'Bold should still show Ctrl+M after a reload',
  );
  await page.click('#keybindings-reset');
  await page.click('#shortcuts-close');

  report(errors);
  await browser.close();
})();
