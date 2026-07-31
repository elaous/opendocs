// verify_formfields.ts drives Form fields (task #95, model/formfields.go,
// editor/formfields.go) and fill mode (task #96) end to end: the
// Insert Form Field dialog really inserts a BlockFormField with the
// properties entered (and shows/hides the right property group per
// type, ui/formfieldpanel.gox's own refreshFormFieldPanelVisibility),
// and fill mode really lets a click on an already-inserted field set
// its value -- a prompt for text/number, an immediate toggle for
// checkbox, an immediate cycle for select -- read back through
// #doc-state's own formFieldType/formFieldValue/formFieldChecked
// fields (main.gox's updateDebugState) rather than off canvas pixels.
//
// Every field under test is inserted as the very first block of a
// freshly cleared document (row 0), so a plain clickCanvas(canvas, 10,
// 10) reliably lands on it -- the same "first row, small fixed offset"
// pattern verify_layout.ts's own image-related clicks already rely on
// (see FrameTopBaseline's own doc comment for why a row's own top edge
// stays pinned near that same small offset regardless of the row's
// own height). Reading a field's own state always goes through
// #doc-state's *cursor* block, so each check first moves the cursor
// onto the field's own line with ArrowUp -- InsertFormField (and a
// fill-mode click, which never moves the cursor) both leave the
// cursor on the paragraph line *after* the field, not on the field
// itself.
import { assert, docState, field, clearDoc, clickCanvas, hasActiveClass, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  let box = (await canvas.boundingBox())!;

  async function openFormFieldPanel(): Promise<void> {
    await page.click('#toolbar-insert-formfield');
    await page.waitForSelector('#formfield-panel:not(.hidden)');
  }

  async function toCursorOntoField(): Promise<void> {
    // InsertFormField (and a fill-mode click) leave the cursor on the
    // paragraph right after the field -- one ArrowUp lands it back on
    // the field's own line.
    await page.keyboard.press('ArrowUp');
  }

  // --- Insert dialog: property-group visibility follows the type
  // <select>, and Insert really applies every property entered.
  await clearDoc(page, box);
  await openFormFieldPanel();
  assert(await page.locator('#formfield-group-text').isVisible(), 'the text property group should be visible by default (type starts on Text)');
  assert(await page.locator('#formfield-group-number').isHidden(), 'the number property group should be hidden while type is Text');
  assert(await page.locator('#formfield-group-select').isHidden(), 'the select property group should be hidden while type is Text');

  await page.selectOption('#formfield-type', 'number');
  assert(await page.locator('#formfield-group-number').isVisible(), 'the number property group should show once type is Number');
  assert(await page.locator('#formfield-group-text').isHidden(), 'the text property group should hide once type is Number');

  await page.selectOption('#formfield-type', 'select');
  assert(await page.locator('#formfield-group-select').isVisible(), 'the select property group should show once type is Select');
  assert(await page.locator('#formfield-group-number').isHidden(), 'the number property group should hide once type is Select');

  await page.selectOption('#formfield-type', 'text');
  await page.fill('#formfield-label', 'Name');
  await page.fill('#formfield-placeholder', 'e.g. Jane Doe');
  await page.fill('#formfield-maxlen', '5');
  await page.click('#formfield-insert');
  await page.waitForSelector('#formfield-panel.hidden', { state: 'hidden' });

  let state = await docState(page);
  assert(field(state, 'blocks') === 'formField,paragraph', `expected a formField block plus a trailing paragraph, got blocks=${field(state, 'blocks')}`);

  await toCursorOntoField();
  state = await docState(page);
  assert(field(state, 'formFieldType') === 'text', `expected formFieldType=text, got ${field(state, 'formFieldType')}`);
  assert(field(state, 'formFieldValue') === '', `a freshly inserted field should have no value yet, got ${JSON.stringify(field(state, 'formFieldValue'))}`);

  // A label left empty is rejected outright (InsertFormField's own
  // "reject rather than insert something useless" posture).
  await openFormFieldPanel();
  await page.fill('#formfield-label', '');
  await page.click('#formfield-insert');
  await page.waitForSelector('#formfield-panel.hidden', { state: 'hidden' });
  state = await docState(page);
  assert(field(state, 'blocks') === 'formField,paragraph', 'an unlabeled Insert should be rejected, leaving the document unchanged');

  // --- Fill mode: checkbox toggles immediately on click, no dialog.
  await clearDoc(page, box);
  await openFormFieldPanel();
  await page.selectOption('#formfield-type', 'checkbox');
  await page.fill('#formfield-label', 'Subscribe');
  await page.click('#formfield-insert');
  await page.waitForSelector('#formfield-panel.hidden', { state: 'hidden' });

  await toCursorOntoField();
  state = await docState(page);
  assert(field(state, 'formFieldType') === 'checkbox', `expected formFieldType=checkbox, got ${field(state, 'formFieldType')}`);
  assert(field(state, 'formFieldChecked') === 'false', 'a freshly inserted checkbox should start unchecked');

  // --- Task #229's own fix: with Fill Mode off, hovering a form field
  // (checkbox included) shows a not-allowed cursor instead of silently
  // doing nothing -- the only sign, before this fix, that a mode
  // switch was needed. Hovering (as opposed to clicking) is gated on
  // real spatial proximity the same way task #222's own hover previews
  // are, so the hover position has to actually land on the field's own
  // row -- found via cursorX/cursorY off #doc-state (the cursor is
  // already sitting on the field from toCursorOntoField above), the
  // same "don't guess a pixel offset by hand" approach task #240's own
  // e2e coverage uses for an image's row. ---
  const canvasCursor = () => page.evaluate(() => (document.getElementById('editor-canvas') as HTMLElement).style.cursor);
  const fieldX = Number(field(state, 'cursorX'));
  const fieldY = Number(field(state, 'cursorY'));
  // Re-fetch box: the canvas's own on-page position can drift after the
  // Insert Form Field dialog (and every other panel this test already
  // opened/closed above) -- the same staleness task #222's own fix
  // ran into, see verify_comments.ts's matching comment.
  box = (await canvas.boundingBox())!;
  await page.mouse.move(box.x + fieldX + 5, box.y + fieldY); // squarely on the checkbox field's own row
  assert((await canvasCursor()) === 'not-allowed', 'hovering a form field with Fill Mode off should show a not-allowed cursor');
  await page.mouse.move(box.x + 300, box.y + 300); // empty canvas space, well away from the field
  assert((await canvasCursor()) !== 'not-allowed', 'moving off the field should clear the not-allowed cursor');

  await page.click('#toolbar-form-fill-mode');
  assert(await hasActiveClass(page, '#toolbar-form-fill-mode'), 'the Fill Mode button should show pressed once turned on');

  await page.mouse.move(box.x + fieldX + 5, box.y + fieldY); // re-hover the same field now that Fill Mode is on
  assert((await canvasCursor()) !== 'not-allowed', 'the not-allowed cursor should not show once Fill Mode is on -- the field is actually clickable now');

  await clickCanvas(canvas, 10, 10); // the checkbox field, row 0
  await toCursorOntoField();
  state = await docState(page);
  assert(field(state, 'formFieldChecked') === 'true', 'a fill-mode click on a checkbox should toggle it checked');

  await clickCanvas(canvas, 10, 10);
  await toCursorOntoField();
  state = await docState(page);
  assert(field(state, 'formFieldChecked') === 'false', 'a second fill-mode click should toggle the checkbox back off');

  // A fill-mode click never moves the text cursor/selection the way an
  // ordinary click would -- confirmed by toCursorOntoField's own
  // single ArrowUp still being enough to reach the field each time
  // above (an ordinary click would have already parked the cursor
  // there, making the extra ArrowUp overshoot onto a nonexistent
  // earlier line).

  // clearDoc's own initial click (page.mouse.click, not clickCanvas)
  // is an ordinary left-click too -- with fill mode still on and a
  // form field still sitting at row 0 from the section just finished,
  // that click would itself fill the field in fill mode's own click-
  // interception, no different than the checks above, rather than
  // placing the cursor clearDoc's own Ctrl+A/Backspace assumes is
  // there. So fill mode comes off before every clearDoc below, and
  // back on right after each section's own Insert, exactly bracketing
  // the part of each section that actually needs it.
  await page.click('#toolbar-form-fill-mode');

  // --- Fill mode: select cycles through its own options on each
  // click, wrapping back to the first after the last.
  await clearDoc(page, box);
  await openFormFieldPanel();
  await page.selectOption('#formfield-type', 'select');
  await page.fill('#formfield-label', 'Size');
  await page.fill('#formfield-options', 'S, M, L');
  await page.click('#formfield-insert');
  await page.waitForSelector('#formfield-panel.hidden', { state: 'hidden' });
  // Confirms the field really landed (and settles any pending redraw)
  // before the fill-mode clicks below start relying on ed.lastLayout
  // being current.
  await toCursorOntoField();
  state = await docState(page);
  assert(field(state, 'formFieldType') === 'select', `expected formFieldType=select, got ${field(state, 'formFieldType')}`);
  await page.click('#toolbar-form-fill-mode');

  for (const want of ['S', 'M', 'L', 'S']) {
    await clickCanvas(canvas, 10, 10);
    await toCursorOntoField();
    state = await docState(page);
    assert(field(state, 'formFieldValue') === want, `expected the select field to cycle to ${want}, got ${field(state, 'formFieldValue')}`);
  }

  // --- Fill mode: text prompts for a value; a cancelled/blank prompt
  // leaves the prior value untouched (the same "ambiguous cancel vs
  // deliberately-blanked field" precedent tag.go's own Tag prompt
  // takes, per fillFormField's own doc comment).
  await page.click('#toolbar-form-fill-mode');
  await clearDoc(page, box);
  await openFormFieldPanel();
  await page.fill('#formfield-label', 'Name');
  await page.click('#formfield-insert');
  await page.waitForSelector('#formfield-panel.hidden', { state: 'hidden' });
  await toCursorOntoField();
  state = await docState(page);
  assert(field(state, 'formFieldType') === 'text', `expected formFieldType=text, got ${field(state, 'formFieldType')}`);
  await page.click('#toolbar-form-fill-mode');

  page.once('dialog', async d => { await d.accept('Alice'); });
  await clickCanvas(canvas, 10, 10);
  await toCursorOntoField();
  state = await docState(page);
  assert(field(state, 'formFieldValue') === 'Alice', `expected the text field's value to be set via the prompt, got ${field(state, 'formFieldValue')}`);

  page.once('dialog', async d => { await d.dismiss(); });
  await clickCanvas(canvas, 10, 10);
  await toCursorOntoField();
  state = await docState(page);
  assert(field(state, 'formFieldValue') === 'Alice', 'a cancelled prompt should leave the field\'s own prior value unchanged');

  // --- Fill mode: number clamps an out-of-range value to the
  // configured Min/Max rather than rejecting it.
  await page.click('#toolbar-form-fill-mode');
  await clearDoc(page, box);
  await openFormFieldPanel();
  await page.selectOption('#formfield-type', 'number');
  await page.fill('#formfield-label', 'Age');
  await page.fill('#formfield-min', '0');
  await page.fill('#formfield-max', '120');
  await page.click('#formfield-insert');
  await page.waitForSelector('#formfield-panel.hidden', { state: 'hidden' });
  await toCursorOntoField();
  state = await docState(page);
  assert(field(state, 'formFieldType') === 'number', `expected formFieldType=number, got ${field(state, 'formFieldType')}`);
  await page.click('#toolbar-form-fill-mode');

  page.once('dialog', async d => { await d.accept('999'); });
  await clickCanvas(canvas, 10, 10);
  await toCursorOntoField();
  state = await docState(page);
  assert(field(state, 'formFieldValue') === '120', `expected an out-of-range number to clamp to Max 120, got ${field(state, 'formFieldValue')}`);

  await page.click('#toolbar-form-fill-mode'); // turn fill mode back off
  assert(!(await hasActiveClass(page, '#toolbar-form-fill-mode')), 'the Fill Mode button should no longer show pressed once turned off');

  await browser.close();
  report(errors);
})().catch(err => {
  console.error(err);
  process.exit(1);
});
