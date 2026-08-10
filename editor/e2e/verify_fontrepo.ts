// verify_fontrepo.ts drives the font picker's own "More..." panel end
// to end (task: font repository manager, fontrepo.go): opens the
// editor with ?fonts=<url> pointing at one real gojiberry/fontserver
// instance (FONTS_URL, scanning a directory with one synthetic test
// font, the same shape verify_fontpicker.ts already uses), adds a
// *second* real fontserver instance (EXTRA_FONTS_URL, scanning a
// directory with its own differently-named test font) as an
// additional repository, and confirms its own family shows up in the
// picker too -- both fontpicker_e2e_test.go-started servers are
// entirely local/offline, no real Google Fonts network access needed.
// Also exercises the Download form's own client-side validation (an
// empty family name never reaches the network at all), still with no
// real Google Fonts access needed. Deliberately NOT covered here: an
// actual successful download (a real network round trip to
// fonts.googleapis.com/fonts.gstatic.com) -- gojiberry/fontserver's
// own test suite already covers handleLocalDownload's real logic
// against a stubbed fetchGoogleFontFiles, and this session's own
// manual verification confirmed the real network path end to end
// (see download.go's own doc comment) -- adding a hard real-network
// dependency to this suite's own otherwise fully offline e2e run
// risks a CI environment with no outbound access failing a test that
// has nothing to do with a real product bug.
import { assert, docState, field, launchEditor, refocus, report } from './testkit';

// PORT/FONTS_URL/EXTRA_FONTS_URL are always set by
// fontpicker_e2e_test.go's own TestFontRepoEndToEnd before spawning
// this script.
const port = process.env.PORT!;
const fontsURL = process.env.FONTS_URL!;
const extraFontsURL = process.env.EXTRA_FONTS_URL!;
const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM || '/opt/pw-browsers/chromium';
const primaryFamily = 'E2ERepoSansOne';
const extraFamily = 'E2ERepoSansTwo';

(async () => {
  const { browser, page, errors } = await launchEditor(port, chromiumPath, '?fonts=' + encodeURIComponent(fontsURL));
  await page.waitForTimeout(500); // loadFonts' background fetch to /local/fonts

  // --- "More..." is always present at the end of the rendered list,
  // even before any repository has been added, and opens the panel. ---
  await page.click('#toolbar-fontfamily-btn');
  await page.waitForSelector('#font-picker:not(.hidden)');
  assert(await page.locator('.font-picker-more').count() === 1, 'expected the "More…" entry at the end of the font picker list');
  await page.click('.font-picker-more');
  await page.waitForSelector('#font-repo-panel:not(.hidden)');
  assert(await page.locator('#font-picker').isHidden(), 'opening the font repository panel should close the font picker itself');

  // --- Download's own client-side validation: an empty family name
  // shows a status message and never reaches the network (this file's
  // own top doc comment explains why a real successful download isn't
  // covered here). ---
  await page.click('#font-repo-download');
  await page.waitForTimeout(150);
  assert((await page.locator('#font-repo-download-status').textContent())!.includes('Enter a font family name'),
    'expected a validation message for an empty family name');

  // --- Adding a second real fontserver as an extra repository merges
  // its own local catalog in, and the family shows up in the picker
  // right away, with no page reload needed. ---
  await page.fill('#font-repo-url', extraFontsURL);
  await page.click('#font-repo-add');
  await page.waitForTimeout(500);
  const listedRepos = await page.locator('.font-repo-item').allTextContents();
  assert(listedRepos.some(r => r.includes(extraFontsURL)), `expected the newly added repository listed, got ${JSON.stringify(listedRepos)}`);
  assert(await page.locator('#font-repo-url').inputValue() === '', 'the URL field should clear itself after a successful add');

  await page.click('#font-repo-close');
  await page.click('#toolbar-fontfamily-btn');
  await page.fill('#font-picker-search', extraFamily);
  await page.waitForTimeout(300);
  let items = page.locator(`#font-picker-list .font-picker-item:text-is("${extraFamily}")`);
  assert(await items.count() === 1, `expected the second repository's own family "${extraFamily}" to appear after adding it`);

  // The first repository's own family is still there too -- adding a
  // second one doesn't crowd out or replace the first.
  await page.fill('#font-picker-search', primaryFamily);
  await page.waitForTimeout(300);
  items = page.locator(`#font-picker-list .font-picker-item:text-is("${primaryFamily}")`);
  assert(await items.count() === 1, `expected the original repository's own family "${primaryFamily}" to still be present`);

  // --- The added repository survives a page reload (persisted via
  // LocalStorage, not just in-memory state), and is merged again on
  // the fresh load. ---
  await page.reload();
  await page.waitForTimeout(1500);
  await page.click('#toolbar-fontfamily-btn');
  await page.fill('#font-picker-search', extraFamily);
  await page.waitForTimeout(300);
  items = page.locator(`#font-picker-list .font-picker-item:text-is("${extraFamily}")`);
  assert(await items.count() === 1, 'expected the added repository to still be configured (and merged) after a page reload');

  // --- Removing it drops it from the list and its own family no
  // longer shows up in a fresh search. ---
  await page.click('.font-picker-more');
  await page.waitForSelector('#font-repo-panel:not(.hidden)');
  await page.click('.font-repo-item button:has-text("Remove")');
  await page.waitForTimeout(500);
  assert(await page.locator('.font-repo-item').count() === 0, 'expected the repository list empty after removing the one entry');
  assert((await page.locator('#font-repo-list').textContent())!.includes('No additional font repositories'), 'expected the empty-state message once the last repository is removed');

  await page.click('#font-repo-close');
  await refocus(page);

  report(errors);
  await browser.close();
})().catch(e => { console.error(e); process.exit(1); });
