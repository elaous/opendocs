// verify_spellgrammarv2.ts drives task #160's own four pieces end to
// end: automatic language detection (langdetect.go's
// checkLanguageMismatch, offered when switching to a different saved
// document via the document manager -- the same "on load, not per-
// keystroke" scope its own doc comment describes), the dedicated
// Spelling & Grammar panel (spellgrammarpanel.go, filter tabs/click-
// to-jump/inline Fix), the inline hover tooltip
// (spellgrammarinline.go), and Tab-to-fix. The local-LLM grammar
// backend (grammarllm) isn't covered here -- it needs a real Ollama
// server this sandboxed suite has no access to; grammarllm's own
// request/response parsing is covered natively instead
// (grammarllm/grammarllm_test.go).
import type { Locator, Page } from 'playwright';
import { assert, docState, field, clearDoc, clickCanvas, launchEditor, report } from './testkit';

function docCard(page: Page, text: string): Locator {
  return page.locator('.docmanager-card', { has: page.locator('.docmanager-title', { hasText: text }) });
}

async function openDocManager(page: Page): Promise<void> {
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-open');
}

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  let box = (await canvas.boundingBox())!;

  // --- Language detection: switching into a saved Spanish document
  // through the document manager offers to switch the spell-check
  // language, and accepting it really does. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('El perro corre por el parque y la gente que lo ve se sorprende con su velocidad, una historia que se cuenta para todos.');
  await page.waitForTimeout(1700); // autosave debounce, so the doc manager lists it

  await openDocManager(page);
  await page.waitForSelector('.docmanager-card');
  await page.click('#docmanager-new'); // switch to a fresh, blank document
  await page.waitForSelector('#docmanager-panel.hidden', { state: 'hidden' });

  await openDocManager(page);
  await page.waitForSelector('.docmanager-card');
  let dialogMessage = '';
  page.once('dialog', async d => {
    dialogMessage = d.message();
    await d.accept();
  });
  await docCard(page, 'El perro').click();
  await page.waitForSelector('#docmanager-panel.hidden', { state: 'hidden' });
  await page.waitForTimeout(200);
  assert(dialogMessage.includes('Spanish'), `expected a language-mismatch prompt mentioning Spanish, got ${JSON.stringify(dialogMessage)}`);

  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-language');
  await page.waitForSelector('#language-panel:not(.hidden)');
  assert(await page.locator('#settings-spellcheck-language').inputValue() === 'es',
    'accepting the language-mismatch prompt should switch the spell-check language to Spanish');
  await page.click('#language-close');

  // Switch back to English for the rest of this script.
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-language');
  await page.selectOption('#settings-spellcheck-language', 'en');
  await page.click('#settings-spellcheck-save');

  // --- Dedicated Spelling & Grammar panel: a misspelled word and a
  // grammar issue (a repeated word) both show up, filter tabs narrow
  // the list, and the inline Fix button really fixes. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('This is a wrold with the the repeated word.');
  await page.waitForTimeout(150);

  await page.click('#toolbar-spellgrammar');
  await page.waitForSelector('#spellgrammar-panel:not(.hidden)');
  let items = page.locator('#spellgrammar-list .comment-item');
  assert(await items.count() === 2, `expected 2 flagged issues (1 spelling, 1 grammar), got ${await items.count()}`);

  await page.click('#spellgrammar-filter-spelling');
  assert(await items.count() === 1, `Spelling filter should narrow to just the misspelled word, got ${await items.count()}`);
  assert((await items.first().textContent())!.includes('wrold'), `expected the spelling entry to mention "wrold", got ${await items.first().textContent()}`);

  await page.click('#spellgrammar-filter-grammar');
  assert(await items.count() === 1, `Grammar filter should narrow to just the repeated word, got ${await items.count()}`);

  await page.click('#spellgrammar-filter-all');
  assert(await items.count() === 2, `All filter should restore both entries, got ${await items.count()}`);

  // Fix the grammar issue (repeated "the the") via its own inline Fix
  // button -- the panel stays open and re-renders down to 1 entry.
  const grammarItem = items.filter({ hasText: 'Repeated word' });
  await grammarItem.locator('button').click();
  await page.waitForTimeout(150);
  assert(await items.count() === 1, `fixing the grammar issue should leave just the spelling one, got ${await items.count()}`);
  let state = await docState(page);
  assert(!field(state, 'text')!.includes('the the'), `expected the repeated "the the" to be fixed, got ${JSON.stringify(field(state, 'text'))}`);

  // Fix the remaining spelling issue too, then confirm the panel's own
  // empty state shows once nothing is left.
  await items.first().locator('button').click();
  await page.waitForTimeout(150);
  assert(await page.locator('.outline-empty').isVisible(), 'the panel should show its own empty state once every issue is fixed');
  state = await docState(page);
  // "wold" (delete the "r"), not "world" (a transposition) -- both are
  // real dictionary words at edit-distance 1 from "wrold", and
  // SpellSuggestions (model/spell.go) breaks the tie alphabetically,
  // "wold" < "world".
  assert(field(state, 'text')!.includes('wold'), `expected "wrold" to have been corrected to its top suggestion "wold", got ${JSON.stringify(field(state, 'text'))}`);

  await page.click('#spellgrammar-close');

  // --- Click-to-jump: clicking an entry's own text (not its Fix
  // button) moves the cursor there and closes the panel. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('A wrold of typos.');
  await page.waitForTimeout(150);
  await page.click('#toolbar-spellgrammar');
  await page.waitForSelector('#spellgrammar-panel:not(.hidden)');
  await page.locator('#spellgrammar-list .comment-text').first().click();
  await page.waitForSelector('#spellgrammar-panel.hidden', { state: 'hidden' });
  state = await docState(page);
  assert(field(state, 'cursor') === '2', `clicking the entry should move the cursor to the flagged word's own start (index 2), got cursor=${field(state, 'cursor')}`);

  // --- Inline hover tooltip: hovering a misspelled word shows
  // #spellgrammar-preview; moving off it hides again. ---
  // Re-fetch box: task #222's own fix made this hover tooltip require
  // real proximity to the actual flagged word (not just whichever
  // character HitTest's own always-snaps-somewhere search resolved
  // to), so the mouse coordinates below need to be accurate -- and
  // the canvas's own on-page position can genuinely shift between this
  // test's initial, page-load-time box measurement and here, this many
  // panel-opening/closing scenarios later (see verify_comments.ts's
  // own identical comment on this).
  box = (await canvas.boundingBox())!;
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('wrold');
  await page.waitForTimeout(150);
  // (box.x+10, box.y+10) -- clickCanvas's own generic focus-the-
  // canvas position two lines up -- sits well inside the page's own
  // top/left margin, nowhere near where "wrold" itself actually
  // starts (roughly the margin's own 96,96) -- harmless for a plain
  // focus click, but task #222's own real-proximity requirement means
  // it's not "on" the word for a hover check. box.x+100, box.y+100
  // actually lands on the text, the same position verify_editing.ts's
  // own link-hover check and others in this codebase already use.
  await page.mouse.move(box.x + 100, box.y + 100);
  await page.waitForSelector('#spellgrammar-preview:not(.hidden)');
  assert((await page.locator('#spellgrammar-preview').textContent())!.includes('wold'),
    'the hover tooltip should suggest "wold" for "wrold"');
  await page.mouse.move(box.x + 600, box.y + 600);
  await page.waitForSelector('#spellgrammar-preview.hidden', { state: 'hidden' });

  // --- Tab-to-fix: with the cursor on a flagged word, Tab applies its
  // own top suggestion directly. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('wrold');
  await page.keyboard.press('Home');
  await page.keyboard.press('ArrowRight'); // land the cursor inside the word, not at either edge
  await page.keyboard.press('Tab');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'text') === 'wold', `Tab should have fixed "wrold" to its top suggestion "wold", got ${JSON.stringify(field(state, 'text'))}`);

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
