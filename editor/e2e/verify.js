// verify.js drives the OnDesign editor through a real headless
// Chromium (via Playwright) and asserts on #doc-state, the
// machine-readable summary main.gox's updateDebugState writes after
// every redraw -- there's no DOM text to read back from a
// canvas-rendered document otherwise. Run via editor_test.go
// (`go test`), which starts the HTTP server and passes its port in
// PORT; see that file for how this gets invoked and skipped when
// node/playwright/chromium aren't available.
const { chromium } = require('playwright');

const port = process.env.PORT;
const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM || '/opt/pw-browsers/chromium';

function assert(cond, msg) {
  if (!cond) throw new Error('FAIL: ' + msg);
  console.log('ok:', msg);
}

async function docState(page) {
  return await page.locator('#doc-state').textContent();
}

// field extracts one space-delimited key=value pair out of #doc-state.
// "text" is special-cased since the document's own text legitimately
// contains spaces and newlines, so it can't be delimited the same way
// as the fields after it -- everything up to the next known field
// (" cursor=") belongs to it instead.
function field(state, name) {
  if (name === 'text') {
    const m = state.match(/^text=([\s\S]*) cursor=/);
    return m ? m[1] : undefined;
  }
  const m = state.match(new RegExp(name + '=([^ ]*)'));
  return m ? m[1] : undefined;
}

async function clearDoc(page, box) {
  await page.mouse.click(box.x + 10, box.y + 10);
  await page.keyboard.press('Control+a');
  await page.keyboard.press('Backspace');
}

// clickCanvas clicks canvas-local position (x, y) via Playwright's
// element-relative click, which scrolls the target into view first --
// unlike clearDoc/most of this file's box.x+.../box.y+... clicks
// (safe there, since box is captured right before use and the
// document is always short at that point), typing dozens of lines
// grows #doc-state enough that the browser scrolls the page to keep
// the focused hidden input in view, silently invalidating any
// boundingBox() captured before that scroll happened.
async function clickCanvas(canvas, x, y) {
  await canvas.click({ position: { x, y } });
}

(async () => {
  const browser = await chromium.launch({ executablePath: chromiumPath, args: ['--no-sandbox'] });
  const page = await browser.newPage({ viewport: { width: 900, height: 700 } });
  const errors = [];
  page.on('console', msg => { if (msg.type() === 'error') errors.push(msg.text()); });
  page.on('pageerror', err => errors.push(String(err)));

  await page.goto(`http://localhost:${port}/index.html`, { waitUntil: 'networkidle' });
  await page.waitForTimeout(800);

  const canvas = page.locator('#editor-canvas');
  const box = await canvas.boundingBox();

  // --- Regression: click positions the cursor, typing inserts there ---
  await clearDoc(page, box);
  let state = await docState(page);
  assert(field(state, 'text') === '', 'select-all + backspace clears the document');
  assert(field(state, 'blocks') === 'paragraph', 'a cleared document is a single paragraph block');

  await page.keyboard.type('hello');
  state = await docState(page);
  assert(field(state, 'text') === 'hello', 'typing after a click inserts at the cursor');

  // --- Regression: drag-select + Bold toolbar button ---
  await page.mouse.move(box.x + 10, box.y + 20);
  await page.mouse.down();
  await page.mouse.move(box.x + 50, box.y + 20);
  await page.mouse.up();
  state = await docState(page);
  assert(field(state, 'sel') !== '0-0' && field(state, 'sel') !== undefined, 'drag produced a non-empty selection, got sel=' + field(state, 'sel'));
  await page.click('#toolbar-bold');
  state = await docState(page);
  assert(field(state, 'selBold') === 'true', 'clicking Bold toggled the dragged selection bold');
  await page.mouse.click(box.x + 10, box.y + 10); // toolbar click moved focus off the hidden input

  // --- Markdown shortcuts: headings ---
  await clearDoc(page, box);
  await page.keyboard.type('# Title');
  state = await docState(page);
  assert(field(state, 'text') === 'Title', '"# " consumed itself, leaving just "Title", got: ' + JSON.stringify(field(state, 'text')));
  assert(field(state, 'blocks') === 'heading1', '"# " converted the block to heading1, got blocks=' + field(state, 'blocks'));

  await clearDoc(page, box);
  await page.keyboard.type('## Subtitle');
  state = await docState(page);
  assert(field(state, 'blocks') === 'heading2', '"## " converted the block to heading2, got blocks=' + field(state, 'blocks'));

  await clearDoc(page, box);
  await page.keyboard.type('### Small heading');
  state = await docState(page);
  assert(field(state, 'blocks') === 'heading3', '"### " converted the block to heading3, got blocks=' + field(state, 'blocks'));

  // --- Markdown shortcuts: lists ---
  await clearDoc(page, box);
  await page.keyboard.type('- first item');
  state = await docState(page);
  assert(field(state, 'text') === 'first item', '"- " consumed itself, got: ' + JSON.stringify(field(state, 'text')));
  assert(field(state, 'blocks') === 'bullet', '"- " converted the block to a bullet item, got blocks=' + field(state, 'blocks'));

  await clearDoc(page, box);
  await page.keyboard.type('* alt bullet');
  state = await docState(page);
  assert(field(state, 'blocks') === 'bullet', '"* " also converts to a bullet item, got blocks=' + field(state, 'blocks'));

  await clearDoc(page, box);
  await page.keyboard.type('1. first');
  state = await docState(page);
  assert(field(state, 'blocks') === 'numbered', '"1. " converted the block to a numbered item, got blocks=' + field(state, 'blocks'));

  // --- Enter continues a list item; Enter on an empty item exits it ---
  await page.keyboard.press('Enter');
  await page.keyboard.type('second');
  state = await docState(page);
  assert(field(state, 'text') === 'first\nsecond', 'typed a second line after Enter, got: ' + JSON.stringify(field(state, 'text')));
  assert(field(state, 'blocks') === 'numbered,numbered', 'Enter continued the numbered-item kind into the new line, got blocks=' + field(state, 'blocks'));

  await page.keyboard.press('Enter'); // now on a fresh, empty numbered item
  state = await docState(page);
  assert(field(state, 'blocks') === 'numbered,numbered,numbered', 'Enter on "second" (non-empty) added a third numbered item, got blocks=' + field(state, 'blocks'));
  await page.keyboard.press('Enter'); // pressed again on the now-empty third item: should exit the list
  state = await docState(page);
  assert(field(state, 'blocks') === 'numbered,numbered,paragraph', 'Enter on an empty numbered item exited the list (reverted to paragraph), got blocks=' + field(state, 'blocks'));
  assert(field(state, 'text') === 'first\nsecond\n', 'exiting the list inserted no new line, got: ' + JSON.stringify(field(state, 'text')));

  // --- Markdown shortcuts: quote and code ---
  await clearDoc(page, box);
  await page.keyboard.type('> a quote');
  state = await docState(page);
  assert(field(state, 'blocks') === 'quote', '"> " converted the block to a quote, got blocks=' + field(state, 'blocks'));

  await clearDoc(page, box);
  await page.keyboard.type('```');
  await page.keyboard.type('const x = 1');
  state = await docState(page);
  assert(field(state, 'text') === 'const x = 1', '``` consumed itself, got: ' + JSON.stringify(field(state, 'text')));
  assert(field(state, 'blocks') === 'code', '``` converted the block to code, got blocks=' + field(state, 'blocks'));

  // --- Regression: move/duplicate line carries its block kind along ---
  await clearDoc(page, box);
  await page.keyboard.type('# Heading');
  await page.keyboard.press('Enter');
  await page.keyboard.type('plain text');
  state = await docState(page);
  assert(field(state, 'blocks') === 'heading1,paragraph', 'set up heading1 then paragraph, got blocks=' + field(state, 'blocks'));

  await page.keyboard.press('Alt+ArrowUp'); // cursor is on the paragraph line; move it above the heading
  state = await docState(page);
  assert(field(state, 'text') === 'plain text\nHeading', 'Alt+ArrowUp swapped the lines\' text, got: ' + JSON.stringify(field(state, 'text')));
  assert(field(state, 'blocks') === 'paragraph,heading1', 'Alt+ArrowUp moved the block kind along with its line, got blocks=' + field(state, 'blocks'));

  // --- Regression: word boundary + case transform ---
  await clearDoc(page, box);
  await page.keyboard.type('hello world');
  await page.keyboard.press('Home');
  await page.keyboard.press('Control+Shift+ArrowRight');
  state = await docState(page);
  assert(field(state, 'sel') === '0-5', 'Ctrl+Shift+ArrowRight selected exactly "hello" (0-5), got sel=' + field(state, 'sel'));
  await page.keyboard.press('Control+Shift+U');
  state = await docState(page);
  assert(field(state, 'text') === 'HELLO world', 'Ctrl+Shift+U uppercased the selection, got: ' + JSON.stringify(field(state, 'text')));

  // --- Regression: scrolling ---
  await clearDoc(page, box);
  const longLines = [];
  for (let i = 0; i < 60; i++) longLines.push('line number ' + i);
  await page.keyboard.type(longLines.join('\n'));
  state = await docState(page);
  const scrollAfterTyping = parseInt(field(state, 'scrollY'), 10);
  assert(scrollAfterTyping > 0, 'typing past the viewport auto-scrolled (scrollY=' + scrollAfterTyping + ' > 0)');
  await canvas.hover();
  await page.mouse.wheel(0, -100000);
  state = await docState(page);
  assert(field(state, 'scrollY') === '0', 'wheel-scrolling far up clamps to scrollY=0, got ' + field(state, 'scrollY'));

  // --- Multi-cursor: Alt+Click adds a cursor, typing fans out to all
  // of them, Escape collapses back to one ---
  await clearDoc(page, box);
  await page.keyboard.type('aaaaaaaaaa');

  await page.mouse.click(box.x + 10, box.y + 10);
  state = await docState(page);
  assert(field(state, 'cursors').split(',').length === 1, 'plain click leaves a single cursor, got cursors=' + field(state, 'cursors'));

  await page.keyboard.down('Alt');
  await page.mouse.click(box.x + 60, box.y + 10);
  await page.keyboard.up('Alt');
  state = await docState(page);
  assert(field(state, 'cursors').split(',').length === 2, 'Alt+Click added a second cursor, got cursors=' + field(state, 'cursors'));

  let lenBefore = field(state, 'text').length;
  await page.keyboard.type('X');
  state = await docState(page);
  let text = field(state, 'text');
  assert(text.length === lenBefore + 2, 'typing "X" inserted at both cursors, got: ' + JSON.stringify(text));
  assert((text.match(/X/g) || []).length === 2, 'exactly two X characters were inserted, got: ' + JSON.stringify(text));
  assert(field(state, 'blocks') === 'paragraph', 'multi-cursor typing on plain text stays a single paragraph block, got blocks=' + field(state, 'blocks'));

  await page.keyboard.press('Escape');
  state = await docState(page);
  assert(field(state, 'cursors').split(',').length === 1, 'Escape collapsed back to a single cursor, got cursors=' + field(state, 'cursors'));

  lenBefore = field(state, 'text').length;
  await page.keyboard.type('Y');
  state = await docState(page);
  text = field(state, 'text');
  assert(text.length === lenBefore + 1, 'typing "Y" after Escape inserted only once, got: ' + JSON.stringify(text));
  assert((text.match(/Y/g) || []).length === 1, 'exactly one Y character was inserted, got: ' + JSON.stringify(text));

  // --- Keyboard shortcuts for Bold/Italic/Underline/Superscript ---
  await clearDoc(page, box);
  await page.keyboard.type('styled');
  await page.keyboard.press('Control+a');
  await page.keyboard.press('Control+b');
  state = await docState(page);
  assert(field(state, 'selBold') === 'true', 'Ctrl+B toggled Bold, got selBold=' + field(state, 'selBold'));
  await page.keyboard.press('Control+i');
  state = await docState(page);
  assert(field(state, 'selItalic') === 'true', 'Ctrl+I toggled Italic, got selItalic=' + field(state, 'selItalic'));
  await page.keyboard.press('Control+u');
  state = await docState(page);
  assert(field(state, 'selUnderline') === 'true', 'Ctrl+U toggled Underline, got selUnderline=' + field(state, 'selUnderline'));
  await page.keyboard.press('Control+.');
  state = await docState(page);
  assert(field(state, 'selSuperscript') === 'true', 'Ctrl+. toggled Superscript, got selSuperscript=' + field(state, 'selSuperscript'));

  // --- Toolbar buttons for the same, plus case transforms and list toggles ---
  await clearDoc(page, box);
  await page.keyboard.type('toolbar test');
  await page.keyboard.press('Control+a');
  await page.click('#toolbar-underline');
  state = await docState(page);
  assert(field(state, 'selUnderline') === 'true', 'toolbar Underline button toggled it on, got selUnderline=' + field(state, 'selUnderline'));
  await page.click('#toolbar-superscript');
  state = await docState(page);
  assert(field(state, 'selSuperscript') === 'true', 'toolbar Superscript button toggled it on, got selSuperscript=' + field(state, 'selSuperscript'));

  await page.mouse.click(box.x + 10, box.y + 10); // re-focus the hidden input after toolbar clicks
  await clearDoc(page, box);
  await page.keyboard.type('a title HERE');
  await page.keyboard.press('Control+a');
  await page.click('#toolbar-titlecase');
  state = await docState(page);
  assert(field(state, 'text') === 'A Title Here', 'toolbar Title Case button transformed the text, got: ' + JSON.stringify(field(state, 'text')));

  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('HELLO world. ANOTHER one.');
  await page.keyboard.press('Control+a');
  await page.click('#toolbar-sentencecase');
  state = await docState(page);
  assert(field(state, 'text') === 'Hello world. Another one.', 'toolbar Sentence case button transformed the text, got: ' + JSON.stringify(field(state, 'text')));

  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('a list item');
  await page.click('#toolbar-bullet');
  state = await docState(page);
  assert(field(state, 'blocks') === 'bullet', 'toolbar Bullet List button converted the block, got blocks=' + field(state, 'blocks'));
  await page.click('#toolbar-bullet'); // toggling the same button again reverts to paragraph
  state = await docState(page);
  assert(field(state, 'blocks') === 'paragraph', 'toolbar Bullet List button toggled back to paragraph, got blocks=' + field(state, 'blocks'));

  await page.mouse.click(box.x + 10, box.y + 10);
  await page.click('#toolbar-numbered');
  state = await docState(page);
  assert(field(state, 'blocks') === 'numbered', 'toolbar Numbered List button converted the block, got blocks=' + field(state, 'blocks'));

  // --- Shift+Enter: a soft line break wraps visually without starting
  // a new block, unlike a plain Enter ---
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('first');
  await page.keyboard.press('Shift+Enter');
  await page.keyboard.type('second');
  state = await docState(page);
  assert(field(state, 'blocks') === 'paragraph', 'Shift+Enter stayed within a single block, got blocks=' + field(state, 'blocks'));
  const softBreakText = field(state, 'text');
  const wantCodes = Array.from('first').map(c => c.charCodeAt(0))
    .concat([0x2028])
    .concat(Array.from('second').map(c => c.charCodeAt(0)));
  const gotCodes = Array.from(softBreakText).map(c => c.charCodeAt(0));
  assert(JSON.stringify(gotCodes) === JSON.stringify(wantCodes), 'Shift+Enter inserted a soft break (U+2028) between "first" and "second", got char codes: ' + JSON.stringify(gotCodes));

  // --- Pagination: a short document is one page; typing enough to
  // overflow the first page's content area flows onto a second ---
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('short document');
  state = await docState(page);
  assert(field(state, 'pages') === '1', 'a short document fits on a single page, got pages=' + field(state, 'pages'));

  // One short line per Enter -- plenty to overflow a page by row count
  // alone, and far fewer total keystrokes than repeating long lines.
  for (let i = 0; i < 45 && field(state, 'pages') === '1'; i++) {
    await page.keyboard.press('Enter');
    await page.keyboard.type('x');
    state = await docState(page);
  }
  assert(field(state, 'pages') === '2', 'typing enough content overflowed onto a second page, got pages=' + field(state, 'pages'));
  assert(field(state, 'text').endsWith('x'), 'text survived the page overflow intact');

  // --- Columns: ColumnCount is a per-block marker (see blocks.go),
  // not a document-wide setting. With no selection, the toolbar
  // Columns:N buttons write an open-ended marker on the cursor's own
  // block -- becoming the new default for every following block --
  // and "columns=" in #doc-state reports the effective count *at the
  // cursor*, not a single global value. ---
  await clearDoc(page, box);
  await page.click('#toolbar-columns-2');
  state = await docState(page);
  assert(field(state, 'columns') === '2', 'toolbar Columns:2 button set columns=2 at the cursor, got columns=' + field(state, 'columns'));

  await page.mouse.click(box.x + 10, box.y + 10);
  // The single-column pagination test above overflowed to page 2 within
  // 45 short lines; with 2 columns the same content should still fit on
  // page 1, since a page now holds two columns' worth of rows -- the
  // open-ended marker set above with no selection applies to every one
  // of these newly-typed blocks too, not just the block it was set on.
  for (let i = 0; i < 45; i++) {
    await page.keyboard.press('Enter');
    await page.keyboard.type('x');
  }
  state = await docState(page);
  assert(field(state, 'pages') === '1', '45 short lines that overflowed a single column now fit on page 1 split across 2 columns, got pages=' + field(state, 'pages'));

  // --- Columns: a click resolves to the column it visually falls
  // within, not just the nearest Y across the whole page (two columns
  // share the same Y range, so this only works if hitTest breaks that
  // tie by X distance -- see layoutmodel.go's hitTest doc comment). ---
  await clickCanvas(canvas, 10, 20); // near the top of column 0
  state = await docState(page);
  assert(field(state, 'cursorCol') === '0', 'clicking near the top-left of the page landed in column 0, got cursorCol=' + field(state, 'cursorCol'));

  await clickCanvas(canvas, 400, 20); // past the column-0/1 boundary, near the top of column 1
  state = await docState(page);
  assert(field(state, 'cursorCol') === '1', 'clicking past the column boundary landed in column 1, got cursorCol=' + field(state, 'cursorCol'));

  // --- Columns: applying a column-count change to a selection bounds
  // it to just the selected blocks -- a marker restoring the prior
  // value is written to the block right after the selection, so
  // "half a page in two columns, the rest in one" is possible instead
  // of the change leaking into the rest of the document. Rows sit at
  // Y = topMargin + rowIndex*lineHeight = 24, 46, 68 for three plain
  // paragraph rows, so clicking those exact Y's (rather than
  // navigating there with arrow keys, which depends on focus surviving
  // the toolbar button click in between) lands on each one directly. ---
  await clearDoc(page, box);
  await page.keyboard.type('one');
  await page.keyboard.press('Enter');
  await page.keyboard.type('two');
  await page.keyboard.press('Enter');
  await page.keyboard.type('three');
  state = await docState(page);
  assert(field(state, 'blocks') === 'paragraph,paragraph,paragraph', 'set up three one-line paragraphs, got blocks=' + field(state, 'blocks'));

  await clickCanvas(canvas, 10, 46); // "two"'s row
  await page.keyboard.press('Home');
  await page.keyboard.press('Shift+End');
  await page.click('#toolbar-columns-3');
  state = await docState(page);
  assert(field(state, 'columns') === '3', 'toolbar Columns:3 applied to the selected middle block ("two"), got columns=' + field(state, 'columns'));

  // OnMouseDown re-focuses the hidden input itself, so no explicit
  // refocus click is needed after the toolbar button click above.
  await clickCanvas(canvas, 10, 68); // "three"'s row, right after the bounded selection
  state = await docState(page);
  assert(field(state, 'columns') === '1', 'the block after the selection reverted to the prior value (1) instead of the change leaking past it, got columns=' + field(state, 'columns'));

  await clickCanvas(canvas, 10, 24); // "one"'s row, before the selection
  state = await docState(page);
  assert(field(state, 'columns') === '1', 'the block before the selection was never touched, got columns=' + field(state, 'columns'));

  // --- Columns: ArrowUp at the very top of the document clamps in
  // place rather than jumping into a different column just because
  // Line keeps increasing across the whole document regardless of
  // column (see moveVertical's doc comment in main.gox). A handful of
  // lines is enough for this -- unlike the earlier tests, this one
  // only needs a cursor sitting at document position 0, not an actual
  // column-1 overflow -- and keeps the whole document within the
  // viewport, so there's no auto-scroll to account for. ---
  await clearDoc(page, box);
  await page.click('#toolbar-columns-2');
  await page.mouse.click(box.x + 10, box.y + 10);
  for (let i = 0; i < 4; i++) {
    await page.keyboard.press('Enter');
    await page.keyboard.type('x');
  }
  await clickCanvas(canvas, 10, 20); // top of column 0, the very first character
  state = await docState(page);
  assert(field(state, 'cursor') === '0', 'clicking the very first character moved the cursor to the start, got cursor=' + field(state, 'cursor'));
  assert(field(state, 'cursorCol') === '0', 'the very start of the document is in column 0, got cursorCol=' + field(state, 'cursorCol'));
  await page.keyboard.press('ArrowUp');
  state = await docState(page);
  assert(field(state, 'cursor') === '0', 'ArrowUp at the very top of column 0 stayed in place rather than jumping to column 1, got cursor=' + field(state, 'cursor'));
  assert(field(state, 'cursorCol') === '0', 'ArrowUp at the top clamped within column 0, got cursorCol=' + field(state, 'cursorCol'));

  const realErrors = errors.filter(e => !e.includes('the server responded with a status of 404'));
  if (realErrors.length) {
    console.error('console/page errors encountered:', realErrors);
    process.exitCode = 1;
  } else {
    console.log('\nALL CHECKS PASSED');
  }
  await browser.close();
})().catch(e => { console.error(e); process.exit(1); });
