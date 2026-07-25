// verify_i18n_ui.ts drives the UI-language picker end to end
// (config.go's own settings-ui-language, applyUILanguage in i18n.go):
// switching to Spanish actually changes real, rendered toolbar/File
// menu text immediately (no reload needed, since applyConfig calls
// applyUILanguage directly), the choice persists across a reload (the
// same LocalStorage-backed config every other Settings field already
// uses), and switching back to English restores the exact original
// text -- not just "stops showing Spanish," a real round trip.
import { assert, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, errors } = await launchEditor(port, chromiumPath, '');

  const boldTitle = () => page.locator('#toolbar-bold').getAttribute('title');
  const newDocLabel = () => page.locator('#file-menu-new-label').textContent();
  const titleOptionLabel = () => page.locator('#toolbar-style option[value="Title"]').textContent();

  assert(await boldTitle() === 'Bold (Ctrl/Cmd+B)', `expected the English tooltip before any language change, got ${JSON.stringify(await boldTitle())}`);

  await page.click('#toolbar-settings');
  assert(await page.locator('#settings-ui-language').inputValue() === '', 'the UI language field starts on English ("")');
  await page.selectOption('#settings-ui-language', 'es');
  await page.click('#settings-save');

  const spanishBoldTitle = await boldTitle();
  assert(spanishBoldTitle !== null && spanishBoldTitle !== 'Bold (Ctrl/Cmd+B)' && spanishBoldTitle.length > 0, `expected a real, different Spanish tooltip immediately after Save, got ${JSON.stringify(spanishBoldTitle)}`);
  assert(await page.locator('#toolbar-bold').getAttribute('aria-label') === spanishBoldTitle, 'aria-label was updated alongside title, not left stale');

  await page.click('#toolbar-file-btn');
  const spanishNewDocLabel = await newDocLabel();
  assert(spanishNewDocLabel !== null && spanishNewDocLabel !== 'New Document' && spanishNewDocLabel!.length > 0, `expected a real, different Spanish File menu label, got ${JSON.stringify(spanishNewDocLabel)}`);
  // The icon alongside this label must survive the label swap (the
  // whole point of wrapping it in its own id'd span rather than
  // setting the button's own textContent) -- Material Symbols ligature
  // text renders as a real glyph once the font's loaded, but the
  // underlying DOM node (and its own aria-hidden text) is untouched
  // either way.
  const iconStillPresent = await page.locator('#file-menu-new .material-symbols-outlined').count();
  assert(iconStillPresent === 1, `expected the file menu item's own icon span to survive the label translation, found ${iconStillPresent}`);
  const titleOption = await titleOptionLabel();
  assert(titleOption !== null && titleOption !== 'Title' && titleOption!.length > 0, `expected the Paragraph style dropdown's own "Title" option to translate too, got ${JSON.stringify(titleOption)}`);
  await page.keyboard.press('Escape');

  // --- Persists across a reload, loaded from LocalStorage at boot
  // the same way every other Settings field already does. ---
  await page.reload({ waitUntil: 'networkidle' });
  await page.waitForTimeout(800);
  assert(await boldTitle() === spanishBoldTitle, `expected the Spanish tooltip to survive a reload, got ${JSON.stringify(await boldTitle())}`);

  // --- Switching back to English restores the exact original text,
  // not just "whatever happens to be there." ---
  await page.click('#toolbar-settings');
  assert(await page.locator('#settings-ui-language').inputValue() === 'es', 'the field reflects the just-reloaded Spanish choice');
  await page.selectOption('#settings-ui-language', '');
  await page.click('#settings-save');
  assert(await boldTitle() === 'Bold (Ctrl/Cmd+B)', `expected switching back to English to restore the exact original tooltip, got ${JSON.stringify(await boldTitle())}`);
  await page.click('#toolbar-file-btn');
  assert(await newDocLabel() === 'New Document', `expected switching back to English to restore the exact original File menu label, got ${JSON.stringify(await newDocLabel())}`);

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
