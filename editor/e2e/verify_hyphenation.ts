// verify_hyphenation.ts drives task #97's own word-lookahead end to
// end: #doc-state's own hyphens field (a count of the current
// redraw's Layout.Hyphens, editor/layout.go's own soft, computed-at-
// layout-time break points) confirms a long English word narrowed
// into a tight column actually gets a hyphenated break instead of the
// plain character-level wrap every row still falls back to when no
// valid break point fits; and the Settings panel's own "Hyphenation"
// checkbox round-trips and actually gates it, the same convention
// verify_grammarcheck.ts already established for its own toggle.
import { assert, docState, field, clearDoc, clickCanvas, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  const oneWord = 'some internationalization';
  const longWords = 'some text internationalization and more internationalization words extraordinary communication';

  // --- Flagging: a single long word early in an otherwise-short line
  // fits a page-wide row whole (no hyphenation needed), but the same
  // word repeated across a long line narrowed to 4 columns forces at
  // least one break mid-word -- hyphens should go from 0 to >0. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type(oneWord);
  await page.waitForTimeout(150);
  let state = await docState(page);
  assert(field(state, 'hyphenationEnabled') === 'true', 'hyphenation should default to on');
  assert(field(state, 'hyphens') === '0', `expected no hyphenation needed at full page width, got hyphens=${field(state, 'hyphens')}`);

  await clearDoc(page, box);
  await page.keyboard.type(longWords);
  await page.click('#toolbar-columns-4');
  await page.waitForTimeout(150);
  state = await docState(page);
  const narrowHyphens = parseInt(field(state, 'hyphens')!, 10);
  assert(narrowHyphens > 0, `expected at least one hyphenated break once columns narrowed the row, got hyphens=${field(state, 'hyphens')}`);

  await page.click('#toolbar-columns-1');
  await page.waitForTimeout(150);

  // --- Settings panel: "Hyphenation" checkbox round-trips and
  // actually gates the break-point lookahead. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type(longWords);
  await page.click('#toolbar-columns-4');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(parseInt(field(state, 'hyphens')!, 10) > 0, 'sanity check: narrowed columns should already be hyphenating before disabling');

  await page.click('#toolbar-settings');
  assert(await page.locator('#settings-hyphenation-enabled').isChecked(), 'Hyphenation should default to checked in the Settings panel');
  await page.locator('#settings-hyphenation-enabled').uncheck();
  await page.click('#settings-save');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'hyphenationEnabled') === 'false', 'unchecking Hyphenation in Settings should turn it off');
  assert(field(state, 'hyphens') === '0', `hyphens should be 0 once disabled (plain character wrap instead), got hyphens=${field(state, 'hyphens')}`);

  await page.click('#toolbar-settings');
  assert(!(await page.locator('#settings-hyphenation-enabled').isChecked()), 'reopening Settings should show the persisted unchecked state');
  await page.locator('#settings-hyphenation-enabled').check();
  await page.click('#settings-save');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'hyphenationEnabled') === 'true', 're-checking Hyphenation in Settings should turn it back on');
  assert(parseInt(field(state, 'hyphens')!, 10) > 0, 'the narrowed row should be hyphenating again once re-enabled');

  await browser.close();
  report(errors);
})().catch(err => {
  console.error(err);
  process.exit(1);
});
