// verify_spellcheck.ts drives the spell checker's two further pieces
// beyond canvascontextmenu.go's own baseline coverage (flagging/
// suggestions/Add to Dictionary, already in verify_canvascontextmenu.ts):
// Tab-autocomplete (main.gox's OnKeyDown Tab case, spellcheck.go's
// tryAutocomplete) and the Settings panel's own "Spell check language"
// picker (langpack.go's download-then-cache flow, spellmodel.go's
// availableLanguages).
import type { Page } from 'playwright';
import { assert, docState, field, clearDoc, clickCanvas, report, launchEditor } from './testkit';

// openLanguagePanel opens #language-panel through its own real entry
// point -- the File menu's "Language…" item -- rather than reaching
// into the DOM directly, so this test also proves that entry point
// itself actually works.
async function openLanguagePanel(page: Page) {
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-language');
}

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;

  // Each browser launch already gets its own fresh, ephemeral profile
  // (launchEditor's own chromium.launch(), no userDataDir), but the
  // network-request-counting assertions below are only meaningful
  // against a *known-empty* dict cache -- explicitly deleting it
  // removes any dependency on that assumption rather than trusting it
  // silently, the same "don't assume, verify/force a clean starting
  // state" reasoning clearDoc already applies to document content.
  await page.evaluate(() => new Promise<void>(resolve => {
    const req = indexedDB.deleteDatabase('ondesign-dictcache');
    req.onsuccess = () => resolve();
    req.onerror = () => resolve();
    req.onblocked = () => resolve();
  }));

  // --- Tab-autocomplete: 3+ letters completes to a real dictionary
  // word, preserving the letters already typed and only inserting the
  // missing suffix. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('hel');
  await page.keyboard.press('Tab');
  await page.waitForTimeout(150);
  let state = await docState(page);
  let text = field(state, 'text')!;
  assert(text.startsWith('hel') && text.length > 3, `expected Tab to complete "hel" to a longer real word, got ${JSON.stringify(text)}`);

  // Below the 3-letter threshold, Tab does not autocomplete at all.
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('he');
  await page.keyboard.press('Tab');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'text') === 'he', `Tab should not autocomplete below 3 letters, got ${JSON.stringify(field(state, 'text'))}`);

  // No dictionary match: Tab falls through to its prior meaning
  // (bullet-level indent) -- a no-op outside a bullet list item, so
  // the text stays unchanged either way.
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('zzxxqqbaddd');
  await page.keyboard.press('Tab');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'text') === 'zzxxqqbaddd', `Tab with no dictionary match should not change the text, got ${JSON.stringify(field(state, 'text'))}`);

  // With a selection active, Tab never autocompletes (there's no
  // single well-defined "word before the cursor") -- falls through to
  // bullet indent, again a no-op outside a list.
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('hello world');
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight');
  await page.keyboard.press('Tab');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'text') === 'hello world', `Tab with a selection active should not autocomplete, got ${JSON.stringify(field(state, 'text'))}`);

  // Autocomplete is Edit-mode only, same as every other mutating Tab
  // behavior (task #133's own View mode).
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('hel');
  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);
  await page.evaluate(() => document.getElementById('editor-hidden-input')!.focus());
  await page.keyboard.press('Tab');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'text') === 'hel', `Tab-autocomplete should be a no-op in View mode, got ${JSON.stringify(field(state, 'text'))}`);
  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);

  // --- Settings: the "Spell check language" picker downloads a
  // language pack over the network the first time it's selected, and
  // caches it in IndexedDB so re-selecting it later -- even after a
  // full page reload -- never re-downloads it. Counting real network
  // requests (not just trusting the UI) is the only way to actually
  // prove the "cacheable" half of this, not just the "downloadable"
  // half. ---
  let esFetches = 0;
  await page.route('**/dict/es.txt.gz', route => {
    esFetches++;
    route.continue();
  });

  await openLanguagePanel(page);
  assert(await page.locator('#settings-spellcheck-language').inputValue() === 'en', 'spell check language starts on English, the default');
  await page.selectOption('#settings-spellcheck-language', 'es');
  await page.click('#settings-spellcheck-save');
  assert(await page.locator('#language-panel').isHidden(), 'Save closed the Language panel');

  await page.waitForFunction(() => {
    const s = document.getElementById('doc-state')!.textContent || '';
    return /spellLanguage=es/.test(s) && /spellLanguageLoading=false/.test(s);
  }, null, { timeout: 15000 });

  state = await docState(page);
  assert(field(state, 'spellLanguage') === 'es', `expected the active language to switch to es, got ${field(state, 'spellLanguage')}`);
  assert(field(state, 'spellLanguageLoading') === 'false', 'the Spanish pack should have finished downloading');
  assert(esFetches === 1, `expected exactly one network fetch for the Spanish pack, got ${esFetches}`);

  // Spanish is now the active dictionary: "hello" (not a Spanish
  // word) should be flagged, "hola" (a real Spanish word) should not.
  await page.evaluate(() => document.getElementById('editor-hidden-input')!.focus());
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('hola hello');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'spellRanges') === '5-10', `expected only "hello" (indices 5-10) flagged under the Spanish dictionary, got spellRanges=${field(state, 'spellRanges')}`);

  // Switching to English and back to Spanish within the same page
  // session reuses the in-memory dictionary -- still no new fetch.
  await openLanguagePanel(page);
  await page.selectOption('#settings-spellcheck-language', 'en');
  await page.click('#settings-spellcheck-save');
  await page.waitForTimeout(150);
  await openLanguagePanel(page);
  await page.selectOption('#settings-spellcheck-language', 'es');
  await page.click('#settings-spellcheck-save');
  await page.waitForTimeout(300);
  assert(esFetches === 1, `re-selecting an already-loaded language should not re-fetch it, got ${esFetches} total fetches`);

  // A full page reload starts a brand new wasm instance with an empty
  // in-memory languageDicts cache -- config.SpellCheckLanguage="es"
  // (persisted via LocalStorage) makes main()'s own startup call
  // ensureLanguageLoaded("es") again, which should find IndexedDB's
  // own cached copy and skip the network entirely.
  await page.reload();
  await page.waitForSelector('#editor-canvas');
  await page.waitForFunction(() => {
    const s = document.getElementById('doc-state')!.textContent || '';
    return /spellLanguage=es/.test(s) && /spellLanguageLoading=false/.test(s);
  }, null, { timeout: 15000 });
  assert(esFetches === 1, `reloading should load the Spanish pack from IndexedDB, not refetch it, got ${esFetches} total fetches`);

  // Reset back to English for cleanliness.
  await openLanguagePanel(page);
  await page.selectOption('#settings-spellcheck-language', 'en');
  await page.click('#settings-spellcheck-save');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'spellLanguage') === 'en', 'settings reset back to English for cleanliness');

  await browser.close();
  report(errors);
})().catch(err => {
  console.error(err);
  process.exit(1);
});
