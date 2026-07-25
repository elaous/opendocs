// verify_a11y.ts drives task #88's screen-reader support end to end:
// a canvas-rendered document has no DOM text of its own for
// assistive technology to read (see index.html's own intro text --
// "there is no contenteditable or <textarea> anywhere"), so this
// checks the dedicated aria-live region (#a11y-live, a11y.go's
// updateA11yLive) actually announces the current block's text as
// typing happens, and a short "N characters selected: ..." summary
// once a selection exists -- plus the static role/aria-label markup
// (toolbar, #editor-hidden-input) task #88's own toolbar-wide pass
// added (ui/toolbar.gox's iconBtn/iconBtnNode). Also covers task
// #179's own #a11y-document-text: a real, navigable accessible text
// surface (not just a transient announcement) meant for a screen
// reader's own browse-mode cursor -- what a connected braille
// display actually needs, see a11y.go's updateA11yDocumentText for
// the full reasoning.
import { assert, clearDoc, clickCanvas, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;

  // --- Static markup: the toolbar is a real ARIA toolbar, and the
  // keystroke-capture input carries a real accessible name/role
  // rather than being an unlabeled plain <input>. ---
  assert(await page.locator('#toolbar').getAttribute('role') === 'toolbar', 'the toolbar should carry role="toolbar"');
  assert(!!(await page.locator('#toolbar').getAttribute('aria-label')), 'the toolbar should carry a real aria-label');
  assert(await page.locator('#editor-hidden-input').getAttribute('role') === 'textbox', 'the hidden capture input should carry role="textbox"');
  assert(!!(await page.locator('#editor-hidden-input').getAttribute('aria-label')), 'the hidden capture input should carry a real aria-label');

  // An icon-only toolbar button (Undo has no visible text label) must
  // still carry a real aria-label, not just a title -- title alone is
  // an inconsistently-honored accessible-name source across screen
  // readers.
  assert(!!(await page.locator('#toolbar-undo').getAttribute('aria-label')), 'an icon-only toolbar button should carry aria-label, not just title');

  // --- #a11y-live starts empty (nothing typed yet) and is a real
  // aria-live region. ---
  const live = page.locator('#a11y-live');
  assert(await live.getAttribute('aria-live') === 'polite', '#a11y-live should carry aria-live="polite"');

  // --- #a11y-document-text (task #179) is a real, named landmark --
  // discoverable via role/aria-label the same way #a11y-live's own
  // static markup is checked above -- and carries no aria-live at
  // all, since unlike #a11y-live it's meant to be read via browse
  // mode, not announced. ---
  const docText = page.locator('#a11y-document-text');
  assert(await docText.getAttribute('role') === 'region', '#a11y-document-text should carry role="region"');
  assert(!!(await docText.getAttribute('aria-label')), '#a11y-document-text should carry a real aria-label');
  assert(await docText.getAttribute('aria-live') === null, '#a11y-document-text should NOT carry aria-live -- it\'s meant to be browsed, not announced');

  // --- Typing announces the current block's own text, live. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('hello world');
  await page.waitForFunction(() => document.getElementById('a11y-live')?.textContent === 'hello world');
  assert((await live.textContent()) === 'hello world', `expected #a11y-live to announce the typed line, got ${JSON.stringify(await live.textContent())}`);

  // --- A second, separate line announces just that line's own text
  // once the cursor is on it, not the whole document. ---
  await page.keyboard.press('Enter');
  await page.keyboard.type('second line');
  await page.waitForFunction(() => document.getElementById('a11y-live')?.textContent === 'second line');
  assert((await live.textContent()) === 'second line', `expected #a11y-live to announce just the current line, got ${JSON.stringify(await live.textContent())}`);

  // --- Unlike #a11y-live (just the current line above),
  // #a11y-document-text holds the *whole* document's own text -- both
  // lines -- proving it's a real full-document mirror a screen
  // reader's browse-mode cursor could pan through, not another
  // per-line announcement. ---
  await page.waitForFunction(() => document.getElementById('a11y-document-text')?.textContent === 'hello world\nsecond line');
  assert((await docText.textContent()) === 'hello world\nsecond line',
    `expected #a11y-document-text to hold the full document text, got ${JSON.stringify(await docText.textContent())}`);

  // --- Selecting text announces a length summary, not the raw text
  // alone -- so a screen reader user hears that something is
  // *selected* (relevant before, say, clicking Bold) rather than
  // indistinguishable from plain cursor movement. ---
  await page.keyboard.press('Home');
  for (let i = 0; i < 'second'.length; i++) {
    await page.keyboard.press('Shift+ArrowRight');
  }
  await page.waitForFunction(() => document.getElementById('a11y-live')?.textContent === '6 characters selected: second');
  assert((await live.textContent()) === '6 characters selected: second',
    `expected #a11y-live to announce the selection's own length summary, got ${JSON.stringify(await live.textContent())}`);

  // --- Selecting text (no text actually changed, just the cursor)
  // leaves #a11y-document-text untouched -- unlike #a11y-live above,
  // it only reflects the document's own text, proving the two
  // elements are genuinely decoupled rather than the same content
  // duplicated twice. ---
  assert((await docText.textContent()) === 'hello world\nsecond line',
    `expected #a11y-document-text to stay unchanged by a pure selection, got ${JSON.stringify(await docText.textContent())}`);

  // --- Collapsing the selection back (Home) returns to announcing
  // the plain line text. ---
  await page.keyboard.press('Home');
  await page.waitForFunction(() => document.getElementById('a11y-live')?.textContent === 'second line');
  assert((await live.textContent()) === 'second line', `expected #a11y-live to go back to announcing the plain line after the selection collapsed, got ${JSON.stringify(await live.textContent())}`);

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
