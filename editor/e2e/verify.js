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
  // Style names (e.g. "Heading 2") can contain spaces, so -- like text
  // above -- these two are anchored to the next known field's name
  // instead of a plain space delimiter.
  if (name === 'selStyleName') {
    const m = state.match(/ selStyleName=([\s\S]*?) selFontSize=/);
    return m ? m[1] : undefined;
  }
  if (name === 'blockStyleName') {
    const m = state.match(/ blockStyleName=([\s\S]*?) scrollY=/);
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

// pickFont opens the Font toolbar button's picker panel, types query
// into its search box (narrowing the rendered list to just name, so
// the exact-text click below can't accidentally match a different
// entry sharing a substring), and clicks the name item -- see
// fontpicker.go's own doc comment for the panel this drives. name ===
// '' picks the "Default" entry (clears the family override), the
// panel's replacement for the old plain <select>'s blank placeholder
// option.
async function pickFont(page, name) {
  await page.click('#toolbar-fontfamily-btn');
  const query = name === '' ? 'Default' : name;
  await page.fill('#font-picker-search', query);
  await page.click(`#font-picker-list .font-picker-item:text-is("${query}")`);
}

// resetScroll wheels the editor's own internal scroll position back to
// 0. Any test that computes canvas-local Y coordinates by hand (rows
// at topMargin + rowIndex*lineHeight) must call this first: editing
// leaves ed.scrollY wherever scrollToCursor last put it -- e.g. a
// cleared document snaps to topMargin-fontSize = 80, not 0 -- which
// would silently shift every hand-computed Y by that amount.
async function resetScroll(page, canvas) {
  await canvas.hover();
  await page.mouse.wheel(0, -100000);
}

(async () => {
  const browser = await chromium.launch({ executablePath: chromiumPath, args: ['--no-sandbox'] });
  // Wide/tall enough to give the toolbar (which has grown across many
  // roadmap phases -- style/font/paragraph/zoom/image controls) real
  // headroom: a narrower or shorter viewport wraps it across more rows,
  // shrinking resizeCanvas's own available-height budget and, with it,
  // how much of the canvas this file's many hand-computed click
  // positions can assume is actually on screen.
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
  const errors = [];
  page.on('console', msg => { if (msg.type() === 'error') errors.push(msg.text()); });
  page.on('pageerror', err => errors.push(String(err)));

  await page.goto(`http://localhost:${port}/index.html`, { waitUntil: 'networkidle' });
  await page.waitForTimeout(800);

  const canvas = page.locator('#editor-canvas');
  let box = await canvas.boundingBox();

  // --- Regression: click positions the cursor, typing inserts there ---
  await clearDoc(page, box);
  let state = await docState(page);
  assert(field(state, 'text') === '', 'select-all + backspace clears the document');
  assert(field(state, 'blocks') === 'paragraph', 'a cleared document is a single paragraph block');

  await page.keyboard.type('hello');
  state = await docState(page);
  assert(field(state, 'text') === 'hello', 'typing after a click inserts at the cursor');

  // --- Regression: drag-select + Bold toolbar button ---
  // Content starts at the page's 1in margins (96, 96), so the drag has
  // to happen over the text itself, not the top-left corner.
  await page.mouse.move(box.x + 100, box.y + 100);
  await page.mouse.down();
  await page.mouse.move(box.x + 130, box.y + 100);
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
  await page.mouse.click(box.x + 140, box.y + 10); // ~5 characters in from the 96px left margin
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
  await page.click('#toolbar-strikethrough');
  state = await docState(page);
  assert(field(state, 'selStrikethrough') === 'true', 'toolbar Strike button toggled it on, got selStrikethrough=' + field(state, 'selStrikethrough'));
  await page.click('#toolbar-strikethrough'); // toggling the same button again clears it
  state = await docState(page);
  assert(field(state, 'selStrikethrough') === 'false', 'toolbar Strike button toggled it back off, got selStrikethrough=' + field(state, 'selStrikethrough'));

  // --- Text color / highlight: set-not-toggle pickers, cleared by
  // their own dedicated Clear buttons (an <input type="color"> can't
  // itself represent "no override" the way a <select>'s blank
  // placeholder entry does). Playwright's fill() doesn't support
  // type="color" (it's a native OS picker, not a text-like input), so
  // the value is set directly and a real "change" event dispatched --
  // the same event the browser fires once a user actually picks a
  // color, which is what toolbar-color's own listener is wired to. ---
  await page.$eval('#toolbar-color', el => { el.value = '#ff0000'; el.dispatchEvent(new Event('change')); });
  state = await docState(page);
  assert(field(state, 'selColor') === '#ff0000', 'the text color picker set #ff0000 on the selection, got selColor=' + field(state, 'selColor'));
  await page.$eval('#toolbar-highlight', el => { el.value = '#fff59d'; el.dispatchEvent(new Event('change')); });
  state = await docState(page);
  assert(field(state, 'selHighlight') === '#fff59d', 'the highlight picker set #fff59d on the selection, got selHighlight=' + field(state, 'selHighlight'));
  await page.click('#toolbar-color-clear');
  state = await docState(page);
  assert(field(state, 'selColor') === '', 'the text color Clear button cleared the override, got selColor=' + field(state, 'selColor'));
  await page.click('#toolbar-highlight-clear');
  state = await docState(page);
  assert(field(state, 'selHighlight') === '', 'the highlight Clear button cleared the override, got selHighlight=' + field(state, 'selHighlight'));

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

  // --- Named styles: toolbar style picker sets the block's StyleName
  // without touching its structural Kind; Link toggles a character
  // style on and off the selection ---
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('a paragraph');
  await page.selectOption('#toolbar-style', 'Heading 2');
  state = await docState(page);
  assert(field(state, 'blockStyleName') === 'Heading 2', "style picker set the block's StyleName, got blockStyleName=" + field(state, 'blockStyleName'));
  assert(field(state, 'blocks') === 'paragraph', "applying a named style must not change the block's structural Kind, got blocks=" + field(state, 'blocks'));

  await page.selectOption('#toolbar-style', 'Normal');
  state = await docState(page);
  assert(field(state, 'blockStyleName') === 'Normal', 'style picker switched the block back to Normal, got blockStyleName=' + field(state, 'blockStyleName'));

  // --- Style editor: create a new named style (font chosen through the
  // shared font picker, not a duplicate implementation), save it, apply
  // it via the toolbar's own style picker (populated dynamically off
  // document.AllStyleNames(), not the static HTML options), then
  // delete it and confirm it's gone from that same picker. ---
  await page.click('#toolbar-styleeditor');
  page.once('dialog', async d => { await d.accept('My Custom Style'); });
  await page.click('#style-editor-new');
  let styleEditorName = await page.locator('#style-editor-name').textContent();
  assert(styleEditorName === 'My Custom Style', 'New Style prompt created and loaded a style named "My Custom Style", got: ' + styleEditorName);

  await page.check('#style-editor-bold');
  await page.fill('#style-editor-sizemult', '2');
  await page.click('#style-editor-font-btn');
  await page.fill('#font-picker-search', 'monospace');
  await page.click('#font-picker-list .font-picker-item:text-is("monospace")');
  const fontBtnLabel = await page.locator('#style-editor-font-btn').textContent();
  assert(fontBtnLabel === 'monospace', 'choosing a font through the style editor\'s own field (the shared font picker) updated its label, got: ' + fontBtnLabel);
  await page.click('#style-editor-save');
  await page.click('#style-editor-close');

  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('styled paragraph');
  await page.selectOption('#toolbar-style', 'My Custom Style');
  state = await docState(page);
  assert(field(state, 'blockStyleName') === 'My Custom Style', 'the newly created custom style is choosable from the toolbar style picker, got blockStyleName=' + field(state, 'blockStyleName'));
  assert(field(state, 'styleFontFamily') === 'monospace', "the style's own font (set via the style editor's font picker) reached layout, got styleFontFamily=" + field(state, 'styleFontFamily'));

  await page.selectOption('#toolbar-style', 'Normal');
  await page.click('#toolbar-styleeditor');
  await page.click('#style-editor-list .style-editor-item:text-is("My Custom Style")');
  await page.click('#style-editor-delete');
  const remainingOptions = await page.locator('#toolbar-style option').allTextContents();
  assert(!remainingOptions.includes('My Custom Style'), 'deleting the custom style removed it from the toolbar style picker, got options: ' + JSON.stringify(remainingOptions));
  await page.click('#style-editor-close');

  // --- Paragraph formatting applied directly to a selection, no named
  // style required: Line Spacing is a set-not-toggle picker (like Size),
  // Indent is Increase/Decrease buttons that step the block's own
  // *current effective* indent (SetBlockLineHeightMultiplier/
  // IncreaseBlockIndent/DecreaseBlockIndent). ---
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('paragraph formatting');
  state = await docState(page);
  assert(field(state, 'lineHeightMultiplier') === '1', "a Normal paragraph's resolved line-height multiplier is 1, got lineHeightMultiplier=" + field(state, 'lineHeightMultiplier'));
  assert(field(state, 'indentExtra') === '0', "a Normal paragraph's resolved indent is 0, got indentExtra=" + field(state, 'indentExtra'));

  await page.selectOption('#toolbar-lineheight', '2');
  state = await docState(page);
  assert(field(state, 'lineHeightMultiplier') === '2', 'the Line Spacing picker set 2 directly on the block, with no named style involved, got lineHeightMultiplier=' + field(state, 'lineHeightMultiplier'));
  assert(field(state, 'blockStyleName') === 'Normal', "setting line spacing directly didn't change the block's own StyleName, got blockStyleName=" + field(state, 'blockStyleName'));
  await page.selectOption('#toolbar-lineheight', '0');
  state = await docState(page);
  assert(field(state, 'lineHeightMultiplier') === '1', 'the Line Spacing picker\'s "Line spacing" placeholder entry cleared the override back to the style\'s own 1, got lineHeightMultiplier=' + field(state, 'lineHeightMultiplier'));

  await page.click('#toolbar-indent-increase');
  state = await docState(page);
  assert(field(state, 'indentExtra') === '20', 'one Increase Indent click set indentExtra to the 20px step, got indentExtra=' + field(state, 'indentExtra'));
  await page.click('#toolbar-indent-increase');
  state = await docState(page);
  assert(field(state, 'indentExtra') === '40', 'a second Increase Indent click compounds from the current effective value, got indentExtra=' + field(state, 'indentExtra'));
  await page.click('#toolbar-indent-decrease');
  state = await docState(page);
  assert(field(state, 'indentExtra') === '20', 'Decrease Indent steps back down, got indentExtra=' + field(state, 'indentExtra'));
  await page.click('#toolbar-indent-decrease');
  await page.click('#toolbar-indent-decrease'); // one more than the current 20px -- must clamp, not go negative
  state = await docState(page);
  assert(field(state, 'indentExtra') === '0', 'Decrease Indent clamps at 0 rather than going negative, got indentExtra=' + field(state, 'indentExtra'));

  // --- Text alignment: left/center/right/justify (BlockMeta.Alignment,
  // applied via layoutmodel.go's applyRowAlignment as a second pass
  // over layoutDocument's own left-aligned output). Left is the
  // default; switching to center/right visibly shifts a short line's
  // own first character further right (cursorX); justify deliberately
  // leaves a paragraph's own last (here, only) row unstretched, the
  // same "don't stretch a short final line to the margin" rule every
  // real word processor follows.
  const activeClass = async id => await page.locator(id).evaluate(el => el.classList.contains('active'));
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('hi');
  await page.keyboard.press('Home');
  state = await docState(page);
  assert(field(state, 'alignment') === 'left', 'a paragraph starts left-aligned, got alignment=' + field(state, 'alignment'));
  assert(await activeClass('#toolbar-align-left'), 'the Align Left button shows pressed by default');
  const leftX = parseInt(field(state, 'cursorX'), 10);

  await page.click('#toolbar-align-center');
  state = await docState(page);
  assert(field(state, 'alignment') === 'center', 'toolbar Align Center set the block alignment, got alignment=' + field(state, 'alignment'));
  assert(await activeClass('#toolbar-align-center'), 'the Align Center button shows pressed');
  assert(!(await activeClass('#toolbar-align-left')), 'the Align Left button un-presses once a different alignment is set');
  const centerX = parseInt(field(state, 'cursorX'), 10);
  assert(centerX > leftX, 'centering a short line shifted its first character right, got cursorX=' + centerX + ' (was ' + leftX + ' left-aligned)');

  await page.click('#toolbar-align-right');
  state = await docState(page);
  assert(field(state, 'alignment') === 'right', 'toolbar Align Right set the block alignment, got alignment=' + field(state, 'alignment'));
  assert(await activeClass('#toolbar-align-right'), 'the Align Right button shows pressed');
  const rightX = parseInt(field(state, 'cursorX'), 10);
  assert(rightX > centerX, 'right-aligning shifted the line further right than centering did, got cursorX=' + rightX + ' (was ' + centerX + ' centered)');

  await page.click('#toolbar-align-left');
  state = await docState(page);
  assert(field(state, 'alignment') === 'left', 'toolbar Align Left restored left alignment, got alignment=' + field(state, 'alignment'));
  assert(parseInt(field(state, 'cursorX'), 10) === leftX, 'switching back to left alignment restored the original position');

  await page.click('#toolbar-align-justify');
  state = await docState(page);
  assert(field(state, 'alignment') === 'justify', 'toolbar Align Justify set the block alignment, got alignment=' + field(state, 'alignment'));
  assert(await activeClass('#toolbar-align-justify'), 'the Align Justify button shows pressed');
  assert(parseInt(field(state, 'cursorX'), 10) === leftX, "a paragraph's own only (and so last) row stays unstretched under justify, got cursorX=" + field(state, 'cursorX'));

  // --- Right indent (BlockMeta.IndentRight): IndentExtra's mirror
  // image, stepped by the same Increase/Decrease button pattern.
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('hi');
  await page.keyboard.press('Home');
  state = await docState(page);
  assert(field(state, 'indentRight') === '0', 'a paragraph starts with no right indent, got indentRight=' + field(state, 'indentRight'));

  await page.click('#toolbar-indentright-increase');
  state = await docState(page);
  assert(field(state, 'indentRight') === '20', 'one Increase Right Indent click set indentRight to the 20px step, got indentRight=' + field(state, 'indentRight'));
  await page.click('#toolbar-indentright-increase');
  state = await docState(page);
  assert(field(state, 'indentRight') === '40', 'a second Increase Right Indent click compounds from the current effective value, got indentRight=' + field(state, 'indentRight'));
  await page.click('#toolbar-indentright-decrease');
  state = await docState(page);
  assert(field(state, 'indentRight') === '20', 'Decrease Right Indent steps back down, got indentRight=' + field(state, 'indentRight'));
  await page.click('#toolbar-indentright-decrease');
  await page.click('#toolbar-indentright-decrease'); // one more than the current 20px -- must clamp, not go negative
  state = await docState(page);
  assert(field(state, 'indentRight') === '0', 'Decrease Right Indent clamps at 0 rather than going negative, got indentRight=' + field(state, 'indentRight'));

  // Right indent actually narrows the row's own available width: with
  // the block right-aligned, its content sits flush against whatever
  // width remains after subtracting indentRight -- increasing it
  // shifts a right-aligned line's own start left by the same amount.
  await page.click('#toolbar-align-right');
  state = await docState(page);
  const rightAlignedX = parseInt(field(state, 'cursorX'), 10);
  await page.click('#toolbar-indentright-increase');
  state = await docState(page);
  assert(parseInt(field(state, 'cursorX'), 10) === rightAlignedX - 20, 'increasing the right indent narrowed a right-aligned row\'s own available width by the same 20px step, got cursorX=' + field(state, 'cursorX') + ' (was ' + rightAlignedX + ')');
  await page.click('#toolbar-indentright-decrease');
  await page.click('#toolbar-align-left');

  // --- Bullet list nesting: Tab/Shift+Tab step a bullet item's own
  // nesting Level (bulletlistmodel.go's BlockMeta.Level), which steps
  // both its own indent (a fixed per-level 20px, gutterIndentFor) and
  // its own bullet glyph (builtinBulletSymbols cycling, or a custom
  // per-level override from the Bullet List Editor below). ---
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('- item');
  await page.keyboard.press('Home');
  state = await docState(page);
  assert(field(state, 'bulletLevel') === '0', 'a bullet item starts at nesting level 0, got bulletLevel=' + field(state, 'bulletLevel'));
  const bulletLevel0X = parseInt(field(state, 'cursorX'), 10);

  await page.keyboard.press('Tab');
  state = await docState(page);
  assert(field(state, 'bulletLevel') === '1', 'Tab nested the bullet item one level deeper, got bulletLevel=' + field(state, 'bulletLevel'));
  assert(parseInt(field(state, 'cursorX'), 10) === bulletLevel0X + 20, 'nesting one level deeper shifted the text start right by the per-level 20px step, got cursorX=' + field(state, 'cursorX') + ' (was ' + bulletLevel0X + ')');
  await page.keyboard.press('Tab');
  state = await docState(page);
  assert(field(state, 'bulletLevel') === '2', 'a second Tab compounds, got bulletLevel=' + field(state, 'bulletLevel'));
  await page.keyboard.press('Shift+Tab');
  state = await docState(page);
  assert(field(state, 'bulletLevel') === '1', 'Shift+Tab un-nests one level, got bulletLevel=' + field(state, 'bulletLevel'));

  // The toolbar's own Level buttons do the same thing, for anyone who
  // doesn't reach for Tab.
  await page.click('#toolbar-bullet-increase');
  state = await docState(page);
  assert(field(state, 'bulletLevel') === '2', 'toolbar Level -> increased the nesting level, got bulletLevel=' + field(state, 'bulletLevel'));
  await page.click('#toolbar-bullet-decrease');
  await page.click('#toolbar-bullet-decrease');
  state = await docState(page);
  assert(field(state, 'bulletLevel') === '0', 'two toolbar Level <- decreases returned to level 0, got bulletLevel=' + field(state, 'bulletLevel'));
  await page.click('#toolbar-bullet-decrease'); // one more than 0 -- must clamp, not go negative
  state = await docState(page);
  assert(field(state, 'bulletLevel') === '0', 'Decrease clamps at 0 rather than going negative, got bulletLevel=' + field(state, 'bulletLevel'));

  // Tab/Shift+Tab is a no-op on a plain paragraph -- nesting only ever
  // means something for a bullet item. Enter once continues the list
  // (a new, empty BlockBulletItem); Enter again on that now-empty item
  // exits the list back to a plain paragraph in place
  // (newlineSmart's own "empty list item" rule), the same way typing
  // in a real editor exits a bulleted list.
  await page.keyboard.press('End');
  await page.keyboard.press('Enter');
  await page.keyboard.press('Enter');
  await page.keyboard.type('plain paragraph');
  await page.keyboard.press('Tab');
  state = await docState(page);
  assert(field(state, 'bulletLevel') === '0', 'Tab on a plain paragraph is a no-op, got bulletLevel=' + field(state, 'bulletLevel'));

  // --- Bullet List Editor (#bulletlist-panel): per-level symbol
  // customization, on top of the fixed per-level indent step above. ---
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.click('#toolbar-bulletlist');
  assert(await page.locator('#bulletlist-level-0').inputValue() === '•', "level 1's field starts on the app-wide default bullet symbol");
  assert(await page.locator('#bulletlist-level-1').inputValue() === '◦', "level 2's field starts on the built-in hollow-bullet default");
  assert(await page.locator('#bulletlist-level-2').inputValue() === '▪', "level 3's field starts on the built-in square default");

  await page.fill('#bulletlist-level-0', '1)');
  await page.fill('#bulletlist-level-1', '>');
  await page.click('#bulletlist-save');
  assert(await page.locator('#bulletlist-panel').isHidden(), 'Save closed the Bullet List Editor');

  await page.click('#toolbar-bulletlist');
  assert(await page.locator('#bulletlist-level-0').inputValue() === '1)', 'reopening shows the just-saved level-1 symbol');
  assert(await page.locator('#bulletlist-level-1').inputValue() === '>', 'reopening shows the just-saved level-2 symbol');
  assert(await page.locator('#bulletlist-level-2').inputValue() === '▪', 'level 3 was never touched, still shows its own built-in default');
  await page.click('#bulletlist-close');
  assert(await page.locator('#bulletlist-panel').isHidden(), 'Close hid the Bullet List Editor');

  // --- Special Character/Symbol Picker (#specialchar-panel): a
  // curated, searchable table (specialcharmodel.go's specialChars/
  // filterSpecialChars), inserting at the cursor and staying open
  // afterward so several characters can be inserted in a row. ---
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('price: ');
  await page.click('#toolbar-specialchar');
  assert(await page.locator('#specialchar-panel').isVisible(), 'toolbar button opened the Special Characters panel');
  const specialCharCount = await page.locator('.specialchar-item').count();
  assert(specialCharCount > 20, 'the panel starts showing its full curated table, got ' + specialCharCount + ' entries');

  await page.fill('#specialchar-search', 'euro');
  assert(await page.locator('.specialchar-item').count() === 1, 'searching "euro" narrows the grid to just the Euro sign entry');
  await page.click('.specialchar-item');
  state = await docState(page);
  assert(field(state, 'text') === 'price: €', 'clicking the Euro sign entry inserted it at the cursor, got: ' + JSON.stringify(field(state, 'text')));
  assert(await page.locator('#specialchar-panel').isVisible(), 'the panel stays open after inserting, so more characters can be inserted in a row');

  await page.fill('#specialchar-search', 'ellipsis');
  await page.click('.specialchar-item');
  state = await docState(page);
  assert(field(state, 'text') === 'price: €…', 'a second insert (Ellipsis) appended after the first, got: ' + JSON.stringify(field(state, 'text')));

  await page.fill('#specialchar-search', 'not-a-real-symbol-xyzzy');
  assert(await page.locator('.specialchar-empty').count() === 1, 'a search with no matches shows the grid\'s own empty state');

  await page.click('#specialchar-close');
  assert(await page.locator('#specialchar-panel').isHidden(), 'Close hid the Special Characters panel');
  await page.click('#toolbar-specialchar');
  assert(await page.locator('#specialchar-search').inputValue() === '', 'reopening clears the previous search back to the full table');
  await page.click('#specialchar-close');

  // --- Insert Link: a dialog (#link-panel) rather than a plain
  // toggle, since a link needs a real href stored alongside the Link
  // character style (linkmodel.go's insertLink/charFormat.Href).
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('hello world');
  await page.keyboard.press('Home');
  await page.keyboard.press('Control+Shift+ArrowRight'); // selects "hello"
  await page.click('#toolbar-link');
  assert(await page.locator('#link-panel').isVisible(), 'toolbar Link button opened the Insert Link dialog');
  assert(await page.locator('#link-label').inputValue() === 'hello', 'the label field prefilled with the current selection\'s own text, got ' + await page.locator('#link-label').inputValue());
  await page.fill('#link-href', 'https://example.com');
  await page.click('#link-insert');
  assert(await page.locator('#link-panel').isHidden(), 'Insert closed the dialog');
  state = await docState(page);
  assert(field(state, 'text') === 'hello world', 'inserting a link over an existing selection replaces it with the (unchanged) label text, got: ' + JSON.stringify(field(state, 'text')));
  assert(field(state, 'cursor') === '5', 'the cursor collapsed to right after the inserted label, got cursor=' + field(state, 'cursor'));
  await page.focus('#editor-hidden-input');
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // re-select "hello"
  state = await docState(page);
  assert(field(state, 'selStyleName') === 'Link', 'the inserted text carries the Link character style, got selStyleName=' + field(state, 'selStyleName'));
  assert(field(state, 'selHref') === 'https://example.com', 'the inserted text carries the href entered in the dialog, got selHref=' + field(state, 'selHref'));

  // Inserting with no selection at all (a collapsed cursor) inserts
  // brand-new text at that point instead of replacing anything.
  await page.keyboard.press('End');
  await page.keyboard.type(' ');
  await page.click('#toolbar-link');
  assert(await page.locator('#link-label').inputValue() === '', 'no selection means the label field starts empty');
  await page.fill('#link-label', 'a page');
  await page.fill('#link-href', 'https://example.com/page');
  await page.click('#link-insert');
  state = await docState(page);
  assert(field(state, 'text') === 'hello world a page', 'inserting a link at a collapsed cursor inserts new text rather than replacing anything, got: ' + JSON.stringify(field(state, 'text')));

  // The heading picker (a lightweight, no-navigation-required "search"
  // for an in-document link target) fills the href field with an
  // internal anchor when a heading is chosen. Own clean document, so
  // its one heading is unambiguous.
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('# A Heading');
  await page.keyboard.press('Enter');
  await page.keyboard.type('body text');
  await page.click('#toolbar-link');
  const headingOptions = await page.locator('#link-heading option').count();
  assert(headingOptions === 2, 'the heading picker lists the document\'s own headings plus its own placeholder entry, got ' + headingOptions);
  await page.selectOption('#link-heading', { label: 'A Heading' });
  const hrefAfterPick = await page.locator('#link-href').inputValue();
  assert(hrefAfterPick.startsWith('outline:'), 'choosing a heading filled the href field with an internal anchor, got ' + hrefAfterPick);
  await page.click('#link-cancel');
  assert(await page.locator('#link-panel').isHidden(), 'Cancel closed the dialog without inserting anything');

  // --- Link preview on hover: a small tooltip shows a link's own href
  // whenever the pointer sits over it, and hides once it moves off.
  // Own clean document, so "hoverLabel" is the only link present.
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('before hoverLabel after');
  await page.keyboard.press('Home');
  for (let i = 0; i < 7; i++) await page.keyboard.press('ArrowRight'); // collapse right before "hoverLabel"
  for (let i = 0; i < 10; i++) await page.keyboard.press('Shift+ArrowRight'); // selects "hoverLabel"
  await page.click('#toolbar-link');
  await page.fill('#link-href', 'https://example.com/hover');
  await page.click('#link-insert');
  box = await canvas.boundingBox();
  await page.keyboard.press('Home');
  for (let i = 0; i < 10; i++) await page.keyboard.press('ArrowRight'); // lands inside "hoverLabel"
  state = await docState(page);
  const hoverX = box.x + parseInt(field(state, 'cursorX'), 10);
  const hoverY = box.y + parseInt(field(state, 'cursorY'), 10) + 5;
  await page.mouse.move(hoverX, hoverY);
  assert(await page.locator('#link-preview').isVisible(), 'hovering over the link shows the preview tooltip');
  assert((await page.locator('#link-preview').textContent()) === 'https://example.com/hover', 'the tooltip shows the link\'s own href, got ' + await page.locator('#link-preview').textContent());
  await page.mouse.move(box.x + box.width - 5, box.y + box.height - 5); // far corner, off any link
  assert(await page.locator('#link-preview').isHidden(), 'moving off the link hides the preview tooltip');

  // --- Typography: per-character font size and family overrides. The
  // pickers SET a value on the selection (0/"" being "inherit"), and an
  // oversized run grows its row enough to change how much fits on a
  // page. ---
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('resize me please');
  await page.keyboard.press('Home');
  await page.keyboard.press('Control+Shift+ArrowRight'); // selects "resize"
  await page.selectOption('#toolbar-fontsize', '24');
  state = await docState(page);
  assert(field(state, 'selFontSize') === '24', 'font-size picker set 24 on the selection, got selFontSize=' + field(state, 'selFontSize'));
  await pickFont(page, 'monospace');
  state = await docState(page);
  assert(field(state, 'selFontFamily') === 'monospace', 'font-family picker set monospace on the selection, got selFontFamily=' + field(state, 'selFontFamily'));

  // The font picker panel itself: search narrows the rendered list
  // (down to the one matching item, here), and Escape closes it
  // without picking anything.
  await page.click('#toolbar-fontfamily-btn');
  await page.fill('#font-picker-search', 'Lora');
  let visibleItems = await page.locator('#font-picker-list .font-picker-item').count();
  assert(visibleItems === 1, 'searching "Lora" narrowed the font picker to one matching item, got ' + visibleItems);
  await page.fill('#font-picker-search', 'zzz-no-such-font');
  const emptyState = await page.locator('#font-picker-list .font-picker-empty').count();
  assert(emptyState === 1, 'an unmatched search shows the "No matching fonts" empty state');
  await page.press('#font-picker-search', 'Escape');
  const stillOpen = await page.locator('#font-picker').evaluate(el => !el.classList.contains('hidden'));
  assert(!stillOpen, 'Escape closed the font picker panel');
  state = await docState(page);
  assert(field(state, 'selFontFamily') === 'monospace', 'closing the picker via Escape left the prior monospace selection untouched, got selFontFamily=' + field(state, 'selFontFamily'));

  await page.selectOption('#toolbar-fontsize', '0');
  await pickFont(page, '');
  state = await docState(page);
  assert(field(state, 'selFontSize') === '0' && field(state, 'selFontFamily') === '', 'the pickers\' default entries cleared both overrides, got selFontSize=' + field(state, 'selFontSize') + ' selFontFamily=' + field(state, 'selFontFamily'));

  // Row growth: 31 default rows fit one Letter page (40 rows); the
  // same 31 rows at 32px (each row 44px instead of 22) cannot.
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  for (let i = 0; i < 30; i++) {
    await page.keyboard.press('Enter');
    await page.keyboard.type('x');
  }
  state = await docState(page);
  assert(field(state, 'pages') === '1', '31 default-size rows fit on one page, got pages=' + field(state, 'pages'));
  await page.keyboard.press('Control+a');
  await page.selectOption('#toolbar-fontsize', '32');
  state = await docState(page);
  assert(field(state, 'pages') === '2', 'the same rows at 32px grew tall enough to overflow onto a second page, got pages=' + field(state, 'pages'));

  // --- Images: the toolbar Image button inserts the chosen file as a
  // block of its own -- a real PNG (drawn on an in-page canvas and
  // encoded by the browser itself, not hand-typed bytes), chosen
  // through the real hidden <input type=file>. ---
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  await page.keyboard.type('above');
  const pngB64 = await page.evaluate(() => {
    const c = document.createElement('canvas');
    c.width = 300; c.height = 200;
    const g = c.getContext('2d');
    g.fillStyle = 'rgb(200, 30, 60)';
    g.beginPath(); g.arc(150, 100, 90, 0, 7); g.fill();
    return c.toDataURL('image/png').split(',')[1];
  });
  await page.setInputFiles('#image-file-input', {
    name: 'circle.png', mimeType: 'image/png', buffer: Buffer.from(pngB64, 'base64'),
  });
  // FileReader + decode + insert are async: poll #doc-state for the
  // image block instead of guessing a fixed delay (which flakes under
  // a loaded test machine).
  await page.waitForFunction(() => document.getElementById('doc-state').textContent.includes('image'), null, { timeout: 5000 });
  state = await docState(page);
  assert(field(state, 'blocks') === 'paragraph,image,paragraph', 'inserting an image split the line around an image block, got blocks=' + field(state, 'blocks'));

  // The image row is 200px tall (natural size fits the 624px column),
  // so the paragraph after it sits at baseline 96 + 200 + 22 = 318 --
  // clicking there lands on that trailing paragraph, proving the row
  // really got the image's height, and typing continues below the
  // image.
  await clickCanvas(canvas, 100, 318);
  await page.keyboard.type('below');
  state = await docState(page);
  assert(field(state, 'text') === 'above\n\nbelow', 'typing after clicking under the image landed on the trailing paragraph, got: ' + JSON.stringify(field(state, 'text')));
  assert(field(state, 'blocks') === 'paragraph,image,paragraph', 'the image block survived the typing, got blocks=' + field(state, 'blocks'));

  // --- Images: float + wrap. Center-floating the image takes it out
  // of the linear row flow and the surrounding text wraps BOTH sides
  // of its bounding box (see layout.go's exclusions/rowIntervals). ---
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  for (let i = 1; i <= 20; i++) {
    if (i > 1) await page.keyboard.press('Enter');
    await page.keyboard.type(`Line ${i}: the quick brown fox jumps over the lazy dog again and again.`);
  }
  await resetScroll(page, canvas);
  await clickCanvas(canvas, 10, 140); // start of "Line 3"'s row
  await page.setInputFiles('#image-file-input', {
    name: 'circle.png', mimeType: 'image/png', buffer: Buffer.from(pngB64, 'base64'),
  });
  await page.waitForFunction(() => document.getElementById('doc-state').textContent.includes('image'), null, { timeout: 5000 });
  state = await docState(page);
  assert(field(state, 'blocks').split(',').includes('image'), 'inserted the image mid-document, got blocks=' + field(state, 'blocks'));

  // While in flow, the image row occupies the band under Line 3's
  // split point -- click near its bottom to put the cursor on the
  // image line, then float it to the center. Inserting the image
  // auto-scrolled to follow the cursor (scrollToCursor) by however
  // much the canvas's own height happens to leave the cursor's row
  // outside [0, viewportH) -- not necessarily 0 -- so this click's
  // hand-computed Y needs scrollY reset back to a known baseline
  // first, same as resetScroll's own doc comment already requires for
  // any hand-computed canvas-local Y.
  await resetScroll(page, canvas);
  await clickCanvas(canvas, 200, 330);
  state = await docState(page);
  assert(field(state, 'imageFloat') === 'none', 'the freshly inserted image starts in flow, got imageFloat=' + field(state, 'imageFloat'));
  await page.selectOption('#toolbar-float', 'center');
  state = await docState(page);
  assert(field(state, 'imageFloat') === 'center', 'the Float picker set center on the image, got imageFloat=' + field(state, 'imageFloat'));

  // With the float in place, the image's old Y band belongs to wrapped
  // text: clicking well inside the right-side span at that height must
  // land on ordinary paragraph text (a cursor position past the image
  // line's own '\n' at ~141), not on the image or its anchor line.
  await clickCanvas(canvas, 600, 200);
  state = await docState(page);
  const wrappedCursor = parseInt(field(state, 'cursor'), 10);
  assert(wrappedCursor > 150, 'clicking beside the centered float landed in wrapped text (cursor=' + wrappedCursor + ' > 150), not on the image line');
  assert(field(state, 'imageFloat') === 'none', "the wrapped text's own line reports no float, got imageFloat=" + field(state, 'imageFloat'));

  // --- Images: contour wrap. The 300x200 PNG's circle (r=90 around
  // 150,100) leaves its bounding box's corners transparent; switching
  // the wrap from Box to Contour lets text flow into those corners.
  // The centered box spans x 258..558 with its top band around y
  // 168-190, where the circle's opaque pixels only span ~338..478 --
  // so a click at (300, 184) sits inside the box but outside the
  // circle. ---
  await clickCanvas(canvas, 300, 184);
  state = await docState(page);
  const boxCursorX = parseInt(field(state, 'cursorX'), 10);
  assert(boxCursorX < 265, 'box wrap keeps text out of the whole bounding box: the click snapped left of it, got cursorX=' + boxCursorX);

  await clickCanvas(canvas, 260, 162); // the float's own anchor point (its line)
  state = await docState(page);
  assert(field(state, 'imageFloat') === 'center' && field(state, 'imageWrap') === 'box', 'selected the floating image (imageFloat=' + field(state, 'imageFloat') + ' imageWrap=' + field(state, 'imageWrap') + ')');
  await page.selectOption('#toolbar-wrap', 'contour');
  state = await docState(page);
  assert(field(state, 'imageWrap') === 'contour', 'the Wrap picker switched the image to contour wrap, got imageWrap=' + field(state, 'imageWrap'));

  await clickCanvas(canvas, 300, 184);
  state = await docState(page);
  const contourCursorX = parseInt(field(state, 'cursorX'), 10);
  assert(contourCursorX > 280, 'contour wrap lets text into the transparent corner beside the circle, got cursorX=' + contourCursorX);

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
  await resetScroll(page, canvas);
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
  // Y = topMargin + rowIndex*lineHeight = 96, 118, 140 for three plain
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

  await resetScroll(page, canvas);
  await clickCanvas(canvas, 10, 118); // "two"'s row
  await page.keyboard.press('Home');
  await page.keyboard.press('Shift+End');
  await page.click('#toolbar-columns-3');
  state = await docState(page);
  assert(field(state, 'columns') === '3', 'toolbar Columns:3 applied to the selected middle block ("two"), got columns=' + field(state, 'columns'));

  // OnMouseDown re-focuses the hidden input itself, so no explicit
  // refocus click is needed after the toolbar button click above.
  await clickCanvas(canvas, 10, 140); // "three"'s row, right after the bounded selection
  state = await docState(page);
  assert(field(state, 'columns') === '1', 'the block after the selection reverted to the prior value (1) instead of the change leaking past it, got columns=' + field(state, 'columns'));

  await clickCanvas(canvas, 10, 96); // "one"'s row, before the selection
  state = await docState(page);
  assert(field(state, 'columns') === '1', 'the block before the selection was never touched, got columns=' + field(state, 'columns'));

  // --- Columns: a region that starts partway down a page keeps its
  // *later* columns below the region's own top row (see layout.go's
  // regionTop/clampFrameChainTop). Regression: a two-column region
  // following full-width one-column lines used to lay its second
  // column's text at the page's very top, straight over those
  // full-width lines. Long intro lines matter here: they reach well
  // into column 1's x-band, so the overlap (or its absence) is
  // observable through which block a click up there resolves to. ---
  await clearDoc(page, box);
  for (let i = 1; i <= 24; i++) {
    if (i > 1) await page.keyboard.press('Enter');
    await page.keyboard.type(`Line ${i}: the quick brown fox jumps over the lazy dog again and again.`);
  }
  // Rows sit at Y = 96 + rowIndex*22 while everything is still one
  // column; "Line 8"'s row is at 96 + 7*22 = 250. Click it, then set
  // an open-ended 2-column marker there: blocks 0-6 stay full-width,
  // the 2-column region runs from block 7 on, still on page 1.
  await resetScroll(page, canvas);
  await clickCanvas(canvas, 10, 250);
  await page.click('#toolbar-columns-2');
  state = await docState(page);
  assert(field(state, 'columns') === '2', 'set up a 2-column region starting at "Line 8", got columns=' + field(state, 'columns'));

  // Click deep inside column 1's x-band at the page's top, where the
  // full-width intro lines are. With the clip in place, column 1 has
  // no characters up there, so the click resolves to the nearest
  // intro line (a 1-column block); before the fix, column 1's own
  // text sat at that exact spot and would win the hit-test instead.
  await clickCanvas(canvas, 620, 118);
  state = await docState(page);
  assert(field(state, 'cursorCol') === '0', "clicking column 1's band above the region top resolved to the full-width intro (cursorCol=0), got cursorCol=" + field(state, 'cursorCol'));
  assert(field(state, 'columns') === '1', "the block that click landed in is one of the 1-column intro lines, got columns=" + field(state, 'columns'));

  // And at the region's top itself, column 1 does hold the region's
  // own overflow content (the last line's wrapped tail lands there,
  // starting exactly at the region top row, Y=250) -- the clip must
  // start the column at the region top, not remove it altogether.
  await clickCanvas(canvas, 500, 250);
  state = await docState(page);
  assert(field(state, 'cursorCol') === '1', "clicking column 1 below the region top landed in the region's second column, got cursorCol=" + field(state, 'cursorCol'));
  assert(field(state, 'columns') === '2', 'that block is part of the 2-column region, got columns=' + field(state, 'columns'));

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
  await resetScroll(page, canvas);
  await clickCanvas(canvas, 10, 20); // top of column 0, the very first character
  state = await docState(page);
  assert(field(state, 'cursor') === '0', 'clicking the very first character moved the cursor to the start, got cursor=' + field(state, 'cursor'));
  assert(field(state, 'cursorCol') === '0', 'the very start of the document is in column 0, got cursorCol=' + field(state, 'cursorCol'));
  await page.keyboard.press('ArrowUp');
  state = await docState(page);
  assert(field(state, 'cursor') === '0', 'ArrowUp at the very top of column 0 stayed in place rather than jumping to column 1, got cursor=' + field(state, 'cursor'));
  assert(field(state, 'cursorCol') === '0', 'ArrowUp at the top clamped within column 0, got cursorCol=' + field(state, 'cursorCol'));

  // --- Page size: the toolbar picker switches the document's page
  // dimensions (Letter/A4/Custom), a per-document choice. Verified
  // here, before Design mode (below) ever sets an explicit frame
  // override for column 0 -- once that happens, frameW reflects the
  // override's own fixed pixels rather than page geometry, by design
  // (an explicit override wins over the computed default). ---
  await clearDoc(page, box);
  state = await docState(page);
  assert(field(state, 'pageSize') === 'letter', 'a document starts on the default Letter page size, got pageSize=' + field(state, 'pageSize'));
  assert(field(state, 'frameW') === '624', 'Letter default frame width is 816 - 96 - 96 = 624, got frameW=' + field(state, 'frameW'));

  await page.selectOption('#toolbar-pagesize', 'a4');
  state = await docState(page);
  assert(field(state, 'pageSize') === 'a4', 'the Page Size picker switched to A4, got pageSize=' + field(state, 'pageSize'));
  assert(field(state, 'frameW') === '602', "A4's default frame width is 794 - 96 - 96 = 602, got frameW=" + field(state, 'frameW'));

  // Custom: window.Prompt fires twice in sequence (width, then
  // height); a persistent listener answers each in turn, then is
  // removed so it can't also swallow a later, unrelated dialog (the
  // Design mode Explode tool's own prompt, further down this file).
  let promptCount = 0;
  const pageSizeDialogHandler = async d => {
    await d.accept(promptCount++ === 0 ? '4' : '6'); // 4in x 6in = 384x576px
  };
  page.on('dialog', pageSizeDialogHandler);
  await page.selectOption('#toolbar-pagesize', 'custom');
  await page.waitForTimeout(200);
  page.off('dialog', pageSizeDialogHandler);
  state = await docState(page);
  assert(field(state, 'pageSize') === 'custom', 'the Page Size picker accepted a custom size, got pageSize=' + field(state, 'pageSize'));
  assert(field(state, 'frameW') === '192', '4in (384px) custom page minus 2x96px margins is 192, got frameW=' + field(state, 'frameW'));

  await page.selectOption('#toolbar-pagesize', 'letter');
  state = await docState(page);
  assert(field(state, 'pageSize') === 'letter', 'the Page Size picker switched back to Letter, got pageSize=' + field(state, 'pageSize'));
  assert(field(state, 'frameW') === '624', 'switching back to Letter restored the default frame width, got frameW=' + field(state, 'frameW'));

  // --- Zoom: 100% (default)/50% are fixed factors; Fit Width/Fit
  // Height recompute a factor of their own against available space.
  // canvasLocal's own division by zoom (verified below via a hit-test
  // at a scaled position) is what keeps every existing pixel-based
  // interaction in this file working unchanged at any zoom, the same
  // way CSS-centering the canvas element itself needed no internal
  // offset (see resizeCanvas's doc comment). ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('zoom test');
  await page.keyboard.press('Home');
  state = await docState(page);
  assert(field(state, 'zoom') === '1', 'a document starts at 100% zoom, got zoom=' + field(state, 'zoom'));
  // boundingBox() reports the canvas's *border-inclusive* box (a 1px
  // solid border each side, see #editor-canvas's own CSS) -- every
  // width/height compared below against a page-dimension-derived
  // expectation adds this back.
  const canvasBorderPx = 2;
  let canvasBox = await canvas.boundingBox();
  assert(Math.round(canvasBox.width) === 816 + canvasBorderPx, 'at 100% zoom the canvas is exactly page-width (816px) plus its border, got width=' + Math.round(canvasBox.width));

  // Clicking well past the end of the one-line ("zoom test", 9 chars)
  // document lands on the last character -- the same "click past the
  // end of the line" pattern used elsewhere in this file.
  await clickCanvas(canvas, 700, 50);
  state = await docState(page);
  assert(field(state, 'cursor') === '9', 'clicking well past the end of "zoom test" lands on the last character at 100% zoom, got cursor=' + field(state, 'cursor'));

  await page.selectOption('#toolbar-zoom', '0.5');
  state = await docState(page);
  assert(field(state, 'zoom') === '0.5', 'the zoom picker set 50%, got zoom=' + field(state, 'zoom'));
  canvasBox = await canvas.boundingBox();
  assert(Math.round(canvasBox.width) === 408 + canvasBorderPx, 'at 50% zoom the canvas backing store (and so its rendered size) is half page-width (408px) plus its border, got width=' + Math.round(canvasBox.width));

  await page.keyboard.press('Home'); // move the cursor away from the end before re-testing the same click
  // The same document position -- past the end of the line -- is now
  // reached at HALF the canvas-local pixel offset that reached it at
  // 100% zoom, proving canvasLocal divides screen pixels by zoom
  // rather than the canvas just rendering everything shrunk with
  // hit-testing left unscaled (which would still land on cursor=9,
  // but only by clicking at the *same*, not halved, offset).
  await clickCanvas(canvas, 350, 25);
  state = await docState(page);
  assert(field(state, 'cursor') === '9', 'clicking at half the 100%-zoom offset lands on the same last character at 50% zoom, got cursor=' + field(state, 'cursor'));

  await page.selectOption('#toolbar-zoom', 'fit-width');
  state = await docState(page);
  const fitWidthZoom = parseFloat(field(state, 'zoom'));
  assert(fitWidthZoom !== 1 && fitWidthZoom !== 0.5 && fitWidthZoom > 0, 'Fit Width computed a zoom factor of its own, got zoom=' + field(state, 'zoom'));
  const bodyWidth = await page.evaluate(() => document.body.clientWidth);
  canvasBox = await canvas.boundingBox();
  assert(Math.abs(canvasBox.width - bodyWidth) < 2 + canvasBorderPx, 'Fit Width sized the canvas to the available body width (' + bodyWidth + '), got width=' + canvasBox.width);

  await page.selectOption('#toolbar-zoom', 'fit-height');
  state = await docState(page);
  const fitHeightZoom = parseFloat(field(state, 'zoom'));
  assert(fitHeightZoom > 0 && fitHeightZoom !== fitWidthZoom, 'Fit Height computed its own zoom factor, independent of Fit Width\'s, got zoom=' + field(state, 'zoom'));
  canvasBox = await canvas.boundingBox();
  // Fit Height picks zoom so one page's height (1056px at Letter) fits
  // the viewport height the canvas itself already occupies -- so the
  // canvas's own rendered width should equal 816 * (canvasHeight/1056)
  // within rounding.
  const expectedFitHeightWidth = 816 * (canvasBox.height / 1056);
  assert(Math.abs(canvasBox.width - expectedFitHeightWidth) < 2 + canvasBorderPx, 'Fit Height\'s canvas width (' + canvasBox.width + ') matches 816 * (canvasHeight/1056) = ' + expectedFitHeightWidth);

  await page.selectOption('#toolbar-zoom', '1');
  state = await docState(page);
  assert(field(state, 'zoom') === '1', 'switching back to 100% zoom restored zoom=1, got zoom=' + field(state, 'zoom'));
  canvasBox = await canvas.boundingBox();
  assert(Math.round(canvasBox.width) === 816 + canvasBorderPx, 'switching back to 100% zoom restored the page-width canvas, got width=' + Math.round(canvasBox.width));

  // --- Design mode: breaking a column into stacked-but-linked frames
  // a layout designer can move/resize/reshape/split (multi-column
  // phase 2). All positions below are computed from the *default*
  // single-column frame (X=96, Y=96, W=624, H=864 -- leftMargin/
  // topMargin/pageWidth-leftMargin-pageMarginRight/
  // pageHeight-topMargin-pageMarginBottom on a US Letter page), so a
  // click at a specific offset always starts from a known frame, not
  // wherever it happened to be left by an earlier test. ---
  // dragFrameGesture fetches the canvas's bounding box *after*
  // hovering to the start position, not before: hover() auto-scrolls
  // the target into view if needed (the same page-scroll-drift trap
  // documented earlier around clickCanvas), and a box captured before
  // that scroll would put the drag's end position at stale coordinates.
  async function dragFrameGesture(startX, startY, endX, endY) {
    await canvas.hover({ position: { x: startX, y: startY } });
    const b = await canvas.boundingBox();
    await page.mouse.down();
    await page.mouse.move(b.x + endX, b.y + endY, { steps: 5 });
    await page.mouse.up();
  }

  // near tolerates the +/-1px rounding a real drag gesture picks up
  // from the canvas's own fractional (sub-pixel) on-screen position --
  // the drag math itself (applyHandleDelta) is exact and already
  // covered exactly by frames_test.go's native tests; this is only
  // about mouse-event pixel measurement, not correctness.
  function near(actual, expected, tol = 2) {
    return Math.abs(parseInt(actual, 10) - expected) <= tol;
  }

  box = await canvas.boundingBox(); // refresh: earlier tests may have scrolled the page
  await clearDoc(page, box);
  await page.focus('#editor-hidden-input');
  await page.keyboard.type('Hello frame');
  // The click(es) above can leave ed.scrollY at a small nonzero value
  // (scrollToCursor snapping the new cursor minimally into view) --
  // every Design-mode canvas-local coordinate below is computed
  // assuming scrollY=0 (canvas-local Y == absolute document Y), so
  // reset it explicitly first, the same wheel-scroll trick the
  // scrolling regression test above uses.
  await canvas.hover();
  await page.mouse.wheel(0, -100000);
  state = await docState(page);
  assert(field(state, 'scrollY') === '0', 'scrollY reset to 0 before Design-mode coordinate math, got scrollY=' + field(state, 'scrollY'));
  assert(field(state, 'designMode') === 'false', 'Design mode starts off, got designMode=' + field(state, 'designMode'));
  assert(field(state, 'frameX') === '96' && field(state, 'frameY') === '96' && field(state, 'frameW') === '624' && field(state, 'frameH') === '864',
    'the untouched column reports the default computed frame, got frameX=' + field(state, 'frameX') + ' frameY=' + field(state, 'frameY') + ' frameW=' + field(state, 'frameW') + ' frameH=' + field(state, 'frameH'));

  await page.click('#toolbar-design');
  state = await docState(page);
  assert(field(state, 'designMode') === 'true', 'toolbar Design mode button turned it on, got designMode=' + field(state, 'designMode'));

  // --- Design mode: dragging a frame's body moves it (position only) ---
  await dragFrameGesture(200, 200, 260, 240); // +60,+40 from a point well inside the body
  state = await docState(page);
  assert(near(field(state, 'frameX'), 156) && near(field(state, 'frameY'), 136),
    'dragging the frame body moved it by the drag delta, got frameX=' + field(state, 'frameX') + ' frameY=' + field(state, 'frameY'));
  assert(near(field(state, 'frameW'), 624) && near(field(state, 'frameH'), 864), 'moving the body left its size unchanged, got frameW=' + field(state, 'frameW') + ' frameH=' + field(state, 'frameH'));

  // --- Design mode: dragging a top-right corner resizes both
  // dimensions from that corner, leaving the opposite (bottom-left)
  // corner fixed. Frame is now at ~(156, 136, 624, 864) from the move
  // above, so its top-right corner sits at ~(156+624, 136) = (780, 136). ---
  await dragFrameGesture(780, 136, 730, 186); // -50 in X, +50 in Y
  state = await docState(page);
  assert(near(field(state, 'frameX'), 156), 'resizing from the top-right corner left X unchanged, got frameX=' + field(state, 'frameX'));
  assert(near(field(state, 'frameY'), 186), 'the top-right corner\'s Y moved by the drag delta, got frameY=' + field(state, 'frameY'));
  assert(near(field(state, 'frameW'), 574), 'the top-right corner\'s width shrank by the drag delta, got frameW=' + field(state, 'frameW'));
  assert(near(field(state, 'frameH'), 814), 'shrinking from the top made height shrink too (bottom edge fixed), got frameH=' + field(state, 'frameH'));

  // --- Design mode: the Explode tool re-partitions a frame's total
  // extent into N equal stacked boxes, answered via a real prompt() ---
  page.once('dialog', async d => { await d.accept('4'); });
  await page.click('#toolbar-explode');
  await clickCanvas(canvas, 250, 300); // inside the (moved/resized) frame's body
  state = await docState(page);
  assert(near(field(state, 'frameH'), 814 / 4), 'Explode into 4 split the frame\'s ~814px height into four equal ~203.5px boxes, got frameH=' + field(state, 'frameH'));

  await page.click('#toolbar-design');
  state = await docState(page);
  assert(field(state, 'designMode') === 'false', 'toolbar Design mode button turned it back off, got designMode=' + field(state, 'designMode'));

  // --- Pageless: the toolbar toggle switches the document to one
  // continuous flow (no page breaks at all, Google Docs' "pageless"
  // view) and back. A document property, not a transient UI state. ---
  // Element-relative click first: it scrolls the canvas back into view
  // if a toolbar-button click above scrolled the page, so the fresh
  // boundingBox below is accurate for clearDoc's raw-coordinate clicks.
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  state = await docState(page);
  assert(field(state, 'pageless') === 'false', 'a document starts in the default paged view, got pageless=' + field(state, 'pageless'));

  for (let i = 0; i < 60; i++) {
    await page.keyboard.press('Enter');
    await page.keyboard.type('x');
  }
  state = await docState(page);
  assert(field(state, 'pages') === '2', '60 short lines overflow onto a second page while paged, got pages=' + field(state, 'pages'));

  await page.click('#toolbar-pageless');
  state = await docState(page);
  assert(field(state, 'pageless') === 'true', 'toolbar Pageless button switched to the continuous view, got pageless=' + field(state, 'pageless'));
  assert(field(state, 'pages') === '1', 'pageless view has no page breaks -- the same content is one continuous flow, got pages=' + field(state, 'pages'));
  // The cursor is still at the very end of the document (typing left it
  // there); its own cursorY, in this now-pageless layout, is exactly
  // the last character's Y -- the same lay.Chars[len(lay.Chars)-1].Y
  // clampScroll's own pageless contentHeight is computed from.
  const lastCharY = parseInt(field(state, 'cursorY'), 10);

  // Design mode is page geometry; the toggle must be a no-op here.
  await page.click('#toolbar-design');
  state = await docState(page);
  assert(field(state, 'designMode') === 'false', 'Design mode stays off in pageless view, got designMode=' + field(state, 'designMode'));

  // Scrolling clamps against the *content's* own height now, not a
  // page-count-derived height (there are no pages) -- and a click deep
  // in the continuous flow still resolves to the row actually under
  // it, where a paged-view page-number guess would point past every
  // character in the document (see document.pageAt).
  await canvas.hover();
  await page.mouse.wheel(0, 100000);
  state = await docState(page);
  const pagelessMaxScroll = parseInt(field(state, 'scrollY'), 10);
  // Derived from the app's own reported geometry (lastCharY + the 96px
  // bottom margin clampScroll's pageless contentHeight uses, minus the
  // canvas's own current viewport height) rather than a fixed magic
  // number -- a hardcoded threshold here is exactly what silently
  // broke the last time the toolbar grew tall enough to shrink the
  // canvas's own available height (see resizeCanvas). This stays
  // correct regardless of viewport size or how many toolbar controls
  // exist.
  canvasBox = await canvas.boundingBox();
  const expectedMaxScroll = (lastCharY + 96) - (canvasBox.height - canvasBorderPx);
  assert(Math.abs(pagelessMaxScroll - expectedMaxScroll) < 5, 'pageless scroll clamps to content height minus the viewport height (not a page-derived height), got scrollY=' + pagelessMaxScroll + ' want ~' + expectedMaxScroll);
  // 60 x-lines = 120 characters; the end-of-document fallback (what a
  // paged-view page-number guess degrades to, since no character
  // matches a page > 0) would put the cursor at exactly 120.
  await clickCanvas(canvas, 100, 200);
  state = await docState(page);
  const deepCursor = parseInt(field(state, 'cursor'), 10);
  assert(deepCursor > 0 && deepCursor < 119, 'clicking deep in the continuous flow landed on the row under the pointer (not the end-of-document fallback), got cursor=' + deepCursor);
  await page.mouse.wheel(0, -100000);
  state = await docState(page);
  assert(field(state, 'scrollY') === '0', 'pageless wheel-scroll still clamps back to 0, got scrollY=' + field(state, 'scrollY'));

  await page.click('#toolbar-pageless');
  state = await docState(page);
  assert(field(state, 'pageless') === 'false', 'toolbar Pageless button toggled back to paged view, got pageless=' + field(state, 'pageless'));
  assert(field(state, 'pages') === '2', 'the paged view paginates the same content onto two pages again, got pages=' + field(state, 'pages'));

  // --- View Margins: a purely visual guide-rectangle toggle (no
  // effect on layout/pages, just what drawPages additionally paints).
  assert(field(state, 'showMargins') === 'false', 'margin guides start off, got showMargins=' + field(state, 'showMargins'));
  await page.click('#toolbar-view-margins');
  state = await docState(page);
  assert(field(state, 'showMargins') === 'true', 'toolbar View Margins button turned the guide on, got showMargins=' + field(state, 'showMargins'));
  assert(field(state, 'pages') === '2', 'toggling margin guides does not affect pagination, got pages=' + field(state, 'pages'));
  await page.click('#toolbar-view-margins');
  state = await docState(page);
  assert(field(state, 'showMargins') === 'false', 'toolbar View Margins button turned the guide back off, got showMargins=' + field(state, 'showMargins'));

  // --- Keyboard shortcut reference panel: a static cheat-sheet, no
  // document state of its own to check beyond open/close working. ---
  assert(await page.locator('#shortcuts-panel').isHidden(), 'the shortcuts panel starts hidden');
  await page.click('#toolbar-shortcuts');
  assert(await page.locator('#shortcuts-panel').isVisible(), 'toolbar Shortcuts button opened the reference panel');
  assert((await page.locator('.shortcuts-table tr').count()) > 10, 'the shortcuts table lists a real set of rows, not an empty table');
  await page.click('#shortcuts-close');
  assert(await page.locator('#shortcuts-panel').isHidden(), 'Close hid the shortcuts panel');

  // --- Document outline: lists heading blocks in order, with the
  // right level, and jumps the cursor there when clicked
  // (outlinemodel.go/outline.go). ---
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  await page.focus('#editor-hidden-input');

  await page.click('#toolbar-outline');
  assert((await page.locator('.outline-empty').count()) === 1, 'a document with no headings shows the outline\'s own empty state');
  await page.click('#outline-close');
  await page.focus('#editor-hidden-input');

  await page.keyboard.type('# Title');
  await page.keyboard.press('Enter');
  await page.keyboard.type('intro text');
  await page.keyboard.press('Enter');
  await page.keyboard.type('## Section');
  await page.keyboard.press('Enter');
  await page.keyboard.type('more text');

  await page.click('#toolbar-outline');
  const outlineItems = page.locator('.outline-item');
  assert(await outlineItems.count() === 2, 'the outline lists exactly the two heading blocks, not the plain paragraphs, got ' + await outlineItems.count());
  assert(await outlineItems.nth(0).textContent() === 'Title', 'the first outline entry is the Heading 1 block\'s own text, got ' + await outlineItems.nth(0).textContent());
  assert(await outlineItems.nth(1).textContent() === 'Section', 'the second outline entry is the Heading 2 block\'s own text, got ' + await outlineItems.nth(1).textContent());
  assert(await outlineItems.nth(0).evaluate(el => el.classList.contains('outline-level-1')), 'the Heading 1 entry carries the level-1 CSS class');
  assert(await outlineItems.nth(1).evaluate(el => el.classList.contains('outline-level-2')), 'the Heading 2 entry carries the level-2 CSS class');

  await outlineItems.nth(1).click();
  assert(await page.locator('#outline-panel').isHidden(), 'clicking an outline entry closes the panel');
  state = await docState(page);
  assert(field(state, 'cursor') === '17', 'clicking the "Section" entry moved the cursor to that heading\'s own start, got cursor=' + field(state, 'cursor'));

  // --- Toolbar reflects live selection/cursor formatting state
  // (Google Docs' own "mixed selection = blank control" convention):
  // a toggle button shows pressed only when uniformly on, a picker
  // shows the uniform value or blanks when the selection/span differs.
  // Selections are built with Home/Shift+ArrowRight rather than
  // hand-computed canvas coordinates, so these don't join the
  // toolbar-growth-shrinks-canvas-height fragility class every other
  // hand-clicked test here has to account for.
  const isActive = async id => await page.locator(id).evaluate(el => el.classList.contains('active'));
  // Toolbar clicks/selects steal focus from the hidden input that
  // keyboard.press targets; refocusing it (without touching the
  // canvas, which would move the cursor) lets the next keyboard step
  // act on the same selection rather than a fresh click position.
  const refocus = async () => await page.focus('#editor-hidden-input');

  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  await page.keyboard.type('hello world');
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // selects "hello"

  assert(!(await isActive('#toolbar-bold')), 'Bold starts unpressed on a plain selection');
  await page.click('#toolbar-bold');
  await refocus();
  assert(await isActive('#toolbar-bold'), 'Bold shows pressed once the whole selection is bold');
  assert(!(await isActive('#toolbar-italic')), 'Italic stays unpressed -- only Bold was toggled');

  // Extending the selection to include "world" (never bolded) makes
  // Bold's own state mixed -- blanked, not an arbitrary pick.
  await page.keyboard.press('Shift+End');
  assert(!(await isActive('#toolbar-bold')), 'Bold un-presses over a mixed (partially bold) selection');

  // No selection: the toolbar reflects the character immediately to
  // the cursor's left (the same "typing here" format insert() itself
  // uses) -- collapse just after "hello" (bold) vs. after "world" (not).
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('ArrowRight');
  assert(await isActive('#toolbar-bold'), 'no-selection cursor right after bold text shows Bold pressed');
  await page.keyboard.press('End');
  assert(!(await isActive('#toolbar-bold')), 'no-selection cursor after non-bold "world" shows Bold unpressed');

  // Link is a character-scoped Style (not a bool field) but uses the
  // same active-class mechanism. Applying it goes through the Insert
  // Link dialog (#link-panel, exercised fully above); here it's just
  // the active-class reflection under test.
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // selects "hello"
  await page.click('#toolbar-link');
  await page.fill('#link-href', 'https://example.com');
  await page.click('#link-insert');
  await refocus();
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // re-select "hello"
  assert(await isActive('#toolbar-link'), 'Link shows pressed once applied to the whole selection');
  await page.keyboard.press('Shift+End');
  assert(!(await isActive('#toolbar-link')), 'Link un-presses over a mixed selection');

  // Font size picker: uniform shows the value; extending over a
  // differently-sized run blanks it (selectedIndex -1 reads value "").
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  await page.keyboard.type('big small');
  await page.keyboard.press('Home');
  for (let i = 0; i < 3; i++) await page.keyboard.press('Shift+ArrowRight'); // "big"
  await page.selectOption('#toolbar-fontsize', '24');
  await refocus();
  assert(await page.locator('#toolbar-fontsize').inputValue() === '24', 'Size picker reflects the just-applied uniform size');
  await page.keyboard.press('Shift+End'); // extend across "big small" -- mixed size
  assert(await page.locator('#toolbar-fontsize').inputValue() === '', 'Size picker blanks over a selection spanning two different sizes');

  // Paragraph Style picker, block-scoped: mixed across two
  // differently-styled blocks blanks the same way.
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  await page.keyboard.type('first');
  await page.keyboard.press('Enter');
  await page.keyboard.type('second');
  await page.keyboard.press('Home'); // start of "second" (still on that block)
  await page.selectOption('#toolbar-style', 'Heading 1');
  await refocus();
  assert(await page.locator('#toolbar-style').inputValue() === 'Heading 1', 'Style picker reflects the just-applied style on the cursor\'s own block');
  await page.keyboard.press('Control+a');
  assert(await page.locator('#toolbar-style').inputValue() === '', 'Style picker blanks when the selection spans blocks with different resolved styles (Heading 1 vs Normal)');

  // Line spacing picker, same block-span mixed rule, plus a plain
  // single-block uniform reflect.
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  await page.keyboard.type('para one');
  await page.keyboard.press('Home');
  await page.selectOption('#toolbar-lineheight', '2');
  await refocus();
  assert(await page.locator('#toolbar-lineheight').inputValue() === '2', 'Line spacing picker reflects the just-applied uniform value');

  // Font family button: a plain text label (not a <select>), so
  // "blank" is its own default "Font" text rather than an empty value.
  // Uses "Lora" (one of the four always-available builtins -- see
  // fontpicker.go's builtinFonts) rather than a fontserver-only family
  // like a real Google/system font, since this harness runs with no
  // ?fonts= server configured.
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  await page.keyboard.type('lora mono');
  await page.keyboard.press('Home');
  for (let i = 0; i < 4; i++) await page.keyboard.press('Shift+ArrowRight'); // "lora"
  await pickFont(page, 'Lora');
  await refocus();
  assert(await page.locator('#toolbar-fontfamily-btn').textContent() === 'Lora', 'Font button label reflects the just-applied uniform family');
  await page.keyboard.press('Shift+End'); // extend across "lora mono" -- only "lora" is Lora
  assert(await page.locator('#toolbar-fontfamily-btn').textContent() === 'Font', 'Font button label resets to the default "Font" over a mixed-family selection');

  // --- Autosave: a debounced LocalStorage write plus its one visible
  // affordance, the #save-status indicator (Saving.../Saved). The
  // beforeunload flush path (a closing tab's last few keystrokes) isn't
  // covered here -- triggering a real beforeunload reliably in headless
  // Chromium is its own can of worms -- so this only exercises the
  // debounce settling and the reload-restores-content path it enables. ---
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  // Every prior section's own edits (re)started this same debounce
  // timer; settle it first so the "idle" assertion below isn't racing
  // a save() call this section didn't itself trigger.
  await page.waitForFunction(
    () => document.querySelector('#save-status').textContent === 'Saved',
    { timeout: 4000 }
  );
  assert(await page.locator('#save-status').textContent() === 'Saved', 'save status is "Saved" once any earlier debounce has settled');

  await page.keyboard.type('autosave me');
  assert(await page.locator('#save-status').textContent() === 'Saving…', 'typing immediately shows "Saving…" (the debounce timer just (re)started)');
  await page.waitForFunction(
    () => document.querySelector('#save-status').textContent === 'Saved',
    { timeout: 4000 }
  );
  console.log('ok: save status returned to "Saved" once the debounce timer fired');

  await page.reload({ waitUntil: 'networkidle' });
  await page.waitForTimeout(800);
  state = await docState(page);
  assert(field(state, 'text') === 'autosave me', 'reloading after the debounce settled restored the typed content from LocalStorage, got: ' + JSON.stringify(field(state, 'text')));
  assert(await page.locator('#save-status').textContent() === 'Saved', 'a freshly reloaded document has nothing pending, save status is "Saved"');

  // --- Word/character/page count: a live #wc-count readout next to
  // #save-status (wordcountmodel.go/wordcount.go), switching to the
  // active selection's own counts whenever there is one. ---
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  await refocus();
  await page.keyboard.type('the quick brown fox');
  assert(await page.locator('#wc-count').textContent() === '4 words, 19 characters, 1 pages', 'the whole-document count reflects the just-typed text, got ' + await page.locator('#wc-count').textContent());

  await page.keyboard.press('Control+Shift+ArrowLeft');
  assert(await page.locator('#wc-count').textContent() === 'selection: 1 words, 3 characters', 'selecting just "fox" switches the readout to a selection-only count, got ' + await page.locator('#wc-count').textContent());

  await page.keyboard.press('End');
  assert(await page.locator('#wc-count').textContent() === '4 words, 19 characters, 1 pages', 'collapsing the selection (End) reverts to the whole-document count, got ' + await page.locator('#wc-count').textContent());

  // --- Paragraph spacing: space before a paragraph and first-line
  // indent, both direct-on-selection (toolbar pickers, BlockMeta
  // overrides) and SpaceAfter via a named Style (the Style Editor) --
  // SpaceBefore/SpaceAfter existed as Style fields long before this but
  // were never actually consumed by layout; this proves they now are. ---
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  await page.keyboard.type('first');
  await page.keyboard.press('Enter');
  await page.keyboard.type('second');
  state = await docState(page);
  assert(field(state, 'spaceBefore') === '0', 'no space-before override yet, got spaceBefore=' + field(state, 'spaceBefore'));
  const yBeforeSpacing = parseInt(field(state, 'cursorY'), 10);

  await page.selectOption('#toolbar-spacebefore', '16');
  await refocus();
  state = await docState(page);
  assert(field(state, 'spaceBefore') === '16', 'the Space Before picker set the override on the cursor\'s own block, got spaceBefore=' + field(state, 'spaceBefore'));
  const yAfterSpacing = parseInt(field(state, 'cursorY'), 10);
  assert(yAfterSpacing - yBeforeSpacing === 16, '"second" moved down by exactly its own new space-before value, got delta=' + (yAfterSpacing - yBeforeSpacing));

  await page.selectOption('#toolbar-spacebefore', '0');
  await refocus();
  state = await docState(page);
  assert(field(state, 'spaceBefore') === '0', 'the picker\'s "Space before" placeholder entry cleared the override, got spaceBefore=' + field(state, 'spaceBefore'));
  assert(parseInt(field(state, 'cursorY'), 10) === yBeforeSpacing, 'clearing the override moved "second" back to its original row');

  // First-line indent: a paragraph long enough to wrap onto (at least)
  // a second visual row, comparing each row's own start-of-line X
  // (via Home, which snaps to the *visual* line's own start -- see
  // lineStart/lineEnd's own doc comment) rather than any hand-computed
  // pixel constant.
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  await page.keyboard.type('lorem '.repeat(30));
  state = await docState(page);
  assert(field(state, 'firstLineIndent') === '0', 'no first-line-indent override yet, got firstLineIndent=' + field(state, 'firstLineIndent'));

  await clickCanvas(canvas, 150, 100); // somewhere on the paragraph's own first visual row
  await page.keyboard.press('Home');
  state = await docState(page);
  const [row0X, row0Y] = [parseInt(field(state, 'cursorX'), 10), parseInt(field(state, 'cursorY'), 10)];
  await page.keyboard.press('ArrowDown');
  await page.keyboard.press('Home');
  state = await docState(page);
  const [row1X, row1Y] = [parseInt(field(state, 'cursorX'), 10), parseInt(field(state, 'cursorY'), 10)];
  assert(row1Y > row0Y, 'the repeated-word paragraph actually wrapped onto a second visual row, got row0Y=' + row0Y + ' row1Y=' + row1Y);
  assert(row0X === row1X, 'both visual rows start at the same X with no first-line-indent override, got row0X=' + row0X + ' row1X=' + row1X);

  await page.selectOption('#toolbar-firstlineindent', '24');
  await refocus();
  state = await docState(page);
  assert(field(state, 'firstLineIndent') === '24', 'the First-Line Indent picker set the override, got firstLineIndent=' + field(state, 'firstLineIndent'));

  await clickCanvas(canvas, 150, 100);
  await page.keyboard.press('Home');
  state = await docState(page);
  const row0XIndented = parseInt(field(state, 'cursorX'), 10);
  await page.keyboard.press('ArrowDown');
  await page.keyboard.press('Home');
  state = await docState(page);
  const row1XIndented = parseInt(field(state, 'cursorX'), 10);
  assert(row0XIndented - row0X === 24, 'only the first visual row shifted right by exactly the new first-line-indent, got delta=' + (row0XIndented - row0X));
  assert(row1XIndented === row1X, 'the second visual row is unaffected by first-line-indent, got row1XIndented=' + row1XIndented + ' want ' + row1X);

  // Cleared rather than left at 24 -- clearDoc (used by every section
  // below) only resets Kind/ColumnCount/ImageSrc on the one surviving
  // block (resetBlockIfEmptyDoc), not paragraph-format overrides, so a
  // leftover value here would otherwise silently carry into whatever
  // section runs next.
  await page.selectOption('#toolbar-firstlineindent', '0');
  await refocus();

  // SpaceAfter (a Style field with no BlockMeta override -- Style
  // Editor only, unlike SpaceBefore/FirstLineIndent above) via a fresh
  // named style, applied to "first" and confirmed by "second" (which
  // never itself got any override) moving down by exactly that amount.
  // Navigated entirely by keyboard (ArrowUp/ArrowDown/End), not
  // hand-guessed click coordinates -- a residual BlockMeta override
  // left on block 0 by an earlier section (clearDoc only resets Kind/
  // ColumnCount/ImageSrc, see resetBlockIfEmptyDoc, so paragraph-format
  // overrides on the one surviving block persist across it) can change
  // row heights in ways a fixed pixel guess can't account for, while
  // keyboard navigation is correct regardless.
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  await page.keyboard.type('first');
  await page.keyboard.press('Enter');
  await page.keyboard.type('second');
  state = await docState(page);
  const ySpaceAfterBaseline = parseInt(field(state, 'cursorY'), 10);

  await page.click('#toolbar-styleeditor');
  page.once('dialog', async d => { await d.accept('Spaced Style'); });
  await page.click('#style-editor-new');
  await page.fill('#style-editor-spaceafter', '20');
  await page.click('#style-editor-save');
  await page.click('#style-editor-close');

  await refocus();
  await page.keyboard.press('ArrowUp'); // from the end of "second" into "first"
  await page.selectOption('#toolbar-style', 'Spaced Style');
  await refocus();
  await page.keyboard.press('ArrowDown');
  await page.keyboard.press('End'); // back to the end of "second"
  state = await docState(page);
  assert(field(state, 'blockStyleName') === '', '"second" itself never got the new style (its raw StyleName is still unset), got blockStyleName=' + field(state, 'blockStyleName'));
  const ySpaceAfterApplied = parseInt(field(state, 'cursorY'), 10);
  assert(ySpaceAfterApplied - ySpaceAfterBaseline === 20, '"second" moved down by exactly "first"\'s new SpaceAfter (a Style field, not a BlockMeta override), got delta=' + (ySpaceAfterApplied - ySpaceAfterBaseline));

  // --- Settings panel: theme, autosave interval, default page size
  // (config.go) -- persisted separately from the document itself. ---
  const isDarkThemeActive = async () => await page.evaluate(() => document.body.classList.contains('dark'));
  assert(!(await isDarkThemeActive()), 'the app starts in the light theme, got dark=' + (await isDarkThemeActive()));

  await page.click('#toolbar-settings');
  assert(await page.locator('#settings-theme-dark').isChecked() === false, 'the Dark theme checkbox starts unchecked, matching the light-theme default');
  assert(await page.locator('#settings-autosave-seconds').inputValue() === '1.5', 'the autosave-interval field reflects the 1.5s default, got ' + await page.locator('#settings-autosave-seconds').inputValue());
  assert(await page.locator('#settings-default-pagesize').inputValue() === 'letter', 'the default-page-size field reflects the Letter default');
  assert(await page.locator('#settings-default-bullet').inputValue() === '•', 'the default-bullet-symbol field reflects the • default');

  await page.check('#settings-theme-dark');
  await page.fill('#settings-autosave-seconds', '0.5');
  await page.selectOption('#settings-default-pagesize', 'a4');
  await page.fill('#settings-default-bullet', '-');
  await page.click('#settings-save');
  assert(await isDarkThemeActive(), 'Save applied the dark theme immediately, got dark=' + (await isDarkThemeActive()));

  // The new (shorter) autosave interval takes effect immediately, no
  // reload required: typing now settles back to "Saved" well under the
  // old 1.5s default, comfortably above the new 0.5s one.
  await refocus();
  await page.keyboard.type('x');
  await page.waitForTimeout(900);
  assert(await page.locator('#save-status').textContent() === 'Saved', 'the new 0.5s autosave interval already settled well under the old 1.5s default, got ' + await page.locator('#save-status').textContent());

  // Reopening still shows the just-saved values, not the panel's own
  // stale prior state or the defaults.
  await page.click('#toolbar-settings');
  assert(await page.locator('#settings-theme-dark').isChecked() === true, 'reopening Settings shows the just-saved Dark theme checked');
  assert(await page.locator('#settings-autosave-seconds').inputValue() === '0.5', 'reopening Settings shows the just-saved 0.5s autosave interval');
  assert(await page.locator('#settings-default-pagesize').inputValue() === 'a4', 'reopening Settings shows the just-saved A4 default page size');
  assert(await page.locator('#settings-default-bullet').inputValue() === '-', 'reopening Settings shows the just-saved custom bullet symbol');
  await page.click('#settings-close');
  assert(await page.locator('#settings-panel').isHidden(), 'Close hid the settings panel');

  // Default page size only ever applies to a genuinely *new* document
  // (loadDocument's own doc comment) -- proven here by clearing the
  // document's own LocalStorage key (simulating a first-ever visit,
  // distinct from the settings config key) and reloading. Cleared via
  // an init script, not a plain page.evaluate before reload: reloading
  // fires the app's own beforeunload handler first (task 68's autosave
  // safety net), which unconditionally re-flushes the *current*
  // document right back into that same key -- a plain evaluate()
  // immediately before reload() would just get overwritten by that
  // flush moments later. An init script instead runs on the *new*
  // page, after the old page's beforeunload has already landed but
  // before the new page's own loadDocument reads the key.
  await page.addInitScript(() => localStorage.removeItem('ondesign-editor-doc'));
  await page.reload({ waitUntil: 'networkidle' });
  await page.waitForTimeout(800);
  state = await docState(page);
  assert(field(state, 'pageSize') === 'a4', 'a brand new document (no saved content) picked up the configured A4 default, got pageSize=' + field(state, 'pageSize'));
  assert(await isDarkThemeActive(), 'the dark theme setting also survived the reload, got dark=' + (await isDarkThemeActive()));

  // --- Settings panel: storage backend picker (storagemodel.go/
  // storage.go) -- LocalStorage is the default; switching to
  // IndexedDB actually persists through a real browser IndexedDB
  // database, not just a config flag, and takes effect on the very
  // next autosave with no reload required. ---
  await page.click('#toolbar-settings');
  assert(await page.locator('#settings-storage-backend').inputValue() === 'localstorage', 'the storage backend field starts on LocalStorage, the default');
  assert(await page.locator('#settings-storage-remote-url').inputValue() === '', 'the remote server URL field starts empty');

  await page.selectOption('#settings-storage-backend', 'indexeddb');
  await page.click('#settings-save');

  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  await page.keyboard.type('stored in indexeddb');
  // A real IndexedDB round trip (opening the database for the first
  // time, including its "upgradeneeded" object-store creation) is
  // slower than a synchronous LocalStorage.Set, so poll for "Saved"
  // instead of a fixed sleep the way the debounce-only LocalStorage
  // assertions above can get away with.
  await page.waitForFunction(
    () => document.getElementById('save-status').textContent === 'Saved',
    { timeout: 5000 }
  );

  const idbHasDoc = await page.evaluate(() => new Promise((resolve) => {
    const req = indexedDB.open('ondesign', 1);
    req.onsuccess = () => {
      const tx = req.result.transaction(['documents'], 'readonly');
      const getReq = tx.objectStore('documents').get('default');
      getReq.onsuccess = () => resolve(!!getReq.result && getReq.result.data.includes('stored in indexeddb'));
      getReq.onerror = () => resolve(false);
    };
    req.onerror = () => resolve(false);
  }));
  assert(idbHasDoc, 'the document actually landed in a real IndexedDB database (documents object store), not just LocalStorage');

  await page.reload({ waitUntil: 'networkidle' });
  await page.waitForTimeout(800);
  state = await docState(page);
  assert(field(state, 'text').includes('stored in indexeddb'), 'reloading with IndexedDB as the configured backend restored the typed content from IndexedDB, got: ' + JSON.stringify(field(state, 'text')));

  // Switch back to LocalStorage so the rest of this file (and a human
  // re-running it by hand) sees the LocalStorage-backed document/state
  // every other section assumes.
  await page.click('#toolbar-settings');
  await page.selectOption('#settings-storage-backend', 'localstorage');
  await page.click('#settings-save');
  assert(await page.locator('#settings-storage-backend').inputValue() === 'localstorage', 'storage backend reset back to LocalStorage for cleanliness');

  // Reset back to defaults so a human re-running this file by hand
  // (or a future section appended after this one) starts from the
  // same light/letter/1.5s baseline every other section assumes.
  await page.click('#toolbar-settings');
  await page.uncheck('#settings-theme-dark');
  await page.fill('#settings-autosave-seconds', '1.5');
  await page.selectOption('#settings-default-pagesize', 'letter');
  await page.fill('#settings-default-bullet', '•');
  await page.click('#settings-save');
  assert(!(await isDarkThemeActive()), 'settings reset back to the light theme for cleanliness');

  // --- Plugins: a sandboxed Worker running plain JS, reachable only
  // through the fixed OnDesign.* API (plugin.go) -- proven here both
  // by real API round trips (insertText/findReplace/an invalid-kind
  // error) and by the plugin's own script confirming it has no
  // window/document at all (real Worker isolation, not just
  // convention). ---
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  await page.keyboard.type('start hi hi');

  await page.click('#toolbar-plugins');
  await page.fill('#plugins-source', `
OnDesign.registerCommand('sandboxCheck', 'Check Sandbox');
self.sandboxCheck = async function () {
  OnDesign.log('sandbox: window=' + (typeof window !== 'undefined') + ' document=' + (typeof document !== 'undefined'));
};

OnDesign.registerCommand('greet', 'Insert Greeting');
self.greet = async function () {
  await OnDesign.insertText(' greeting');
};

OnDesign.registerCommand('shout', 'Replace hi with hey');
self.shout = async function () {
  const n = await OnDesign.findReplace('hi', 'hey');
  OnDesign.log('replaced ' + n);
};

OnDesign.registerCommand('badKind', 'Try an invalid format kind');
self.badKind = async function () {
  try {
    await OnDesign.toggleFormat('not-a-real-kind');
  } catch (e) {
    OnDesign.log('caught: ' + e.message);
  }
};
`);
  await page.click('#plugins-load');
  await page.waitForFunction(
    () => document.querySelector('#plugins-log').textContent.includes('plugin loaded'),
    { timeout: 10000 }
  );
  const commandLabels = await page.locator('#plugins-commands button').allTextContents();
  assert(
    JSON.stringify(commandLabels.sort()) === JSON.stringify(['Run: Check Sandbox', 'Run: Insert Greeting', 'Run: Replace hi with hey', 'Run: Try an invalid format kind'].sort()),
    'all four registered commands appeared as Run buttons, got: ' + JSON.stringify(commandLabels)
  );

  await page.click('#plugins-commands button:text-is("Run: Check Sandbox")');
  await page.waitForFunction(
    () => document.querySelector('#plugins-log').textContent.includes('sandbox:'),
    { timeout: 10000 }
  );
  let log = await page.locator('#plugins-log').textContent();
  assert(log.includes('window=false') && log.includes('document=false'), 'the plugin\'s own Worker has no window/document at all (real isolation, not just an unused API), got log: ' + log);

  await page.click('#plugins-commands button:text-is("Run: Insert Greeting")');
  await page.waitForFunction(
    () => { const t = document.querySelector('#doc-state').textContent.match(/^text=([\s\S]*) cursor=/); return t && t[1] === 'start hi hi greeting'; },
    { timeout: 10000 }
  );
  console.log('ok: the "Insert Greeting" plugin command inserted text through the real OnDesign.insertText API round trip');

  await page.click('#plugins-commands button:text-is("Run: Replace hi with hey")');
  await page.waitForFunction(
    () => document.querySelector('#plugins-log').textContent.includes('replaced 2'),
    { timeout: 10000 }
  );
  let state2 = await docState(page);
  assert(field(state2, 'text') === 'start hey hey greeting', 'the plugin\'s findReplace call replaced both "hi" occurrences through the real API round trip, got: ' + JSON.stringify(field(state2, 'text')));

  await page.click('#plugins-commands button:text-is("Run: Try an invalid format kind")');
  await page.waitForFunction(
    () => document.querySelector('#plugins-log').textContent.includes('caught:'),
    { timeout: 10000 }
  );
  log = await page.locator('#plugins-log').textContent();
  assert(log.includes('caught: toggleFormat: unknown kind'), 'an invalid kind argument came back as a rejected Promise (apiError), not a silent no-op or a host-side crash, got log: ' + log);

  await page.click('#plugins-unload');
  assert((await page.locator('#plugins-commands button').count()) === 0, 'Unload cleared every registered command from the panel');

  await page.click('#plugins-close');
  assert(await page.locator('#plugins-panel').isHidden(), 'Close hid the Plugins panel');

  // --- Undo/redo: whole-document snapshots (undomodel.go), coalesced
  // by how close together in time edits land, not by what kind of edit
  // each one is. A fast burst of typing (Playwright's own default,
  // comfortably under the 700ms coalesce window) undoes in one step;
  // a click-driven action (Bold) separated by a deliberate pause
  // starts its own group. No assumption is made about undo/redo being
  // "empty" at the start of this section -- earlier sections' own
  // edits are still real history -- except that redoStack starts
  // empty, since nothing before this section ever calls undo() at all.
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  await refocus();
  assert(await page.locator('#toolbar-redo').isDisabled(), 'Redo starts disabled -- nothing has been undone yet anywhere in this run');

  // A deliberate pause separates clearDoc's own edit from the typing
  // below into two distinct groups, so undoing the typing lands
  // exactly on "" (right after clearDoc), not further back.
  await page.waitForTimeout(900);
  await page.keyboard.type('hello');
  assert(!(await page.locator('#toolbar-undo').isDisabled()), 'Undo is enabled once a real edit has happened');
  state = await docState(page);
  assert(field(state, 'text') === 'hello', 'sanity: typing "hello" landed in the document');

  await page.keyboard.press('Control+z');
  state = await docState(page);
  assert(field(state, 'text') === '', 'undo reverted the whole fast-typed "hello" burst in one step (coalesced), not one character at a time, got: ' + JSON.stringify(field(state, 'text')));
  assert(!(await page.locator('#toolbar-redo').isDisabled()), 'Redo is enabled immediately after an undo');

  await page.keyboard.press('Control+Shift+z');
  state = await docState(page);
  assert(field(state, 'text') === 'hello', 'redo restored "hello", got: ' + JSON.stringify(field(state, 'text')));

  // A deliberate pause past the coalesce window, then a distinct
  // (non-typing) action -- Bold -- starts its own undo group rather
  // than merging with the typing before it. Content starts at the
  // page's 1in margins (96, 96), not the canvas's own top-left corner
  // -- the drag has to land on the text itself (see the very first
  // drag-select test in this file for the same reasoning).
  await page.waitForTimeout(900);
  await page.mouse.move(box.x + 100, box.y + 100);
  await page.mouse.down();
  await page.mouse.move(box.x + 130, box.y + 100);
  await page.mouse.up();
  await page.click('#toolbar-bold');
  await refocus();
  state = await docState(page);
  assert(field(state, 'selBold') === 'true', 'sanity: the drag-selected text is now bold');

  await page.keyboard.press('Control+z');
  state = await docState(page);
  assert(field(state, 'text') === 'hello', 'undoing the Bold toggle left the text itself untouched, got: ' + JSON.stringify(field(state, 'text')));
  assert(field(state, 'selBold') === 'false', 'undo reverted just the Bold toggle, its own separate group from the earlier typing');

  await page.keyboard.press('Control+z');
  state = await docState(page);
  assert(field(state, 'text') === '', 'a second undo reverted the earlier typing group too (back to right after clearDoc), got: ' + JSON.stringify(field(state, 'text')));
  assert(!(await page.locator('#toolbar-redo').isDisabled()), 'Redo is available with two undos\' worth of history to restore');

  // Typing after an undo (rather than redoing) discards the redo
  // history that undo had built up -- the same "a new edit branches
  // away from redo" rule real editors use.
  await page.waitForTimeout(900);
  await page.keyboard.type('fresh');
  assert(await page.locator('#toolbar-redo').isDisabled(), 'typing after an undo discarded the redo history, matching undomodel.go\'s own record() behavior');

  // --- Find & Replace: search-as-you-type highlighting, next/prev
  // navigation (wrapping), replace-one/replace-all, and VSCode-style
  // Match Case/Whole Word/Regex/In Selection icon-toggle buttons
  // (findreplacemodel.go/findreplace.go) -- distinct from the
  // scripting API's own always-case-sensitive whole-document
  // findReplace. ---
  const findToggleActive = async id => await page.locator(id).evaluate(el => el.classList.contains('active'));
  await clickCanvas(canvas, 10, 10);
  box = await canvas.boundingBox();
  await clearDoc(page, box);
  await refocus();
  await page.keyboard.type('foo bar Foo baz');

  await page.keyboard.press('Control+f');
  assert(await page.locator('#find-panel').isVisible(), 'Ctrl+F opened the find panel');
  await page.fill('#find-query', 'foo');
  assert(await page.locator('#find-count').textContent() === '1/2', 'case-insensitive search for "foo" found both occurrences (the lowercase "foo" and the capitalized "Foo"), landed on the first, got ' + await page.locator('#find-count').textContent());

  state = await docState(page);
  assert(field(state, 'sel') === '0-3', 'the first match ("foo" at the very start) is selected, got sel=' + field(state, 'sel'));

  await page.click('#find-next');
  assert(await page.locator('#find-count').textContent() === '2/2', 'Next advanced to the second match, got ' + await page.locator('#find-count').textContent());
  state = await docState(page);
  assert(field(state, 'sel') === '8-11', 'the second match ("Foo" before "baz") is now selected, got sel=' + field(state, 'sel'));

  await page.click('#find-next');
  assert(await page.locator('#find-count').textContent() === '1/2', 'Next wraps back around to the first match after the last, got ' + await page.locator('#find-count').textContent());

  await page.click('#find-prev');
  assert(await page.locator('#find-count').textContent() === '2/2', 'Prev wraps back around to the last match from the first, got ' + await page.locator('#find-count').textContent());

  assert(!(await findToggleActive('#find-match-case')), 'Match Case starts un-pressed');
  await page.click('#find-match-case');
  assert(await findToggleActive('#find-match-case'), 'clicking Match Case shows it pressed');
  assert(await page.locator('#find-count').textContent() === '1/1', 'enabling match-case narrows down to just the lowercase "foo" (excluding "Foo"), got ' + await page.locator('#find-count').textContent());
  await page.click('#find-match-case');
  assert(!(await findToggleActive('#find-match-case')), 'clicking Match Case again un-presses it');

  await page.click('#find-whole-word');
  await page.fill('#find-query', 'ba');
  assert(await page.locator('#find-count').textContent() === '0/0', 'whole-word search for "ba" matches neither "bar" nor "baz", got ' + await page.locator('#find-count').textContent());
  await page.click('#find-whole-word');

  // Alt+C/Alt+W toggle the same two buttons from the query field,
  // VSCode's own keybindings for them.
  await page.focus('#find-query');
  await page.keyboard.press('Alt+C');
  assert(await findToggleActive('#find-match-case'), 'Alt+C toggled Match Case on');
  await page.keyboard.press('Alt+C');
  assert(!(await findToggleActive('#find-match-case')), 'Alt+C toggled Match Case back off');

  // Regex mode: Alt+R toggles it, and turning it on disables (and
  // un-presses) Whole Word, since a pattern expresses its own
  // boundary via \b rather than composing with a separate toggle.
  await page.fill('#find-query', 'ba');
  await page.click('#find-whole-word');
  assert(await findToggleActive('#find-whole-word'), 'Whole Word is pressed before Regex is enabled');
  await page.focus('#find-query');
  await page.keyboard.press('Alt+R');
  assert(await findToggleActive('#find-regex'), 'Alt+R toggled Regex mode on');
  assert(!(await findToggleActive('#find-whole-word')), 'enabling Regex un-pressed Whole Word');
  assert(await page.locator('#find-whole-word').isDisabled(), 'enabling Regex disabled the Whole Word button');

  await page.fill('#find-query', 'ba[rz]');
  assert(await page.locator('#find-count').textContent() === '2/2', 'the regex ba[rz] matched both "bar" and "baz", got ' + await page.locator('#find-count').textContent());

  await page.fill('#find-query', '(unclosed');
  assert(await page.locator('#find-error').textContent() !== '', 'an invalid regex pattern shows a compile error in #find-error');
  assert(await page.locator('#find-count').textContent() === '--', 'an invalid regex pattern shows -- in place of a match count');

  await page.keyboard.press('Alt+R');
  assert(!(await findToggleActive('#find-regex')), 'Alt+R toggled Regex mode back off');
  assert(!(await page.locator('#find-whole-word').isDisabled()), 'disabling Regex re-enabled the Whole Word button');
  assert(await page.locator('#find-error').textContent() === '', 'leaving regex mode cleared the error message');

  // The preceding toggles each moved the document's own cursor
  // (gotoFindCurrent selects whichever match becomes current), so
  // recomputeFindMatches's own "land on the match at/after the
  // cursor" rule could otherwise start this next search anywhere --
  // clicking at the very start of the text pins the cursor back to
  // position 0 first, guaranteeing the upcoming "foo" search lands on
  // the *first* match deterministically.
  await clickCanvas(canvas, 10, 10);
  await page.fill('#find-query', 'foo');

  // Find in Selection: with "Foo baz" selected (positions 8-15 of "foo
  // bar Foo baz"), only the "Foo" inside that selection is in scope --
  // the earlier lowercase "foo" (positions 0-3, outside the selection)
  // is excluded even though it matches the same query. Establishing
  // the selection needs keyboard focus back on the hidden capture
  // input (fill() above left it on #find-query), not the find panel.
  await refocus();
  await page.keyboard.press('Home');
  for (let i = 0; i < 8; i++) await page.keyboard.press('ArrowRight');
  await page.keyboard.press('Shift+End');
  await page.click('#find-scope-selection');
  assert(await findToggleActive('#find-scope-selection'), 'clicking Find in Selection shows it pressed (a selection existed to capture)');
  assert(await page.locator('#find-count').textContent() === '1/1', 'Find in Selection narrowed the search to just the selected range, got ' + await page.locator('#find-count').textContent());
  await page.click('#find-scope-selection');
  assert(!(await findToggleActive('#find-scope-selection')), 'clicking Find in Selection again turns it back off');
  assert(await page.locator('#find-count').textContent() === '1/2', 'turning Find in Selection back off restores the whole-document search, got ' + await page.locator('#find-count').textContent());

  // With no selection, clicking Find in Selection is a no-op -- there
  // is nothing meaningful to scope to. Home (with no Shift) collapses
  // the still-live "Foo baz" selection left over from above.
  await refocus();
  await page.keyboard.press('Home');
  await page.click('#find-scope-selection');
  assert(!(await findToggleActive('#find-scope-selection')), "Find in Selection stays un-pressed with no selection to capture");

  await page.fill('#find-replacement', 'qux');
  await page.click('#find-replace-one');
  state = await docState(page);
  assert(field(state, 'text') === 'qux bar Foo baz', 'Replace replaced only the current (first) match, got: ' + JSON.stringify(field(state, 'text')));
  assert(await page.locator('#find-count').textContent() === '1/1', 'one "foo" match remains after replacing the other, got ' + await page.locator('#find-count').textContent());

  await page.click('#find-replace-all');
  state = await docState(page);
  assert(field(state, 'text') === 'qux bar qux baz', 'Replace All replaced every remaining case-insensitive match, got: ' + JSON.stringify(field(state, 'text')));
  assert(await page.locator('#find-count').textContent() === '0/0', 'no matches remain after Replace All, got ' + await page.locator('#find-count').textContent());

  await page.focus('#find-query');
  await page.keyboard.press('Escape');
  assert(await page.locator('#find-panel').isHidden(), 'Escape (with the find query focused) closed the panel');

  // Resource-load failures (a 404'd favicon, the Google Fonts link
  // unreachable in a sandboxed test environment) are not application
  // errors -- the app is built to degrade to fallback fonts. Real app
  // failures surface as pageerror/console.error with their own text.
  const realErrors = errors.filter(e => !e.includes('Failed to load resource'));
  if (realErrors.length) {
    console.error('console/page errors encountered:', realErrors);
    process.exitCode = 1;
  } else {
    console.log('\nALL CHECKS PASSED');
  }
  await browser.close();
})().catch(e => { console.error(e); process.exit(1); });
