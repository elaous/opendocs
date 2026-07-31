// verify_toolbar_state.ts drives the OnDesign editor through a real
// headless Chromium (via Playwright) and asserts on #doc-state -- the
// toolbar-reflection/persistence/collaboration slice of what was once
// one ~2000-line verify.js: the toolbar reflecting live selection/
// cursor formatting state, autosave, the word/character/page count
// readout, paragraph spacing (space-before/first-line-indent), the
// Settings panel (theme/autosave interval/default page size/storage
// backend, including a real IndexedDB round trip), the scripting/
// Plugins panel (a real sandboxed Worker), undo/redo, and Find &
// Replace (including regex mode, scope-to-selection, and the
// VSCode-style toggle buttons). Run via editor_test.go (`go test`),
// which starts the HTTP server and passes its port in PORT; see that
// file for how this gets invoked, skipped when bun/playwright/
// chromium aren't available, and run in parallel with its sibling
// verify_editing.ts/verify_layout.ts files.
import {
  assert, docState, field, clearDoc, clickCanvas, pickFont, resetScroll,
  hasActiveClass, refocus, launchEditor, report,
} from './testkit';

const port = process.env.PORT!;
const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM || '/opt/pw-browsers/chromium';

(async () => {
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');
  let box = (await canvas.boundingBox())!;
  let state: string;

  // --- Toolbar reflects live selection/cursor formatting state
  // (Google Docs' own "mixed selection = blank control" convention):
  // a toggle button shows pressed only when uniformly on, a picker
  // shows the uniform value or blanks when the selection/span differs.
  // Selections are built with Home/Shift+ArrowRight rather than
  // hand-computed canvas coordinates, so these don't join the
  // toolbar-growth-shrinks-canvas-height fragility class every other
  // hand-clicked test here has to account for.
  // Toolbar clicks/selects steal focus from the hidden input that
  // keyboard.press targets; refocusing it (without touching the
  // canvas, which would move the cursor) lets the next keyboard step
  // act on the same selection rather than a fresh click position.

  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await page.keyboard.type('hello world');
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // selects "hello"

  assert(!(await hasActiveClass(page, '#toolbar-bold')), 'Bold starts unpressed on a plain selection');
  await page.click('#toolbar-bold');
  await refocus(page);
  assert(await hasActiveClass(page, '#toolbar-bold'), 'Bold shows pressed once the whole selection is bold');
  assert(!(await hasActiveClass(page, '#toolbar-italic')), 'Italic stays unpressed -- only Bold was toggled');

  // Extending the selection to include "world" (never bolded) makes
  // Bold's own state mixed -- blanked, not an arbitrary pick.
  await page.keyboard.press('Shift+End');
  assert(!(await hasActiveClass(page, '#toolbar-bold')), 'Bold un-presses over a mixed (partially bold) selection');

  // No selection: the toolbar reflects the character immediately to
  // the cursor's left (the same "typing here" format insert() itself
  // uses) -- collapse just after "hello" (bold) vs. after "world" (not).
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('ArrowRight');
  assert(await hasActiveClass(page, '#toolbar-bold'), 'no-selection cursor right after bold text shows Bold pressed');
  await page.keyboard.press('End');
  assert(!(await hasActiveClass(page, '#toolbar-bold')), 'no-selection cursor after non-bold "world" shows Bold unpressed');

  // Link is a character-scoped Style (not a bool field) but uses the
  // same active-class mechanism. Applying it goes through the Insert
  // Link dialog (#link-panel, exercised fully above); here it's just
  // the active-class reflection under test.
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // selects "hello"
  await page.click('#toolbar-link');
  await page.fill('#link-href', 'https://example.com');
  await page.click('#link-insert');
  await refocus(page);
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // re-select "hello"
  assert(await hasActiveClass(page, '#toolbar-link'), 'Link shows pressed once applied to the whole selection');
  await page.keyboard.press('Shift+End');
  assert(!(await hasActiveClass(page, '#toolbar-link')), 'Link un-presses over a mixed selection');

  // Font size picker: uniform shows the value; extending over a
  // differently-sized run blanks it (selectedIndex -1 reads value "").
  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await page.keyboard.type('big small');
  await page.keyboard.press('Home');
  for (let i = 0; i < 3; i++) await page.keyboard.press('Shift+ArrowRight'); // "big"
  await page.selectOption('#toolbar-fontsize', '24');
  await refocus(page);
  assert(await page.locator('#toolbar-fontsize').inputValue() === '24', 'Size picker reflects the just-applied uniform size');
  await page.keyboard.press('Shift+End'); // extend across "big small" -- mixed size
  assert(await page.locator('#toolbar-fontsize').inputValue() === '', 'Size picker blanks over a selection spanning two different sizes');

  // Paragraph Style picker, block-scoped: mixed across two
  // differently-styled blocks blanks the same way.
  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await page.keyboard.type('first');
  await page.keyboard.press('Enter');
  await page.keyboard.type('second');
  await page.keyboard.press('Home'); // start of "second" (still on that block)
  await page.selectOption('#toolbar-style', 'Heading 1');
  await refocus(page);
  assert(await page.locator('#toolbar-style').inputValue() === 'Heading 1', 'Style picker reflects the just-applied style on the cursor\'s own block');
  await page.keyboard.press('Control+a');
  assert(await page.locator('#toolbar-style').inputValue() === '', 'Style picker blanks when the selection spans blocks with different resolved styles (Heading 1 vs Normal)');

  // Line spacing picker, same block-span mixed rule, plus a plain
  // single-block uniform reflect.
  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await page.keyboard.type('para one');
  await page.keyboard.press('Home');
  await page.selectOption('#toolbar-lineheight', '2');
  await refocus(page);
  assert(await page.locator('#toolbar-lineheight').inputValue() === '2', 'Line spacing picker reflects the just-applied uniform value');

  // Font family button: icon-only (toolbar.gox's own doc comment), so
  // the active family shows up in its title attribute rather than
  // visible text -- "blank" is its own default "Font family" title
  // rather than an empty value. Uses "Lora" (one of the four
  // always-available builtins -- see fontpicker.go's builtinFonts)
  // rather than a fontserver-only family like a real Google/system
  // font, since this harness runs with no ?fonts= server configured.
  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await page.keyboard.type('lora mono');
  await page.keyboard.press('Home');
  for (let i = 0; i < 4; i++) await page.keyboard.press('Shift+ArrowRight'); // "lora"
  await pickFont(page, 'Lora');
  await refocus(page);
  assert(await page.locator('#toolbar-fontfamily-btn').getAttribute('title') === 'Font family: Lora', 'Font button title reflects the just-applied uniform family');
  await page.keyboard.press('Shift+End'); // extend across "lora mono" -- only "lora" is Lora
  assert(await page.locator('#toolbar-fontfamily-btn').getAttribute('title') === 'Font family', 'Font button title resets to the default over a mixed-family selection');

  // --- Autosave: a debounced LocalStorage write plus its one visible
  // affordance, the #save-status indicator (Saving.../Saved). The
  // beforeunload flush path (a closing tab's last few keystrokes) isn't
  // covered here -- triggering a real beforeunload reliably in headless
  // Chromium is its own can of worms -- so this only exercises the
  // debounce settling and the reload-restores-content path it enables. ---
  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  // Every prior section's own edits (re)started this same debounce
  // timer; settle it first so the "idle" assertion below isn't racing
  // a save() call this section didn't itself trigger.
  await page.waitForFunction(
    () => document.querySelector('#save-status')!.textContent === 'Saved',
    null, { timeout: 4000 }
  );
  assert(await page.locator('#save-status').textContent() === 'Saved', 'save status is "Saved" once any earlier debounce has settled');

  await page.keyboard.type('autosave me');
  assert(await page.locator('#save-status').textContent() === 'Saving…', 'typing immediately shows "Saving…" (the debounce timer just (re)started)');
  await page.waitForFunction(
    () => document.querySelector('#save-status')!.textContent === 'Saved',
    null, { timeout: 4000 }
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
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await refocus(page);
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
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await page.keyboard.type('first');
  await page.keyboard.press('Enter');
  await page.keyboard.type('second');
  state = await docState(page);
  assert(field(state, 'spaceBefore') === '0', 'no space-before override yet, got spaceBefore=' + field(state, 'spaceBefore'));
  const yBeforeSpacing = parseInt(field(state, 'cursorY')!, 10);

  await page.selectOption('#toolbar-spacebefore', '16');
  await refocus(page);
  state = await docState(page);
  assert(field(state, 'spaceBefore') === '16', 'the Space Before picker set the override on the cursor\'s own block, got spaceBefore=' + field(state, 'spaceBefore'));
  const yAfterSpacing = parseInt(field(state, 'cursorY')!, 10);
  assert(yAfterSpacing - yBeforeSpacing === 16, '"second" moved down by exactly its own new space-before value, got delta=' + (yAfterSpacing - yBeforeSpacing));

  await page.selectOption('#toolbar-spacebefore', '0');
  await refocus(page);
  state = await docState(page);
  assert(field(state, 'spaceBefore') === '0', 'the picker\'s "Space before" placeholder entry cleared the override, got spaceBefore=' + field(state, 'spaceBefore'));
  assert(parseInt(field(state, 'cursorY')!, 10) === yBeforeSpacing, 'clearing the override moved "second" back to its original row');

  // First-line indent: a paragraph long enough to wrap onto (at least)
  // a second visual row, comparing each row's own start-of-line X
  // (via Home, which snaps to the *visual* line's own start -- see
  // lineStart/lineEnd's own doc comment) rather than any hand-computed
  // pixel constant.
  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await page.keyboard.type('lorem '.repeat(30));
  state = await docState(page);
  assert(field(state, 'firstLineIndent') === '0', 'no first-line-indent override yet, got firstLineIndent=' + field(state, 'firstLineIndent'));

  await clickCanvas(canvas, 150, 100); // somewhere on the paragraph's own first visual row
  await page.keyboard.press('Home');
  state = await docState(page);
  const [row0X, row0Y] = [parseInt(field(state, 'cursorX')!, 10), parseInt(field(state, 'cursorY')!, 10)];
  await page.keyboard.press('ArrowDown');
  await page.keyboard.press('Home');
  state = await docState(page);
  const [row1X, row1Y] = [parseInt(field(state, 'cursorX')!, 10), parseInt(field(state, 'cursorY')!, 10)];
  assert(row1Y > row0Y, 'the repeated-word paragraph actually wrapped onto a second visual row, got row0Y=' + row0Y + ' row1Y=' + row1Y);
  assert(row0X === row1X, 'both visual rows start at the same X with no first-line-indent override, got row0X=' + row0X + ' row1X=' + row1X);

  await page.selectOption('#toolbar-firstlineindent', '24');
  await refocus(page);
  state = await docState(page);
  assert(field(state, 'firstLineIndent') === '24', 'the First-Line Indent picker set the override, got firstLineIndent=' + field(state, 'firstLineIndent'));

  await clickCanvas(canvas, 150, 100);
  await page.keyboard.press('Home');
  state = await docState(page);
  const row0XIndented = parseInt(field(state, 'cursorX')!, 10);
  await page.keyboard.press('ArrowDown');
  await page.keyboard.press('Home');
  state = await docState(page);
  const row1XIndented = parseInt(field(state, 'cursorX')!, 10);
  assert(row0XIndented - row0X === 24, 'only the first visual row shifted right by exactly the new first-line-indent, got delta=' + (row0XIndented - row0X));
  assert(row1XIndented === row1X, 'the second visual row is unaffected by first-line-indent, got row1XIndented=' + row1XIndented + ' want ' + row1X);

  // Cleared rather than left at 24 -- clearDoc (used by every section
  // below) only resets Kind/ColumnCount/ImageSrc on the one surviving
  // block (resetBlockIfEmptyDoc), not paragraph-format overrides, so a
  // leftover value here would otherwise silently carry into whatever
  // section runs next.
  await page.selectOption('#toolbar-firstlineindent', '0');
  await refocus(page);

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
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await page.keyboard.type('first');
  await page.keyboard.press('Enter');
  await page.keyboard.type('second');
  state = await docState(page);
  const ySpaceAfterBaseline = parseInt(field(state, 'cursorY')!, 10);

  await page.click('#toolbar-styleeditor');
  page.once('dialog', async d => { await d.accept('Spaced Style'); });
  await page.click('#style-editor-new');
  await page.fill('#style-editor-spaceafter', '20');
  await page.click('#style-editor-save');
  await page.click('#style-editor-close');

  await refocus(page);
  await page.keyboard.press('ArrowUp'); // from the end of "second" into "first"
  await page.selectOption('#toolbar-style', 'Spaced Style');
  await refocus(page);
  await page.keyboard.press('ArrowDown');
  await page.keyboard.press('End'); // back to the end of "second"
  state = await docState(page);
  assert(field(state, 'blockStyleName') === '', '"second" itself never got the new style (its raw StyleName is still unset), got blockStyleName=' + field(state, 'blockStyleName'));
  const ySpaceAfterApplied = parseInt(field(state, 'cursorY')!, 10);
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
  assert(await page.locator('#settings-translate-backend-url').inputValue() === '', 'the translate backend URL field starts empty (no backend configured out of the box)');
  assert(await page.locator('#settings-translate-target-lang').inputValue() === 'EN-US', 'the translate target language field reflects the English (US) default');
  assert(await page.locator('#settings-strip-image-metadata').isChecked() === false, 'Strip image metadata starts unchecked -- opt-in, task #130');

  await page.check('#settings-theme-dark');
  await page.fill('#settings-autosave-seconds', '0.5');
  await page.selectOption('#settings-default-pagesize', 'a4');
  await page.fill('#settings-default-bullet', '-');
  await page.fill('#settings-translate-backend-url', 'https://translate.example.com');
  await page.selectOption('#settings-translate-target-lang', 'FR');
  await page.check('#settings-strip-image-metadata');
  await page.click('#settings-save');
  assert(await isDarkThemeActive(), 'Save applied the dark theme immediately, got dark=' + (await isDarkThemeActive()));

  // The new (shorter) autosave interval takes effect immediately, no
  // reload required: typing now settles back to "Saved" well under the
  // old 1.5s default, comfortably above the new 0.5s one.
  await refocus(page);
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
  assert(await page.locator('#settings-translate-backend-url').inputValue() === 'https://translate.example.com', 'reopening Settings shows the just-saved translate backend URL');
  assert(await page.locator('#settings-translate-target-lang').inputValue() === 'FR', 'reopening Settings shows the just-saved translate target language');
  assert(await page.locator('#settings-strip-image-metadata').isChecked() === true, 'reopening Settings shows the just-saved Strip image metadata checked');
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
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await page.keyboard.type('stored in indexeddb');
  // A real IndexedDB round trip (opening the database for the first
  // time, including its "upgradeneeded" object-store creation) is
  // slower than a synchronous LocalStorage.Set, so poll for "Saved"
  // instead of a fixed sleep the way the debounce-only LocalStorage
  // assertions above can get away with.
  await page.waitForFunction(
    () => document.getElementById('save-status')!.textContent === 'Saved',
    null, { timeout: 5000 }
  );

  const idbHasDoc = await page.evaluate(() => new Promise<boolean>((resolve) => {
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
  assert(field(state, 'text')!.includes('stored in indexeddb'), 'reloading with IndexedDB as the configured backend restored the typed content from IndexedDB, got: ' + JSON.stringify(field(state, 'text')));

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
  await page.fill('#settings-translate-backend-url', '');
  await page.selectOption('#settings-translate-target-lang', 'EN-US');
  await page.uncheck('#settings-strip-image-metadata');
  await page.click('#settings-save');
  assert(!(await isDarkThemeActive()), 'settings reset back to the light theme for cleanliness');

  // --- Plugins: a sandboxed Worker running plain JS, reachable only
  // through the fixed OnDesign.* API (plugin.go) -- proven here both
  // by real API round trips (insertText/findReplace/an invalid-kind
  // error) and by the plugin's own script confirming it has no
  // window/document at all (real Worker isolation, not just
  // convention). ---
  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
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
    () => document.querySelector('#plugins-log')!.textContent!.includes('plugin loaded'),
    null, { timeout: 10000 }
  );
  // Task #245's own multi-plugin support: #plugins-commands now also
  // holds one Unload button per loaded plugin group (plugin.go's
  // renderPluginCommands), so this only counts the "Run: " buttons,
  // not every button under that container.
  const allLabels = await page.locator('#plugins-commands button').allTextContents();
  const commandLabels = allLabels.filter(l => l.startsWith('Run: '));
  assert(
    JSON.stringify(commandLabels.sort()) === JSON.stringify(['Run: Check Sandbox', 'Run: Insert Greeting', 'Run: Replace hi with hey', 'Run: Try an invalid format kind'].sort()),
    'all four registered commands appeared as Run buttons, got: ' + JSON.stringify(commandLabels)
  );

  await page.click('#plugins-commands button:text-is("Run: Check Sandbox")');
  await page.waitForFunction(
    () => document.querySelector('#plugins-log')!.textContent!.includes('sandbox:'),
    null, { timeout: 10000 }
  );
  let log = (await page.locator('#plugins-log').textContent())!;
  assert(log.includes('window=false') && log.includes('document=false'), 'the plugin\'s own Worker has no window/document at all (real isolation, not just an unused API), got log: ' + log);

  await page.click('#plugins-commands button:text-is("Run: Insert Greeting")');
  await page.waitForFunction(
    () => { const t = document.querySelector('#doc-state')!.textContent!.match(/^text=([\s\S]*) cursor=/); return t && t[1] === 'start hi hi greeting'; },
    null, { timeout: 10000 }
  );
  console.log('ok: the "Insert Greeting" plugin command inserted text through the real OnDesign.insertText API round trip');

  await page.click('#plugins-commands button:text-is("Run: Replace hi with hey")');
  await page.waitForFunction(
    () => document.querySelector('#plugins-log')!.textContent!.includes('replaced 2'),
    null, { timeout: 10000 }
  );
  const state2 = await docState(page);
  assert(field(state2, 'text') === 'start hey hey greeting', 'the plugin\'s findReplace call replaced both "hi" occurrences through the real API round trip, got: ' + JSON.stringify(field(state2, 'text')));

  await page.click('#plugins-commands button:text-is("Run: Try an invalid format kind")');
  await page.waitForFunction(
    () => document.querySelector('#plugins-log')!.textContent!.includes('caught:'),
    null, { timeout: 10000 }
  );
  log = (await page.locator('#plugins-log').textContent())!;
  assert(log.includes('caught: toggleFormat: unknown kind'), 'an invalid kind argument came back as a rejected Promise (apiError), not a silent no-op or a host-side crash, got log: ' + log);

  // Unload is now per-plugin-group (task #245), not one global button.
  await page.locator('.plugin-group').locator('button', { hasText: 'Unload' }).click();
  assert((await page.locator('#plugins-commands button').count()) === 0, 'Unload cleared every registered command (and its own group) from the panel');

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
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await refocus(page);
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
  await refocus(page);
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
  await clickCanvas(canvas, 10, 10);
  box = (await canvas.boundingBox())!;
  await clearDoc(page, box);
  await refocus(page);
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

  assert(!(await hasActiveClass(page, '#find-match-case')), 'Match Case starts un-pressed');
  await page.click('#find-match-case');
  assert(await hasActiveClass(page, '#find-match-case'), 'clicking Match Case shows it pressed');
  assert(await page.locator('#find-count').textContent() === '1/1', 'enabling match-case narrows down to just the lowercase "foo" (excluding "Foo"), got ' + await page.locator('#find-count').textContent());
  await page.click('#find-match-case');
  assert(!(await hasActiveClass(page, '#find-match-case')), 'clicking Match Case again un-presses it');

  await page.click('#find-whole-word');
  await page.fill('#find-query', 'ba');
  assert(await page.locator('#find-count').textContent() === '0/0', 'whole-word search for "ba" matches neither "bar" nor "baz", got ' + await page.locator('#find-count').textContent());
  await page.click('#find-whole-word');

  // Alt+C/Alt+W toggle the same two buttons from the query field,
  // VSCode's own keybindings for them.
  await page.focus('#find-query');
  await page.keyboard.press('Alt+C');
  assert(await hasActiveClass(page, '#find-match-case'), 'Alt+C toggled Match Case on');
  await page.keyboard.press('Alt+C');
  assert(!(await hasActiveClass(page, '#find-match-case')), 'Alt+C toggled Match Case back off');

  // Regex mode: Alt+R toggles it, and turning it on disables (and
  // un-presses) Whole Word, since a pattern expresses its own
  // boundary via \b rather than composing with a separate toggle.
  await page.fill('#find-query', 'ba');
  await page.click('#find-whole-word');
  assert(await hasActiveClass(page, '#find-whole-word'), 'Whole Word is pressed before Regex is enabled');
  await page.focus('#find-query');
  await page.keyboard.press('Alt+R');
  assert(await hasActiveClass(page, '#find-regex'), 'Alt+R toggled Regex mode on');
  assert(!(await hasActiveClass(page, '#find-whole-word')), 'enabling Regex un-pressed Whole Word');
  assert(await page.locator('#find-whole-word').isDisabled(), 'enabling Regex disabled the Whole Word button');

  await page.fill('#find-query', 'ba[rz]');
  assert(await page.locator('#find-count').textContent() === '2/2', 'the regex ba[rz] matched both "bar" and "baz", got ' + await page.locator('#find-count').textContent());

  await page.fill('#find-query', '(unclosed');
  assert(await page.locator('#find-error').textContent() !== '', 'an invalid regex pattern shows a compile error in #find-error');
  assert(await page.locator('#find-count').textContent() === '--', 'an invalid regex pattern shows -- in place of a match count');

  await page.keyboard.press('Alt+R');
  assert(!(await hasActiveClass(page, '#find-regex')), 'Alt+R toggled Regex mode back off');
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
  await refocus(page);
  await page.keyboard.press('Home');
  for (let i = 0; i < 8; i++) await page.keyboard.press('ArrowRight');
  await page.keyboard.press('Shift+End');
  await page.click('#find-scope-selection');
  assert(await hasActiveClass(page, '#find-scope-selection'), 'clicking Find in Selection shows it pressed (a selection existed to capture)');
  assert(await page.locator('#find-count').textContent() === '1/1', 'Find in Selection narrowed the search to just the selected range, got ' + await page.locator('#find-count').textContent());
  await page.click('#find-scope-selection');
  assert(!(await hasActiveClass(page, '#find-scope-selection')), 'clicking Find in Selection again turns it back off');
  assert(await page.locator('#find-count').textContent() === '1/2', 'turning Find in Selection back off restores the whole-document search, got ' + await page.locator('#find-count').textContent());

  // With no selection, clicking Find in Selection is a no-op -- there
  // is nothing meaningful to scope to. Home (with no Shift) collapses
  // the still-live "Foo baz" selection left over from above.
  await refocus(page);
  await page.keyboard.press('Home');
  await page.click('#find-scope-selection');
  assert(!(await hasActiveClass(page, '#find-scope-selection')), "Find in Selection stays un-pressed with no selection to capture");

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


  report(errors);
  await browser.close();
})().catch(e => { console.error(e); process.exit(1); });
