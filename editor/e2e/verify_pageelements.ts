// verify_pageelements.ts drives task #84's own page numbers and
// running header/footer end to end (#pageelements-panel,
// pageelementsmodel.go's own pure logic, main.gox's own
// drawPageElements): the panel's own fields round-trip through
// ed.doc correctly, and a configured header/footer/page-number
// actually paints -- read back as real canvas pixels (there's no DOM
// text for a canvas-rendered page furniture element), the same
// approach verify_background.ts already established for a background
// image.
import { assert, docState, field, clearDoc, resetScroll, report, launchEditor } from './testkit';

// regionHasInk scans a small canvas-local rectangle centered on (x, y)
// and reports whether any pixel in it isn't pure white -- a single
// exact-pixel sample (verify_background.ts's own approach for a solid
// fill) is too fragile for antialiased text, which can leave the one
// literal pixel a TextAlign="center" FillText call lands its anchor
// point on only lightly tinted, or in a glyph's own gap.
async function regionHasInk(page: any, x: number, y: number): Promise<boolean> {
  return await page.evaluate(([px, py]: [number, number]) => {
    const canvas = document.getElementById('editor-canvas') as HTMLCanvasElement;
    const w = 120, h = 20;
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

  // US Letter (816x1056) page geometry -- see layoutmodel.go's own
  // pageSizePresets/leftMargin/pageMarginRight.
  const pageW = 816, pageH = 1056, margin = 96;
  const headerX = pageW / 2, headerY = 50;
  const footerX = pageW / 2;
  const pageNumX = pageW - margin;

  // --- Defaults: no page elements configured yet. ---
  await page.click('#toolbar-pageelements');
  await page.waitForSelector('#pageelements-panel:not(.hidden)');
  assert((await page.locator('#pageelements-position').inputValue()) === '', 'a fresh document should start with page numbers Off');
  assert((await page.locator('#pageelements-format').inputValue()) === 'n', 'a fresh document should start with the plain "1, 2, 3…" format');
  assert((await page.locator('#pageelements-header').inputValue()) === '', 'a fresh document should start with no header text');
  assert((await page.locator('#pageelements-footer').inputValue()) === '', 'a fresh document should start with no footer text');

  assert(!(await regionHasInk(page, headerX, headerY)), 'expected a plain white page with no header configured');

  // --- Setting header/footer/page-number and saving applies them. ---
  await page.fill('#pageelements-header', 'Header {page}');
  await page.fill('#pageelements-footer', 'Footer {page}');
  await page.selectOption('#pageelements-position', 'bottom-right');
  await page.selectOption('#pageelements-format', 'n-of-total');
  await page.click('#pageelements-save');
  await page.waitForSelector('#pageelements-panel.hidden', { state: 'hidden' });

  assert(await regionHasInk(page, headerX, headerY), 'expected the header to paint at the top of the page');

  // --- Reopening the panel shows the saved values, not stale ones. ---
  await page.click('#toolbar-pageelements');
  await page.waitForSelector('#pageelements-panel:not(.hidden)');
  assert((await page.locator('#pageelements-position').inputValue()) === 'bottom-right', 'reopening should show the saved page number position');
  assert((await page.locator('#pageelements-format').inputValue()) === 'n-of-total', 'reopening should show the saved page number format');
  assert((await page.locator('#pageelements-header').inputValue()) === 'Header {page}', 'reopening should show the saved header text');
  assert((await page.locator('#pageelements-footer').inputValue()) === 'Footer {page}', 'reopening should show the saved footer text');
  await page.click('#pageelements-close');
  await page.waitForSelector('#pageelements-panel.hidden', { state: 'hidden' });

  // --- The footer and page number (both near the page's own bottom
  // edge) need scrolling into view first -- the canvas's own backing
  // store only covers the visible viewport, not the whole 1056px-tall
  // page (resizeCanvas's own doc comment). Scroll down, then read
  // ed.scrollY back from #doc-state to compute exactly where the
  // page's own bottom edge now lands in canvas-local coordinates,
  // rather than guessing how far a wheel scroll actually moved it.
  await canvas.hover();
  await page.mouse.wheel(0, 900);
  await page.waitForTimeout(150);
  const state = await docState(page);
  const scrollY = parseFloat(field(state, 'scrollY')!);
  const footerY = pageH - 50 - scrollY;

  assert(await regionHasInk(page, footerX, footerY), 'expected the footer to paint at the bottom of the page');
  assert(await regionHasInk(page, pageNumX, footerY), 'expected the page number to paint at the bottom-right of the page');

  // --- Turning page numbers back Off removes it, without touching
  // the header/footer. ---
  await resetScroll(page, canvas);
  await page.click('#toolbar-pageelements');
  await page.waitForSelector('#pageelements-panel:not(.hidden)');
  await page.selectOption('#pageelements-position', '');
  await page.click('#pageelements-save');
  await page.waitForSelector('#pageelements-panel.hidden', { state: 'hidden' });

  assert(await regionHasInk(page, headerX, headerY), 'clearing the page number should not have cleared the header');

  await canvas.hover();
  await page.mouse.wheel(0, 900);
  await page.waitForTimeout(150);
  const state2 = await docState(page);
  const scrollY2 = parseFloat(field(state2, 'scrollY')!);
  const footerY2 = pageH - 50 - scrollY2;
  assert(!(await regionHasInk(page, pageNumX, footerY2)), 'expected the page number gone after switching it Off');

  report(errors);
  await browser.close();
})();
