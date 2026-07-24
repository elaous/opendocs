// verify_tables.ts drives task #78's table editor end to end: the
// Insert Table dialog (toolbar-insert-table, #table-panel), typing
// into cells with Tab/Shift+Tab navigating between them (including
// Tab from the last cell appending a fresh row), Enter inside a cell
// staying within that cell (a soft break, not a new block), and the
// canvas context menu's own table submenu (Insert/Delete Row/Column,
// Delete Table). See blocks.go's BlockTableCell doc comment for the
// data model this all drives.
import { assert, docState, field, clearDoc, clickCanvas, menuItem, refocus, report, launchEditor } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  const menu = page.locator('.canvas-contextmenu');

  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);

  // --- Insert Table: the toolbar button opens #table-panel, a plain
  // rows/columns prompt (table.go's openTablePanel/commitTablePanel).
  // ---
  await page.click('#toolbar-insert-table');
  await page.waitForSelector('#table-panel:not(.hidden)');
  await page.fill('#table-rows', '2');
  await page.fill('#table-cols', '3');
  await page.click('#table-insert');
  await page.waitForTimeout(150);
  let state = await docState(page);
  assert(field(state, 'blocks') === 'tableCell,tableCell,tableCell,tableCell,tableCell,tableCell,paragraph',
    `Insert Table should add 2x3=6 table cells plus a trailing paragraph, got blocks=${field(state, 'blocks')}`);

  // --- Tab moves forward through cells row-major, wrapping row to
  // row; Shift+Tab moves backward. Enter inside a cell inserts a soft
  // break instead of splitting the table's own block structure. ---
  await page.keyboard.type('a1');
  await page.keyboard.press('Tab');
  await page.keyboard.type('b1');
  await page.keyboard.press('Tab');
  await page.keyboard.type('c1');
  await page.keyboard.press('Tab');
  await page.keyboard.type('a2');
  await page.keyboard.press('Enter');
  await page.keyboard.type('x');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'blocks') === 'tableCell,tableCell,tableCell,tableCell,tableCell,tableCell,paragraph',
    `Enter inside a cell must not add/remove blocks, got blocks=${field(state, 'blocks')}`);
  assert(field(state, 'text')!.includes('a1') && field(state, 'text')!.includes('b1') && field(state, 'text')!.includes('c1'),
    `expected the first row's own typed text, got ${JSON.stringify(field(state, 'text'))}`);

  await page.keyboard.press('Shift+Tab');
  await page.keyboard.type('B');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'text')!.includes('Bc1'),
    `Shift+Tab should have moved back to cell (0,2) ("c1"), got ${JSON.stringify(field(state, 'text'))}`);

  // --- Tab from the table's very last cell appends a fresh row and
  // moves into it (InsertTableRow(false) + tableTab's own fallback).
  // ---
  await page.keyboard.press('Tab'); // (0,2) -> (1,0)
  await page.keyboard.press('Tab'); // (1,0) -> (1,1)
  await page.keyboard.press('Tab'); // (1,1) -> (1,2), the table's last cell
  await page.keyboard.press('Tab'); // last cell -> appends row 2, lands in (2,0)
  await page.keyboard.type('z');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'blocks') === 'tableCell,tableCell,tableCell,tableCell,tableCell,tableCell,tableCell,tableCell,tableCell,paragraph',
    `Tab from the last cell should append a fresh row (3x3=9 cells now), got blocks=${field(state, 'blocks')}`);
  assert(field(state, 'text')!.includes('z'),
    `expected "z" typed into the freshly appended row's first cell, got ${JSON.stringify(field(state, 'text'))}`);

  // --- Backspace at a cell's own start must not merge it into the
  // previous cell (model.go's own table-boundary guard). ---
  const beforeBlocks = field(state, 'blocks');
  await page.keyboard.press('Home');
  await page.keyboard.press('Backspace');
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'blocks') === beforeBlocks,
    `Backspace at a cell's own start should be a no-op, got blocks=${field(state, 'blocks')} (was ${beforeBlocks})`);

  // --- The canvas context menu offers the table submenu (Insert/
  // Delete Row/Column, Delete Table) when the click lands on a cell.
  // ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.click('#toolbar-insert-table');
  await page.waitForSelector('#table-panel:not(.hidden)');
  await page.fill('#table-rows', '2');
  await page.fill('#table-cols', '2');
  await page.click('#table-insert');
  await page.waitForTimeout(150);
  await page.keyboard.type('A1');
  await page.keyboard.press('Tab');
  await page.keyboard.type('B1');
  await page.keyboard.press('Tab');
  await page.keyboard.type('A2');
  await page.keyboard.press('Tab');
  await page.keyboard.type('B2');
  await page.waitForTimeout(150);

  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  let items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Insert Row Above')) && items.some(i => i.includes('Insert Row Below')) &&
    items.some(i => i.includes('Insert Column Left')) && items.some(i => i.includes('Insert Column Right')) &&
    items.some(i => i.includes('Delete Row')) && items.some(i => i.includes('Delete Column')) &&
    items.some(i => i.includes('Delete Table')),
    `expected the table submenu's full action set, got ${JSON.stringify(items)}`);

  await menuItem(menu, 'Insert Row Above').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'blocks') === 'tableCell,tableCell,tableCell,tableCell,tableCell,tableCell,paragraph',
    `Insert Row Above should grow the table to 3x2=6 cells, got blocks=${field(state, 'blocks')}`);
  assert(field(state, 'text') === '\n\nA1\nB1\nA2\nB2\n',
    `Insert Row Above should add a blank 2-cell row before the existing content, got ${JSON.stringify(field(state, 'text'))}`);

  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Delete Column').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'blocks') === 'tableCell,tableCell,tableCell,paragraph',
    `Delete Column should shrink the table to 3x1=3 cells, got blocks=${field(state, 'blocks')}`);
  assert(field(state, 'text') === '\nB1\nB2\n',
    `Delete Column should remove column A, leaving column B, got ${JSON.stringify(field(state, 'text'))}`);

  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Delete Table').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(!field(state, 'blocks')!.includes('tableCell'),
    `Delete Table should remove every table cell, got blocks=${field(state, 'blocks')}`);
  assert(field(state, 'text') === '',
    `Delete Table should leave the document empty (it was the table's only content), got ${JSON.stringify(field(state, 'text'))}`);

  // --- Task #153: the table context menu's own Table Color submenu
  // applies one of a small fixed set of built-in color schemes to the
  // whole table at once, not just the clicked cell. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.click('#toolbar-insert-table');
  await page.waitForSelector('#table-panel:not(.hidden)');
  await page.fill('#table-rows', '2');
  await page.fill('#table-cols', '2');
  await page.click('#table-insert');
  await page.waitForTimeout(150);

  state = await docState(page);
  assert(field(state, 'tableScheme') === '', `a freshly-inserted table should start on the Default scheme, got tableScheme=${field(state, 'tableScheme')}`);

  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(items.some(i => i.includes('Table Color: Default')) && items.some(i => i.includes('Table Color: Banded Rows')) && items.some(i => i.includes('Table Color: Bordered')),
    `expected the Table Color submenu's own three built-in presets, got ${JSON.stringify(items)}`);

  await menuItem(menu, 'Table Color: Banded Rows').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'tableScheme') === 'banded', `Table Color: Banded Rows should set tableScheme=banded, got ${field(state, 'tableScheme')}`);

  // Applies to the *whole* table, not just the cell that was clicked:
  // Tab to a different cell and confirm it reports the same scheme.
  await refocus(page);
  await page.keyboard.press('Tab');
  await page.keyboard.press('Tab');
  await page.keyboard.press('Tab'); // now on the table's 4th cell
  state = await docState(page);
  assert(field(state, 'tableScheme') === 'banded', `every cell should share one table-wide scheme, got tableScheme=${field(state, 'tableScheme')} on a different cell`);

  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  await menuItem(menu, 'Table Color: Default').click();
  await page.waitForTimeout(150);
  state = await docState(page);
  assert(field(state, 'tableScheme') === '', `Table Color: Default should clear tableScheme back to "", got ${field(state, 'tableScheme')}`);

  // --- View mode hides the table submenu's mutating actions
  // entirely, the same posture the image submenu takes (task #133).
  // ---
  await page.click('#toolbar-insert-table');
  await page.waitForSelector('#table-panel:not(.hidden)');
  await page.fill('#table-rows', '1');
  await page.fill('#table-cols', '1');
  await page.click('#table-insert');
  await page.waitForTimeout(150);
  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);
  await canvas.click({ position: { x: 30, y: 20 }, button: 'right' });
  await page.waitForSelector('.canvas-contextmenu');
  items = await page.locator('.canvas-contextmenu button').allTextContents();
  assert(!items.some(i => i.includes('Delete Table')), 'View mode should hide the table submenu entirely, not just disable it');
  await page.click('.canvas-contextmenu-backdrop');
  await page.click('#toolbar-viewmode');
  await page.waitForTimeout(150);

  report(errors);
  await browser.close();
})();
