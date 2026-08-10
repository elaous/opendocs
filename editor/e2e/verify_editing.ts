// verify_editing.ts drives the OnDesign editor through a real headless
// Chromium (via Playwright) and asserts on #doc-state -- the
// core editing/formatting slice of what was once one ~2000-line
// verify.js: regression basics, Markdown shortcuts, multi-cursor,
// character formatting (shortcuts, toolbar, color/highlight, case
// transforms), named styles + the style editor, paragraph formatting
// (line spacing/indent/alignment/right-indent), nested bullet lists +
// the Bullet List Editor, the special-character picker, Insert Link +
// its hover preview, and typography (font size/family). Run via
// editor_test.go (`go test`), which starts the HTTP server and passes
// its port in PORT; see that file for how this gets invoked, skipped
// when bun/playwright/chromium aren't available, and run in parallel
// with its sibling verify_layout.ts/verify_toolbar_state.ts files.
import {
  assert, docState, field, clearDoc, clickCanvas, pickFont, resetScroll,
  hasActiveClass, refocus, launchEditor, report,
} from './testkit';

const port = process.env.PORT!;
const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM || '/opt/pw-browsers/chromium';

(async () => {
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');
  let box = (await canvas.boundingBox())!;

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

  // --- Markdown shortcut: formula (task #99) ---
  await clearDoc(page, box);
  await page.keyboard.type('$$ ');
  await page.keyboard.type('E = mc^2');
  state = await docState(page);
  assert(field(state, 'text') === 'E = mc^2', '"$$ " consumed itself, got: ' + JSON.stringify(field(state, 'text')));
  assert(field(state, 'blocks') === 'formula', '"$$ " converted the block to a formula, got blocks=' + field(state, 'blocks'));

  // --- Insert Formula toolbar button converts the current (non-empty)
  // line in place, with no split and no trailing paragraph added. ---
  await clearDoc(page, box);
  await page.keyboard.type('x + y = z');
  await page.click('#toolbar-insert-formula');
  state = await docState(page);
  assert(field(state, 'blocks') === 'formula', 'the Insert Formula button should convert the current line, got blocks=' + field(state, 'blocks'));
  assert(field(state, 'text') === 'x + y = z', 'the Insert Formula button should leave the line\'s own text untouched, got: ' + JSON.stringify(field(state, 'text')));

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
  const longLines: string[] = [];
  for (let i = 0; i < 60; i++) longLines.push('line number ' + i);
  await page.keyboard.type(longLines.join('\n'));
  state = await docState(page);
  const scrollAfterTyping = parseInt(field(state, 'scrollY')!, 10);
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
  assert(field(state, 'cursors')!.split(',').length === 1, 'plain click leaves a single cursor, got cursors=' + field(state, 'cursors'));

  await page.keyboard.down('Alt');
  await page.mouse.click(box.x + 140, box.y + 10); // ~5 characters in from the 96px left margin
  await page.keyboard.up('Alt');
  state = await docState(page);
  assert(field(state, 'cursors')!.split(',').length === 2, 'Alt+Click added a second cursor, got cursors=' + field(state, 'cursors'));

  let lenBefore = field(state, 'text')!.length;
  await page.keyboard.type('X');
  state = await docState(page);
  let text = field(state, 'text')!;
  assert(text.length === lenBefore + 2, 'typing "X" inserted at both cursors, got: ' + JSON.stringify(text));
  assert((text.match(/X/g) || []).length === 2, 'exactly two X characters were inserted, got: ' + JSON.stringify(text));
  assert(field(state, 'blocks') === 'paragraph', 'multi-cursor typing on plain text stays a single paragraph block, got blocks=' + field(state, 'blocks'));

  await page.keyboard.press('Escape');
  state = await docState(page);
  assert(field(state, 'cursors')!.split(',').length === 1, 'Escape collapsed back to a single cursor, got cursors=' + field(state, 'cursors'));

  lenBefore = field(state, 'text')!.length;
  await page.keyboard.type('Y');
  state = await docState(page);
  text = field(state, 'text')!;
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
  await page.keyboard.press('Control+,');
  state = await docState(page);
  assert(field(state, 'selSubscript') === 'true', 'Ctrl+, toggled Subscript, got selSubscript=' + field(state, 'selSubscript'));
  assert(field(state, 'selSuperscript') === 'false', 'turning Subscript on cleared the pre-existing Superscript, got selSuperscript=' + field(state, 'selSuperscript'));

  // --- Task #163's own second half: `x^2^`/`x_2_` Markdown typing
  // triggers for Superscript/Subscript (Pandoc's own closing-delimiter
  // convention), firing the instant the second matching delimiter is
  // typed and consuming both. ---
  await clearDoc(page, box);
  await page.keyboard.type('x^2^');
  state = await docState(page);
  assert(field(state, 'text') === 'x2', `both carets should be consumed, got text=${JSON.stringify(field(state, 'text'))}`);
  await page.keyboard.press('Shift+ArrowLeft'); // select the just-converted "2"
  state = await docState(page);
  assert(field(state, 'selSuperscript') === 'true', 'the "2" between the carets should be Superscript, got selSuperscript=' + field(state, 'selSuperscript'));

  await clearDoc(page, box);
  await page.keyboard.type('CO_2_');
  state = await docState(page);
  assert(field(state, 'text') === 'CO2', `both underscores should be consumed, got text=${JSON.stringify(field(state, 'text'))}`);
  await page.keyboard.press('Shift+ArrowLeft'); // select the just-converted "2"
  state = await docState(page);
  assert(field(state, 'selSubscript') === 'true', 'the "2" between the underscores should be Subscript, got selSubscript=' + field(state, 'selSubscript'));

  // A multi-character span (Avogadro's number) converts as a whole,
  // not just the character right before the closing caret.
  await clearDoc(page, box);
  await page.keyboard.type('10^23^');
  state = await docState(page);
  assert(field(state, 'text') === '1023', `got text=${JSON.stringify(field(state, 'text'))}`);
  await page.keyboard.press('Shift+ArrowLeft');
  await page.keyboard.press('Shift+ArrowLeft'); // select "23"
  state = await docState(page);
  assert(field(state, 'selSuperscript') === 'true', 'the whole "23" span should be Superscript, got selSuperscript=' + field(state, 'selSuperscript'));

  // With no opening delimiter yet, typing a lone caret is left alone.
  await clearDoc(page, box);
  await page.keyboard.type('x^y');
  state = await docState(page);
  assert(field(state, 'text') === 'x^y', `a single caret should not trigger anything, got text=${JSON.stringify(field(state, 'text'))}`);

  // --- Task #162's own link half: "[label](url)" converts the moment
  // the closing ')' is typed, dropping the brackets/parens/url text
  // and leaving just the label carrying the Link character style. ---
  await clearDoc(page, box);
  await page.keyboard.type('see [gojiberry](https://example.com) for more');
  state = await docState(page);
  assert(field(state, 'text') === 'see gojiberry for more', `brackets/parens/url should be consumed, got text=${JSON.stringify(field(state, 'text'))}`);
  await page.keyboard.press('Home');
  await page.keyboard.press('ArrowRight');
  await page.keyboard.press('ArrowRight');
  await page.keyboard.press('ArrowRight');
  await page.keyboard.press('ArrowRight');
  await page.keyboard.press('Shift+ArrowRight');
  await page.keyboard.press('Shift+ArrowRight');
  await page.keyboard.press('Shift+ArrowRight');
  await page.keyboard.press('Shift+ArrowRight');
  await page.keyboard.press('Shift+ArrowRight');
  await page.keyboard.press('Shift+ArrowRight');
  await page.keyboard.press('Shift+ArrowRight');
  await page.keyboard.press('Shift+ArrowRight');
  await page.keyboard.press('Shift+ArrowRight');
  state = await docState(page);
  assert(field(state, 'selStyleName') === 'Link', 'the converted "gojiberry" label should carry the Link style, got selStyleName=' + field(state, 'selStyleName'));
  assert(field(state, 'selHref') === 'https://example.com', 'the converted label should carry the typed href, got selHref=' + field(state, 'selHref'));

  // A destination that doesn't look like a URL leaves the typed text alone.
  await clearDoc(page, box);
  await page.keyboard.type('[label](not a url)');
  state = await docState(page);
  assert(field(state, 'text') === '[label](not a url)', `a non-URL destination should not trigger anything, got text=${JSON.stringify(field(state, 'text'))}`);

  // --- Task #162's own table half: a separator row ("|---|---|")
  // completed at the document's very end converts it, and the header
  // row above it, into a real table -- see TryTableShortcut's own
  // doc comment (model/blocks.go). ---
  await clearDoc(page, box);
  await page.keyboard.type('| Name | Age |');
  await page.keyboard.press('Enter');
  await page.keyboard.type('|---|---|');
  await page.keyboard.press('Enter');
  state = await docState(page);
  assert(field(state, 'text') === 'Name\nAge\n', `pipe/dash syntax should be dropped and each header cell's own text kept, got text=${JSON.stringify(field(state, 'text'))}`);
  assert(field(state, 'blocks') === 'tableCell,tableCell,paragraph', 'the header row should become 2 table cells plus a trailing paragraph, got blocks=' + field(state, 'blocks'));

  // --- Convert selection to multi-cursor (task #155): VSCode's own
  // Shift+Alt+I "Add Cursors to Line Ends", one collapsed cursor per
  // logical line the selection spans, landed at each line's own end. ---
  await clearDoc(page, box);
  await page.keyboard.type('aa');
  await page.keyboard.press('Enter');
  await page.keyboard.type('bb');
  await page.keyboard.press('Enter');
  await page.keyboard.type('cc');
  // This app's own Home moves to the *current row's* own start, not the
  // document's (there's no separate Ctrl+Home "go to document start"
  // binding) -- so reaching position 0 from the end of "cc" is ArrowUp
  // twice (onto "aa"'s own row) then Home.
  await page.keyboard.press('ArrowUp');
  await page.keyboard.press('ArrowUp');
  await page.keyboard.press('Home');
  // Selects "aa\nbb\n" (through "bb"'s own trailing newline) -- none of
  // "cc" is selected, so it should get no cursor of its own.
  for (let i = 0; i < 6; i++) await page.keyboard.press('Shift+ArrowRight');
  state = await docState(page);
  assert(field(state, 'sel') === '0-6', 'selected through "bb"\'s own trailing newline, got sel=' + field(state, 'sel'));

  await page.keyboard.press('Shift+Alt+I');
  state = await docState(page);
  assert(field(state, 'cursors') === '2-2,5-5', 'Shift+Alt+I placed one collapsed cursor at the end of "aa" (2) and "bb" (5), not "cc", got cursors=' + field(state, 'cursors'));

  // Typing now fans out to both cursors at once, each at its own
  // line's own end -- the actual point of the feature.
  await page.keyboard.type(';');
  state = await docState(page);
  assert(field(state, 'text') === 'aa;\nbb;\ncc', 'typing after Shift+Alt+I appended to both line ends at once, got: ' + JSON.stringify(field(state, 'text')));

  // A single-line selection collapses to one cursor at its own end,
  // not a no-op.
  await clearDoc(page, box);
  await page.keyboard.type('hello world');
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // selects "hello"
  await page.keyboard.press('Shift+Alt+I');
  state = await docState(page);
  assert(field(state, 'cursors') === '11-11', 'a single-line selection collapses to one cursor at the line\'s own end, got cursors=' + field(state, 'cursors'));

  // No selection at all is a no-op.
  await page.keyboard.press('Home');
  state = await docState(page);
  const cursorsBefore = field(state, 'cursors');
  await page.keyboard.press('Shift+Alt+I');
  state = await docState(page);
  assert(field(state, 'cursors') === cursorsBefore, 'Shift+Alt+I with no selection is a no-op, got cursors=' + field(state, 'cursors') + ' want ' + cursorsBefore);

  // --- Select All Occurrences / Add Selection to Next Occurrence
  // (task #156): VSCode's own Ctrl+D / Ctrl+Alt+L (Ctrl+Shift+L in
  // VSCode itself, already this app's own Lowercase shortcut here). ---
  await clearDoc(page, box);
  await page.keyboard.type('cat dog cat bird cat');
  await page.keyboard.press('Home');
  for (let i = 0; i < 3; i++) await page.keyboard.press('Shift+ArrowRight'); // selects the first "cat"
  state = await docState(page);
  assert(field(state, 'sel') === '0-3', 'selected the first "cat", got sel=' + field(state, 'sel'));

  await page.keyboard.press('Control+d');
  state = await docState(page);
  assert(field(state, 'cursors') === '0-3,8-11', 'Ctrl+D added the next "cat" as a second cursor, got cursors=' + field(state, 'cursors'));
  await page.keyboard.press('Control+d');
  state = await docState(page);
  assert(field(state, 'cursors') === '0-3,8-11,17-20', 'a second Ctrl+D added the third "cat" too, got cursors=' + field(state, 'cursors'));
  await page.keyboard.press('Control+d');
  state = await docState(page);
  assert(field(state, 'cursors') === '0-3,8-11,17-20', 'a third Ctrl+D is a no-op once every "cat" is already selected, got cursors=' + field(state, 'cursors'));

  // Typing now fans out to all three cursors at once.
  await page.keyboard.type('COW');
  state = await docState(page);
  assert(field(state, 'text') === 'COW dog COW bird COW', 'typing after Ctrl+D replaced all three selected "cat"s at once, got: ' + JSON.stringify(field(state, 'text')));

  // Ctrl+Alt+L selects every occurrence in one shot, not incrementally.
  await clearDoc(page, box);
  await page.keyboard.type('cat dog cat bird cat');
  await page.keyboard.press('Home');
  for (let i = 0; i < 3; i++) await page.keyboard.press('Shift+ArrowRight');
  await page.keyboard.press('Control+Alt+L');
  state = await docState(page);
  assert(field(state, 'cursors') === '0-3,8-11,17-20', 'Ctrl+Alt+L selected every "cat" in the document at once, got cursors=' + field(state, 'cursors'));

  // With no selection, both bootstrap from the word under the cursor
  // rather than being a no-op.
  await clearDoc(page, box);
  await page.keyboard.type('cat dog cat');
  await page.keyboard.press('Home');
  await page.keyboard.press('ArrowRight'); // cursor inside the first "cat", nothing selected
  await page.keyboard.press('Control+Alt+L');
  state = await docState(page);
  assert(field(state, 'cursors') === '0-3,8-11', 'Ctrl+Alt+L with no selection bootstraps from the word under the cursor, got cursors=' + field(state, 'cursors'));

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
  await page.click('#toolbar-subscript');
  state = await docState(page);
  assert(field(state, 'selSubscript') === 'true', 'toolbar Subscript button toggled it on, got selSubscript=' + field(state, 'selSubscript'));
  assert(field(state, 'selSuperscript') === 'false', 'toolbar Subscript button cleared the pre-existing Superscript, got selSuperscript=' + field(state, 'selSuperscript'));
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
  await page.$eval('#toolbar-color', el => { (el as HTMLInputElement).value = '#ff0000'; el.dispatchEvent(new Event('change')); });
  state = await docState(page);
  assert(field(state, 'selColor') === '#ff0000', 'the text color picker set #ff0000 on the selection, got selColor=' + field(state, 'selColor'));
  await page.$eval('#toolbar-highlight', el => { (el as HTMLInputElement).value = '#fff59d'; el.dispatchEvent(new Event('change')); });
  state = await docState(page);
  assert(field(state, 'selHighlight') === '#fff59d', 'the highlight picker set #fff59d on the selection, got selHighlight=' + field(state, 'selHighlight'));
  await page.click('#toolbar-color-clear');
  state = await docState(page);
  assert(field(state, 'selColor') === '', 'the text color Clear button cleared the override, got selColor=' + field(state, 'selColor'));
  await page.click('#toolbar-highlight-clear');
  state = await docState(page);
  assert(field(state, 'selHighlight') === '', 'the highlight Clear button cleared the override, got selHighlight=' + field(state, 'selHighlight'));

  // --- Clear Formatting (task #111): stacks several direct overrides
  // on the selection, then confirms one toolbar click (and separately
  // the Ctrl+\ shortcut) resets all of them at once. ---
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('clear me');
  await page.keyboard.press('Control+a');
  await page.click('#toolbar-bold');
  await page.click('#toolbar-italic');
  await page.$eval('#toolbar-color', el => { (el as HTMLInputElement).value = '#ff0000'; el.dispatchEvent(new Event('change')); });
  await page.$eval('#toolbar-highlight', el => { (el as HTMLInputElement).value = '#fff59d'; el.dispatchEvent(new Event('change')); });
  state = await docState(page);
  assert(
    field(state, 'selBold') === 'true' && field(state, 'selItalic') === 'true' && field(state, 'selColor') === '#ff0000' && field(state, 'selHighlight') === '#fff59d',
    'the selection carries every override Clear Formatting is about to remove, got: ' + JSON.stringify(state),
  );
  await page.click('#toolbar-clearformat');
  state = await docState(page);
  assert(
    field(state, 'selBold') === 'false' && field(state, 'selItalic') === 'false' && field(state, 'selColor') === '' && field(state, 'selHighlight') === '',
    'the toolbar Clear Formatting button reset Bold/Italic/Color/Highlight, got: ' + JSON.stringify(state),
  );

  // Same, via the Ctrl+\ shortcut instead of the toolbar button.
  // refocus (not a mouse click) restores focus to the hidden input
  // the toolbar click stole it from, without collapsing the Ctrl+A
  // selection the way a canvas click would.
  await page.mouse.click(box.x + 10, box.y + 10);
  await page.keyboard.press('Control+a');
  await page.click('#toolbar-bold');
  await refocus(page);
  state = await docState(page);
  assert(field(state, 'selBold') === 'true', 'Bold re-applied ahead of the keyboard-shortcut check, got selBold=' + field(state, 'selBold'));
  await page.keyboard.press('Control+\\');
  state = await docState(page);
  assert(field(state, 'selBold') === 'false', 'Ctrl+\\ (Clear Formatting) reset Bold too, got selBold=' + field(state, 'selBold'));

  // --- Copy Formatting (task #154): click a selection's own Bold to
  // give it something to copy, arm the toolbar's Copy Formatting
  // button, then drag-select a *different*, still-plain region --
  // that mouseup is what actually paints it (copyformat.go's own
  // applyCopyFormatIfArmed, hooked from main.gox's OnMouseUp). ---
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('source ' + 'x'.repeat(40));
  await page.mouse.move(box.x + 100, box.y + 100);
  await page.mouse.down();
  await page.mouse.move(box.x + 150, box.y + 100); // roughly "source"
  await page.mouse.up();
  await page.click('#toolbar-bold');
  state = await docState(page);
  assert(field(state, 'selBold') === 'true', 'Bold applied to the copy-source selection, got selBold=' + field(state, 'selBold'));

  await page.click('#toolbar-copyformat');
  assert(await hasActiveClass(page, '#toolbar-copyformat'), 'Copy Formatting should show active once armed');

  await page.mouse.move(box.x + 300, box.y + 100);
  await page.mouse.down();
  await page.mouse.move(box.x + 330, box.y + 100); // a plain stretch of "x"s, nowhere near "source"
  await page.mouse.up();
  state = await docState(page);
  assert(field(state, 'selBold') === 'true', 'the drag-selected target picked up the copied Bold formatting, got selBold=' + field(state, 'selBold'));
  assert(!(await hasActiveClass(page, '#toolbar-copyformat')), 'Copy Formatting should disarm itself (one-shot) right after painting');

  // The original copy-source selection is untouched by any of this.
  await page.mouse.move(box.x + 100, box.y + 100);
  await page.mouse.down();
  await page.mouse.move(box.x + 150, box.y + 100);
  await page.mouse.up();
  state = await docState(page);
  assert(field(state, 'selBold') === 'true', 'the original copy-source selection should still be bold, got selBold=' + field(state, 'selBold'));

  // Escape cancels an armed-but-not-yet-painted Copy Formatting.
  await page.click('#toolbar-copyformat');
  assert(await hasActiveClass(page, '#toolbar-copyformat'), 'Copy Formatting armed again ahead of the Escape check');
  await refocus(page); // the toolbar click stole focus from the hidden input Escape/OnKeyDown listens on
  await page.keyboard.press('Escape');
  assert(!(await hasActiveClass(page, '#toolbar-copyformat')), 'Escape should disarm Copy Formatting');

  // Clicking the toolbar button again while already armed cancels it
  // too (a toggle), with no drag needed.
  await page.click('#toolbar-copyformat');
  assert(await hasActiveClass(page, '#toolbar-copyformat'), 'Copy Formatting armed a third time ahead of the click-to-cancel check');
  await page.click('#toolbar-copyformat');
  assert(!(await hasActiveClass(page, '#toolbar-copyformat')), 'clicking Copy Formatting again while armed should cancel it');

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
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('hi');
  await page.keyboard.press('Home');
  state = await docState(page);
  assert(field(state, 'alignment') === 'left', 'a paragraph starts left-aligned, got alignment=' + field(state, 'alignment'));
  assert(await hasActiveClass(page, '#toolbar-align-left'), 'the Align Left button shows pressed by default');
  const leftX = parseInt(field(state, 'cursorX')!, 10);

  await page.click('#toolbar-align-center');
  state = await docState(page);
  assert(field(state, 'alignment') === 'center', 'toolbar Align Center set the block alignment, got alignment=' + field(state, 'alignment'));
  assert(await hasActiveClass(page, '#toolbar-align-center'), 'the Align Center button shows pressed');
  assert(!(await hasActiveClass(page, '#toolbar-align-left')), 'the Align Left button un-presses once a different alignment is set');
  const centerX = parseInt(field(state, 'cursorX')!, 10);
  assert(centerX > leftX, 'centering a short line shifted its first character right, got cursorX=' + centerX + ' (was ' + leftX + ' left-aligned)');

  await page.click('#toolbar-align-right');
  state = await docState(page);
  assert(field(state, 'alignment') === 'right', 'toolbar Align Right set the block alignment, got alignment=' + field(state, 'alignment'));
  assert(await hasActiveClass(page, '#toolbar-align-right'), 'the Align Right button shows pressed');
  const rightX = parseInt(field(state, 'cursorX')!, 10);
  assert(rightX > centerX, 'right-aligning shifted the line further right than centering did, got cursorX=' + rightX + ' (was ' + centerX + ' centered)');

  await page.click('#toolbar-align-left');
  state = await docState(page);
  assert(field(state, 'alignment') === 'left', 'toolbar Align Left restored left alignment, got alignment=' + field(state, 'alignment'));
  assert(parseInt(field(state, 'cursorX')!, 10) === leftX, 'switching back to left alignment restored the original position');

  await page.click('#toolbar-align-justify');
  state = await docState(page);
  assert(field(state, 'alignment') === 'justify', 'toolbar Align Justify set the block alignment, got alignment=' + field(state, 'alignment'));
  assert(await hasActiveClass(page, '#toolbar-align-justify'), 'the Align Justify button shows pressed');
  assert(parseInt(field(state, 'cursorX')!, 10) === leftX, "a paragraph's own only (and so last) row stays unstretched under justify, got cursorX=" + field(state, 'cursorX'));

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
  const rightAlignedX = parseInt(field(state, 'cursorX')!, 10);
  await page.click('#toolbar-indentright-increase');
  state = await docState(page);
  assert(parseInt(field(state, 'cursorX')!, 10) === rightAlignedX - 20, 'increasing the right indent narrowed a right-aligned row\'s own available width by the same 20px step, got cursorX=' + field(state, 'cursorX') + ' (was ' + rightAlignedX + ')');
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
  const bulletLevel0X = parseInt(field(state, 'cursorX')!, 10);

  await page.keyboard.press('Tab');
  state = await docState(page);
  assert(field(state, 'bulletLevel') === '1', 'Tab nested the bullet item one level deeper, got bulletLevel=' + field(state, 'bulletLevel'));
  assert(parseInt(field(state, 'cursorX')!, 10) === bulletLevel0X + 20, 'nesting one level deeper shifted the text start right by the per-level 20px step, got cursorX=' + field(state, 'cursorX') + ' (was ' + bulletLevel0X + ')');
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

  // --- Add Anchor (task: link/anchor preview) is the only way to
  // create an in-document link target: select a word, use the context
  // menu, and it becomes pickable from the Insert Link dialog's own
  // anchor dropdown (replaces an earlier heading-based picker). ---
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('some target text here');
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('ArrowRight'); // "some "
  for (let i = 0; i < 6; i++) await page.keyboard.press('Shift+ArrowRight'); // selects "target"
  state = await docState(page);
  const anchorX = box.x + parseInt(field(state, 'cursorX')!, 10);
  const anchorY = box.y + parseInt(field(state, 'cursorY')!, 10) + 5;
  await canvas.click({ position: { x: anchorX - box.x, y: anchorY - box.y }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  let ctxItems = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(ctxItems.some(i => i.includes('Add Anchor')), `expected "Add Anchor" on a right-click with a real selection, got ${JSON.stringify(ctxItems)}`);
  await page.locator('.canvas-contextmenu button', { hasText: 'Add Anchor' }).click();
  await page.waitForTimeout(150);

  await page.click('#toolbar-link');
  const anchorOptions = await page.locator('#link-anchor option').allTextContents();
  assert(anchorOptions.length === 2 && anchorOptions[1] === 'target', `expected the anchor picker to list the placeholder plus the new "target" anchor, got ${JSON.stringify(anchorOptions)}`);
  await page.selectOption('#link-anchor', { label: 'target' });
  const hrefAfterPick = await page.locator('#link-href').inputValue();
  assert(hrefAfterPick.startsWith('anchor:'), 'choosing an anchor filled the href field with an internal anchor href, got ' + hrefAfterPick);
  await page.click('#link-cancel');
  assert(await page.locator('#link-panel').isHidden(), 'Cancel closed the dialog without inserting anything');

  // --- Insert Link opens positioned near the current selection (like
  // Add Comment), not at .find-panel's own centered default. ---
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('ArrowRight'); // "some "
  for (let i = 0; i < 6; i++) await page.keyboard.press('Shift+ArrowRight'); // re-select "target"
  await page.click('#toolbar-link');
  const linkPanelBox = (await page.locator('#link-panel').boundingBox())!;
  const viewport = page.viewportSize()!;
  assert(!(Math.abs(linkPanelBox.x + linkPanelBox.width / 2 - viewport.width / 2) < 5 && Math.abs(linkPanelBox.y + linkPanelBox.height / 2 - viewport.height / 2) < 5),
    'Insert Link should open anchored near the selection, not centered on the viewport like Find/Table/Footnote');
  await page.click('#link-cancel');

  // --- Link preview on hover: a small tooltip shows a link's own href
  // for an external link, or the anchored text itself for an internal
  // one -- and, since the preview is now a real click target (task:
  // link/anchor preview), clicking it opens the href in a new tab or
  // scrolls to the anchor. Own clean document. ---
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('before hoverLabel after');
  await page.keyboard.press('Home');
  for (let i = 0; i < 7; i++) await page.keyboard.press('ArrowRight'); // collapse right before "hoverLabel"
  for (let i = 0; i < 10; i++) await page.keyboard.press('Shift+ArrowRight'); // selects "hoverLabel"
  await page.click('#toolbar-link');
  await page.fill('#link-href', 'https://example.com/hover');
  await page.click('#link-insert');
  box = (await canvas.boundingBox())!;
  await page.keyboard.press('Home');
  for (let i = 0; i < 10; i++) await page.keyboard.press('ArrowRight'); // lands inside "hoverLabel"
  state = await docState(page);
  const hoverX = box.x + parseInt(field(state, 'cursorX')!, 10);
  const hoverY = box.y + parseInt(field(state, 'cursorY')!, 10) + 5;
  await page.mouse.move(hoverX, hoverY);
  assert(await page.locator('#link-preview').isVisible(), 'hovering over the link shows the preview tooltip');
  assert((await page.locator('#link-preview').textContent()) === 'https://example.com/hover', 'the tooltip shows the link\'s own href, got ' + await page.locator('#link-preview').textContent());

  await page.evaluate(() => {
    (window as unknown as { __openedURL: string | null }).__openedURL = null;
    window.open = (url?: string | URL) => {
      (window as unknown as { __openedURL: string | null }).__openedURL = String(url);
      return null;
    };
  });
  await page.locator('#link-preview').click();
  await page.waitForTimeout(150);
  const openedURL = await page.evaluate(() => (window as unknown as { __openedURL: string | null }).__openedURL);
  assert(openedURL === 'https://example.com/hover', `clicking the preview should open its own href in a new tab, got ${openedURL}`);
  assert(await page.locator('#link-preview').isHidden(), 'clicking the preview hides it immediately');

  await page.mouse.move(box.x + box.width - 5, box.y + box.height - 5); // far corner, off any link
  await page.waitForTimeout(400); // the preview now hides after a short debounce, not immediately -- see hideLinkPreview's own doc comment
  assert(await page.locator('#link-preview').isHidden(), 'moving off the link hides the preview tooltip');

  // --- An internal (anchor:) link's own preview shows the anchored
  // text itself, and clicking it scrolls/jumps the canvas to that
  // text rather than opening a new tab (task's own explicit ask: "an
  // anchor should scroll the page to the text with the anchor"). ---
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('the target phrase itself, referenced later');
  await page.keyboard.press('Home');
  for (let i = 0; i < 4; i++) await page.keyboard.press('ArrowRight');
  for (let i = 0; i < 6; i++) await page.keyboard.press('Shift+ArrowRight'); // "target"
  state = await docState(page);
  const tAnchorX = box.x + parseInt(field(state, 'cursorX')!, 10);
  const tAnchorY = box.y + parseInt(field(state, 'cursorY')!, 10) + 5;
  await canvas.click({ position: { x: tAnchorX - box.x, y: tAnchorY - box.y }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await page.locator('.canvas-contextmenu button', { hasText: 'Add Anchor' }).click();
  await page.waitForTimeout(150);
  await refocus(page); // clicking the context-menu's own button stole focus from #editor-hidden-input

  await page.keyboard.press('End');
  await page.keyboard.type(' see here');
  await page.keyboard.press('Home');
  await page.keyboard.press('End');
  for (let i = 0; i < 4; i++) await page.keyboard.press('Shift+ArrowLeft'); // selects "here" (backwards from the very end)
  await page.click('#toolbar-link');
  await page.selectOption('#link-anchor', { label: 'target' });
  await page.click('#link-insert');
  await page.waitForTimeout(150);

  state = await docState(page);
  const cursorBeforeJump = field(state, 'cursor');
  await page.keyboard.press('Home');
  await page.keyboard.press('End');
  for (let i = 0; i < 2; i++) await page.keyboard.press('ArrowLeft'); // solidly inside "here", not at its own start edge (LinkAt checks the character *before* idx)
  state = await docState(page);
  const hereX = box.x + parseInt(field(state, 'cursorX')!, 10);
  const hereY = box.y + parseInt(field(state, 'cursorY')!, 10) + 5;
  await page.mouse.move(hereX, hereY);
  assert(await page.locator('#link-preview').isVisible(), 'hovering over the internal link shows the preview tooltip');
  assert((await page.locator('#link-preview').textContent()) === 'target', `expected the internal link's own preview to show the anchored text "target", got ${JSON.stringify(await page.locator('#link-preview').textContent())}`);
  assert(await page.locator('#link-preview').evaluate(el => el.classList.contains('link-preview-internal')), 'expected the internal link\'s own preview to carry the link-preview-internal class');

  await page.locator('#link-preview').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'cursor') !== cursorBeforeJump, `expected clicking the internal preview to move the cursor to the anchor, cursor stayed at ${cursorBeforeJump}`);
  assert(field(state, 'sel') === field(state, 'cursor') + '-' + field(state, 'cursor'), 'expected the cursor to collapse (not select) at the anchor\'s own start');

  // Links render blue (task's own "should be blue like Google Docs")
  // -- the canvas-rendered color itself isn't practically readable
  // back via a real pointer/DOM assertion here (a getImageData pixel
  // scan just picks up the blinking text caret at any point precise
  // enough to target one specific glyph, not the glyph's own ink), so
  // this is instead covered where it can actually be verified
  // deterministically: model.TestEffectiveStyleCascadesLinkColorOntoBlockStyle
  // (styles_test.go) proves EffectiveStyle resolves a Link-styled
  // character's color to "#1a73e8", which redrawImpl/render_document.go
  // both already consume as a fallback layer below any explicit
  // charFormat.Color override -- see their own doc comments.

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
  // .font-picker-item alone also matches the list's own trailing
  // "More…" entry (font-picker-item font-picker-more, task: font
  // repository manager) -- unconditional and never filtered out by
  // query, see appendFontPickerMoreItem's own doc comment -- so this
  // excludes it to count only the actual, query-matched font entries.
  let visibleItems = await page.locator('#font-picker-list .font-picker-item:not(.font-picker-more)').count();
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


  // --- Multi-click selection (task: MultiClick): double-click selects
  // the word under the pointer, triple-click selects the whole
  // sentence up to (and including) its terminator. evt.Detail (the
  // DOM's own native click count) drives this -- see main.gox's
  // OnMouseDown and model's WordRangeAt/SentenceRangeAt. Clicks land
  // via cursorX/cursorY (read back after placing the caret with
  // Home+ArrowRight) rather than a hand-guessed pixel offset, the same
  // pattern verify_comments.ts/verify_canvascontextmenu.ts already use
  // for a click that has to land on a specific character.
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await page.keyboard.type('hello world. Second sentence.');
  await page.keyboard.press('Home');
  for (let i = 0; i < 6; i++) await page.keyboard.press('ArrowRight'); // caret just before "world"
  state = await docState(page);
  const wordX = parseFloat(field(state, 'cursorX')!);
  const wordY = parseFloat(field(state, 'cursorY')!);

  await canvas.click({ position: { x: wordX, y: wordY }, clickCount: 2 });
  state = await docState(page);
  assert(field(state, 'sel') === '6-11', `double-click should select "world" (6-11), got sel=${field(state, 'sel')}`);

  await canvas.click({ position: { x: wordX, y: wordY }, clickCount: 3 });
  state = await docState(page);
  assert(field(state, 'sel') === '0-12', `triple-click should select "hello world." (0-12), got sel=${field(state, 'sel')}`);

  // A plain single click still just collapses the cursor, unaffected
  // by the double/triple-click path above.
  await canvas.click({ position: { x: wordX, y: wordY } });
  await page.waitForTimeout(400); // let the browser's own click-count timer lapse
  state = await docState(page);
  assert(field(state, 'sel') === '6-6', `a later single click should collapse to a plain cursor at 6, got sel=${field(state, 'sel')}`);

  report(errors);
  await browser.close();
})().catch(e => { console.error(e); process.exit(1); });
