// verify_snippets.ts drives task #102's own Snippets: the File menu's
// "Insert Snippet…" item opens #snippets-panel (snippets.go), listing
// every model.BuiltinSnippets entry as its own .template-item card
// (reusing TemplatesPanel's own CSS/shape, see snippets.go's doc
// comment), grouped under a .snippet-category heading per Category;
// clicking a card's "Insert" button calls model.InsertSnippet at the
// current cursor -- reusing an empty paragraph in place, or splitting
// a non-empty line and preserving the text on both sides, exactly
// mirroring InsertTable's own two-branch behavior (blocks.go).
import { assert, docState, field, clearDoc, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);

  // --- The panel lists all 5 built-ins, grouped by category. ---
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-snippets');
  await page.waitForSelector('#snippets-panel:not(.hidden)');

  const items = page.locator('#snippets-list .template-item');
  assert(await items.count() === 5, `expected 5 built-in snippets, got ${await items.count()}`);
  const labels = await page.locator('#snippets-list .template-item-label').allTextContents();
  assert(labels.includes('Dictionary Entry'), `expected "Dictionary Entry" among snippet names, got ${JSON.stringify(labels)}`);
  assert(labels.includes('Bibliography Entry (APA)'), `expected "Bibliography Entry (APA)" among snippet names, got ${JSON.stringify(labels)}`);
  assert(labels.includes('Bibliography Entry (MLA)'), `expected "Bibliography Entry (MLA)" among snippet names, got ${JSON.stringify(labels)}`);
  assert(labels.includes('Reference / Footnote'), `expected "Reference / Footnote" among snippet names, got ${JSON.stringify(labels)}`);
  assert(labels.includes('Block Quote'), `expected "Block Quote" among snippet names, got ${JSON.stringify(labels)}`);

  const categories = await page.locator('#snippets-list .snippet-category').allTextContents();
  assert(categories.includes('Dictionary'), `expected a "Dictionary" category heading, got ${JSON.stringify(categories)}`);
  assert(categories.includes('Bibliography'), `expected a "Bibliography" category heading, got ${JSON.stringify(categories)}`);
  assert(categories.includes('Quote'), `expected a "Quote" category heading, got ${JSON.stringify(categories)}`);

  // --- Inserting "Block Quote" into the document's own single empty
  // paragraph reuses it in place, leaving a trailing empty paragraph
  // behind (InsertSnippet's own empty-reuse branch). ---
  const blockQuote = page.locator('#snippets-list .template-item', { has: page.locator('.template-item-label', { hasText: 'Block Quote' }) });
  await blockQuote.locator('button', { hasText: 'Insert' }).click();
  await page.waitForSelector('#snippets-panel.hidden', { state: 'hidden' });

  let state = await docState(page);
  assert(field(state, 'blocks') === 'quote,paragraph,paragraph',
    `expected quote+attribution+trailing paragraph, got blocks=${field(state, 'blocks')}`);
  const quotedText = field(state, 'text')!;
  assert(quotedText.includes('Quoted text goes here.'), `expected the quote's own text, got ${JSON.stringify(quotedText)}`);
  assert(quotedText.includes('Attribution, Source'), `expected the attribution line, got ${JSON.stringify(quotedText)}`);

  // --- Splitting a non-empty line preserves the text on both sides of
  // the cursor as their own unchanged blocks (InsertSnippet's own
  // split branch) -- the exact bug this task's own implementation
  // caught and fixed before ever being tested against a real browser:
  // an earlier draft would have silently merged "world" into the
  // snippet's own last line instead of keeping it separate. ---
  await clearDoc(page, box);
  await page.keyboard.type('hello world');
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('ArrowRight');

  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-snippets');
  await page.waitForSelector('#snippets-panel:not(.hidden)');
  const dictEntry = page.locator('#snippets-list .template-item', { has: page.locator('.template-item-label', { hasText: 'Dictionary Entry' }) });
  await dictEntry.locator('button', { hasText: 'Insert' }).click();
  await page.waitForSelector('#snippets-panel.hidden', { state: 'hidden' });

  state = await docState(page);
  assert(field(state, 'blocks') === 'paragraph,paragraph,paragraph,paragraph',
    `expected hello + 2 snippet lines + world, got blocks=${field(state, 'blocks')}`);
  const splitText = field(state, 'text')!;
  const helloIdx = splitText.indexOf('hello');
  const termIdx = splitText.indexOf('term (part of speech)');
  const defIdx = splitText.indexOf('Definition goes here.');
  const worldIdx = splitText.indexOf('world');
  assert(helloIdx >= 0 && termIdx > helloIdx && defIdx > termIdx && worldIdx > defIdx,
    `expected "hello" ... snippet lines ... "world" in that order, got ${JSON.stringify(splitText)}`);

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
