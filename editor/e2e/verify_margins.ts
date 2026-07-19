// verify_margins.ts drives task #85's own margins editor end to end
// (#margins-panel, marginsmodel.go's own pure logic): the panel's own
// four inch fields round-trip through ed.doc correctly (read back via
// #doc-state's own marginLeft=/marginTop=/marginRight=/marginBottom=,
// the *resolved* px values), and a real margin change actually moves
// the View Margins guide rectangle -- read back as real canvas pixels
// the same way verify_pageelements.ts already established for a
// header/footer, since there's no DOM element for a canvas-rendered
// guide stroke.
import { assert, docState, field, clearDoc, resetScroll, clickCanvas, report, launchEditor } from './testkit';

// regionHasInk scans a small canvas-local rectangle centered on (x, y)
// for any non-white pixel -- the same tolerance verify_pageelements.ts
// already established for antialiased canvas drawing (a thin 1px
// stroke line is exactly as fragile to sample at one literal pixel as
// centered text is).
async function regionHasInk(page: any, x: number, y: number): Promise<boolean> {
  return await page.evaluate(([px, py]: [number, number]) => {
    const canvas = document.getElementById('editor-canvas') as HTMLCanvasElement;
    const w = 10, h = 200;
    const d = canvas.getContext('2d')!.getImageData(px - w / 2, py - h / 2, w, h).data;
    for (let i = 0; i < d.length; i += 4) {
      if (d[i] !== 255 || d[i + 1] !== 255 || d[i + 2] !== 255) return true;
    }
    return false;
  }, [x, y]);
}

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);
  await resetScroll(page, canvas);

  // --- Defaults: a fresh document's own resolved margins are exactly
  // 1in (96px, defaultMargin) on every side, and the panel shows that
  // real value, not a blank/zero field. ---
  await page.click('#toolbar-margins');
  await page.waitForSelector('#margins-panel:not(.hidden)');
  assert((await page.locator('#margins-left').inputValue()) === '1', 'a fresh document should show its own real 1in left margin, not blank');
  assert((await page.locator('#margins-top').inputValue()) === '1', 'a fresh document should show its own real 1in top margin, not blank');
  assert((await page.locator('#margins-right').inputValue()) === '1', 'a fresh document should show its own real 1in right margin, not blank');
  assert((await page.locator('#margins-bottom').inputValue()) === '1', 'a fresh document should show its own real 1in bottom margin, not blank');

  let state = await docState(page);
  assert(field(state, 'marginLeft') === '96', `expected marginLeft=96, got ${field(state, 'marginLeft')}`);

  // --- Setting narrower/wider margins and saving applies them. ---
  await page.fill('#margins-left', '0.5');
  await page.fill('#margins-top', '0.75');
  await page.fill('#margins-right', '1.5');
  await page.fill('#margins-bottom', '1.25');
  await page.click('#margins-save');
  await page.waitForSelector('#margins-panel.hidden', { state: 'hidden' });

  state = await docState(page);
  assert(field(state, 'marginLeft') === '48', `expected marginLeft=48 (0.5in), got ${field(state, 'marginLeft')}`);
  assert(field(state, 'marginTop') === '72', `expected marginTop=72 (0.75in), got ${field(state, 'marginTop')}`);
  assert(field(state, 'marginRight') === '144', `expected marginRight=144 (1.5in), got ${field(state, 'marginRight')}`);
  assert(field(state, 'marginBottom') === '120', `expected marginBottom=120 (1.25in), got ${field(state, 'marginBottom')}`);

  // --- Reopening the panel shows the saved values, not stale ones. ---
  await page.click('#toolbar-margins');
  await page.waitForSelector('#margins-panel:not(.hidden)');
  assert((await page.locator('#margins-left').inputValue()) === '0.5', 'reopening should show the saved left margin');
  assert((await page.locator('#margins-top').inputValue()) === '0.75', 'reopening should show the saved top margin');
  assert((await page.locator('#margins-right').inputValue()) === '1.5', 'reopening should show the saved right margin');
  assert((await page.locator('#margins-bottom').inputValue()) === '1.25', 'reopening should show the saved bottom margin');
  await page.click('#margins-close');
  await page.waitForSelector('#margins-panel.hidden', { state: 'hidden' });

  // --- The View Margins guide (a light-blue stroke rectangle at the
  // document's own margin) actually moves to the new, narrower left
  // margin (48px) -- not still drawn at the old 96px default. ---
  await page.click('#toolbar-view-margins');
  await page.waitForTimeout(150);
  assert(await regionHasInk(page, 48, 200), 'expected the View Margins guide at the new 48px left margin');
  assert(!(await regionHasInk(page, 96, 200)), 'expected no guide left over at the old 96px default left margin');

  report(errors);
  await browser.close();
})();
