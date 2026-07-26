// verify_toc.ts drives task #87's two document-content generators end
// to end: the File menu's own Insert Table of Contents item
// (toc.go/model/toc.go), which formats the document's own heading
// structure (Outline) plus each heading's real page number into a
// static block of text at the cursor, and the back-of-book index
// (indexmarks.go/model/indexmarks.go) -- the canvas context menu's
// own Mark for Index… item (a real browser Prompt, prefilled with the
// selection) plus the File menu's own Insert Index item. Both are
// one-shot snapshots, not live fields -- see each generator's own doc
// comment -- so this only checks the text landing correctly once, not
// any later-reflow behavior neither one has.
//
// Also drives the enhancement built on top of both: Outline()
// (model/outline.go) now decides which blocks are headings purely from
// each block's own resolved Style.OutlineLevel, not a hardcoded
// BlockKind check -- so a custom style's own Outline level (set via
// the Style Editor) can add a paragraph to, or remove it from, the
// outline/TOC without touching the paragraph itself at all.
import { assert, docState, field, clearDoc, clickCanvas, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;

  async function openFileMenu(): Promise<void> {
    await page.click('#toolbar-file-btn');
  }

  // --- Insert Table of Contents: two headings (Level 1 and Level 2,
  // via the "# "/"## " Markdown shortcuts), each with body text after
  // it, produce a 2-line TOC -- unindented for the Level-1 heading,
  // 2-space-indented for the Level-2 one -- each ending in a page
  // number (page 1, this whole document being short enough to fit on
  // one). ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('# Chapter One');
  await page.keyboard.press('Enter');
  await page.keyboard.type('Some intro text.');
  await page.keyboard.press('Enter');
  await page.keyboard.type('## Chapter Two');
  await page.keyboard.press('Enter');
  await page.keyboard.type('More text.');
  await page.waitForTimeout(150);

  let state = await docState(page);
  assert(field(state, 'blocks') === 'heading1,paragraph,heading2,paragraph',
    `expected two headings and their own following paragraphs, got blocks=${field(state, 'blocks')}`);

  await openFileMenu();
  await page.click('#file-menu-toc');
  await page.waitForTimeout(150);

  state = await docState(page);
  const text = field(state, 'text')!;
  assert(text.includes('Chapter One'), `expected the inserted TOC to include the Level-1 heading's own text, got ${JSON.stringify(text)}`);
  assert(text.includes('  Chapter Two'), `expected the inserted TOC's Level-2 line to be indented 2 spaces, got ${JSON.stringify(text)}`);
  assert(/Chapter One[ .]*1(\n|$)/.test(text), `expected "Chapter One"'s own TOC line to end in leader dots and page 1, got ${JSON.stringify(text)}`);
  assert(/ {2}Chapter Two[ .]*1(\n|$)/.test(text), `expected "Chapter Two"'s own TOC line to end in leader dots and page 1, got ${JSON.stringify(text)}`);

  // --- A custom style's own Outline level drives the outline panel
  // and TOC just like a built-in heading style does, and un-setting it
  // removes the paragraph from both again -- the actual "rebuild when
  // I add or remove styles used to build it" behavior. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('Custom Section Paragraph');
  await page.waitForTimeout(150);

  await page.click('#toolbar-styleeditor');
  page.once('dialog', async d => { await d.accept('Custom Section'); });
  await page.click('#style-editor-new');
  const styleEditorName = await page.locator('#style-editor-name').textContent();
  assert(styleEditorName === 'Custom Section', 'New Style prompt created and loaded "Custom Section", got: ' + styleEditorName);
  assert(await page.locator('#style-editor-outlinelevel').inputValue() === '0', 'a freshly created style starts with Outline level None (0)');
  await page.selectOption('#style-editor-outlinelevel', '2');
  await page.click('#style-editor-save');
  await page.click('#style-editor-close');

  await page.selectOption('#toolbar-style', 'Custom Section');
  state = await docState(page);
  assert(field(state, 'blockStyleName') === 'Custom Section', 'the new custom style is applied to the paragraph, got blockStyleName=' + field(state, 'blockStyleName'));

  await page.click('#toolbar-outline');
  let outlineItems = page.locator('.outline-item');
  assert(await outlineItems.count() === 1, `expected the outline to list the Custom-Section-styled paragraph, got ${await outlineItems.count()} entries`);
  assert(await outlineItems.nth(0).textContent() === 'Custom Section Paragraph', 'the outline entry is the styled paragraph\'s own text, got ' + await outlineItems.nth(0).textContent());
  assert(await outlineItems.nth(0).evaluate(el => el.classList.contains('outline-level-2')), 'the entry carries the level-2 CSS class, matching the style\'s own Outline level');
  await page.click('#outline-close');

  await openFileMenu();
  await page.click('#file-menu-toc');
  await page.waitForTimeout(150);
  state = await docState(page);
  const customStyleTocText = field(state, 'text')!;
  assert(/ {2}Custom Section Paragraph[ .]*1(\n|$)/.test(customStyleTocText), `expected a level-2-indented TOC line for the custom-styled paragraph, got ${JSON.stringify(customStyleTocText)}`);

  // Remove the style's own Outline level (back to None) -- the
  // paragraph itself is untouched, only the style definition changes --
  // and confirm both the outline panel and a freshly regenerated TOC
  // stop listing it.
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('Custom Section Paragraph');
  await page.selectOption('#toolbar-style', 'Custom Section');
  await page.waitForTimeout(150);

  await page.click('#toolbar-styleeditor');
  await page.click('#style-editor-list .style-editor-item:text-is("Custom Section")');
  assert(await page.locator('#style-editor-outlinelevel').inputValue() === '2', 'reopening the style editor shows the Outline level just saved');
  await page.selectOption('#style-editor-outlinelevel', '0');
  await page.click('#style-editor-save');
  await page.click('#style-editor-close');

  await page.click('#toolbar-outline');
  assert((await page.locator('.outline-empty').count()) === 1, 'clearing the style\'s own Outline level removes its paragraph from the outline, leaving the empty state');
  await page.click('#outline-close');

  await openFileMenu();
  await page.click('#file-menu-toc');
  await page.waitForTimeout(150);
  state = await docState(page);
  // insertTableOfContents is a no-op for an empty TOC (see its own doc
  // comment) -- with no heading-styled blocks left, the document's own
  // text stays exactly what was typed, nothing gets inserted at all.
  assert(field(state, 'text') === 'Custom Section Paragraph', `expected Insert Table of Contents to be a no-op once the only heading-styled paragraph lost its Outline level, got ${JSON.stringify(field(state, 'text'))}`);

  // --- Mark for Index…/Insert Index: selecting a word, marking it for
  // the index through the canvas context menu's own Prompt dialog
  // (prefilled with the selection), then Insert Index produces an
  // alphabetized "term  page" line. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('gojiberry is a Go framework.');
  await page.waitForTimeout(150);

  // Select the word "gojiberry" (the document's very first word).
  await page.keyboard.press('Home');
  for (let i = 0; i < 'gojiberry'.length; i++) {
    await page.keyboard.press('Shift+ArrowRight');
  }
  state = await docState(page);
  assert(field(state, 'text')!.startsWith('gojiberry'), 'set up: the document should start with "gojiberry"');

  page.once('dialog', async d => {
    assert(d.defaultValue() === 'gojiberry', `Mark for Index's own prompt should be prefilled with the current selection, got default ${JSON.stringify(d.defaultValue())}`);
    await d.accept('gojiberry');
  });
  await canvas.click({ position: { x: 20, y: 10 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await page.getByRole('button', { name: 'Mark for Index…', exact: true }).click();
  await page.waitForTimeout(150);

  await openFileMenu();
  await page.click('#file-menu-index');
  await page.waitForTimeout(150);

  state = await docState(page);
  const indexText = field(state, 'text')!;
  assert(/gojiberry {2}1/.test(indexText), `expected the inserted index to include "gojiberry  1", got ${JSON.stringify(indexText)}`);

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
