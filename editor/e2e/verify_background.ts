// verify_background.ts drives task #82's own per-page background
// image manager end to end: the mode picker (None/Fixed/Random), the
// Add Image file picker (#background-file-input, the same hidden-
// <input type=file> trick toolbar-insert-image already uses), the
// live thumbnail list with its own Remove button, and that a Fixed
// background actually paints behind page content (backgroundmodel.go's
// coverFit/pageBackgroundHash) -- read back as a real canvas pixel,
// not just #doc-state's own backgroundMode=/backgroundImages= counters.
import { assert, docState, field, clearDoc, resetScroll, report, launchEditor } from './testkit';

function solidColorPNGBase64(page: any, color: string): Promise<string> {
  return page.evaluate((c: string) => {
    const canvas = document.createElement('canvas');
    canvas.width = 40; canvas.height = 40;
    const g = canvas.getContext('2d')!;
    g.fillStyle = c; g.fillRect(0, 0, 40, 40);
    return canvas.toDataURL('image/png').split(',')[1]!;
  }, color);
}

// pagePixel reads back the rendered RGB at a canvas-local point deep
// in a page's own margin area (nowhere near topMargin/leftMargin's
// typed-content band), so it only ever reflects the page's own white
// fill or its background image, never text/squiggle/cursor pixels.
async function pagePixel(page: any, x: number, y: number): Promise<[number, number, number]> {
  return await page.evaluate(([px, py]: [number, number]) => {
    const canvas = document.getElementById('editor-canvas') as HTMLCanvasElement;
    const ctx = canvas.getContext('2d')!;
    const d = ctx.getImageData(px, py, 1, 1).data;
    return [d[0], d[1], d[2]];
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

  // A point in the page's own right margin, comfortably below an
  // empty document's one line of content -- but still within the
  // canvas's own backing-store height, which resizeCanvas caps to the
  // browser window's available height below the toolbar, not the full
  // (US Letter, 816x1056) page height; scrolling would be needed to
  // reach the page's actual bottom edge, which this test has no need
  // to do. Outside the 96px content band on every side, so it stays
  // plain background-fill white regardless of anything else drawn on
  // the page.
  const sampleX = 780, sampleY = 400;

  let rgb = await pagePixel(page, sampleX, sampleY);
  assert(rgb[0] === 255 && rgb[1] === 255 && rgb[2] === 255, `expected a plain white page with no background configured, got rgb(${rgb})`);

  // --- Opening the panel shows its own empty state, and the mode
  // picker starts on "None" for a fresh document. ---
  await page.click('#toolbar-background');
  await page.waitForSelector('#background-panel:not(.hidden)');
  assert((await page.locator('#background-list').textContent())!.includes('No background images yet'), 'the panel should show its own empty state with no images yet');
  assert((await page.locator('#background-mode').inputValue()) === '', 'a fresh document should start on Background mode "None"');

  // --- Adding an image via the hidden file input lands it in the
  // list as a thumbnail. ---
  const redPng = await solidColorPNGBase64(page, 'rgb(220, 20, 20)');
  await page.setInputFiles('#background-file-input', {
    name: 'red.png', mimeType: 'image/png', buffer: Buffer.from(redPng, 'base64'),
  });
  await page.waitForFunction(() => {
    const m = document.getElementById('doc-state')!.textContent!.match(/ backgroundImages=(\d+)/);
    return !!m && m[1] === '1';
  }, null, { timeout: 5000 });
  assert(await page.locator('.background-item').count() === 1, 'the panel should list exactly one background image after adding one');

  // --- Switching to Fixed mode with one image in the pool actually
  // paints it behind the page content. ---
  await page.selectOption('#background-mode', 'fixed');
  await page.waitForFunction(() => document.getElementById('doc-state')!.textContent!.includes('backgroundMode=fixed'), null, { timeout: 5000 });
  let state = await docState(page);
  assert(field(state, 'backgroundMode') === 'fixed', `expected backgroundMode=fixed, got ${field(state, 'backgroundMode')}`);
  assert(field(state, 'backgroundImages') === '1', `expected backgroundImages=1, got ${field(state, 'backgroundImages')}`);

  await page.waitForFunction(([px, py]: [number, number]) => {
    const canvas = document.getElementById('editor-canvas') as HTMLCanvasElement;
    const d = canvas.getContext('2d')!.getImageData(px, py, 1, 1).data;
    return d[0] > 150 && d[1] < 100 && d[2] < 100;
  }, [sampleX, sampleY], { timeout: 5000 });
  rgb = await pagePixel(page, sampleX, sampleY);
  assert(rgb[0] > 150 && rgb[1] < 100 && rgb[2] < 100, `expected the red background image to paint behind the page, got rgb(${rgb})`);

  // --- The background is stable across an unrelated redraw (typing a
  // character then undoing it) -- backgroundImageForPage's own
  // deterministic hash, not a re-rolled random pick every repaint. ---
  await page.keyboard.press('Home');
  await page.keyboard.type('x');
  await page.keyboard.press('Control+z');
  await page.waitForTimeout(150);
  rgb = await pagePixel(page, sampleX, sampleY);
  assert(rgb[0] > 150 && rgb[1] < 100 && rgb[2] < 100, `expected the background image to still be there after an unrelated redraw, got rgb(${rgb})`);

  // --- Switching back to None removes it. ---
  await page.selectOption('#background-mode', '');
  await page.waitForFunction(([px, py]: [number, number]) => {
    const canvas = document.getElementById('editor-canvas') as HTMLCanvasElement;
    const d = canvas.getContext('2d')!.getImageData(px, py, 1, 1).data;
    return d[0] === 255 && d[1] === 255 && d[2] === 255;
  }, [sampleX, sampleY], { timeout: 5000 });
  state = await docState(page);
  assert(field(state, 'backgroundMode') === '', `expected backgroundMode= (None), got ${field(state, 'backgroundMode')}`);

  // --- Reopening the panel (mode reverted to None) still shows the
  // image in the pool -- BackgroundImages isn't cleared by switching
  // modes, only by Remove. ---
  await page.click('#background-close');
  await page.waitForSelector('#background-panel.hidden', { state: 'hidden' });
  await page.click('#toolbar-background');
  await page.waitForSelector('#background-panel:not(.hidden)');
  assert((await page.locator('#background-mode').inputValue()) === '', 'reopening the panel should reflect the mode picker\'s own current value, not a stale one');
  assert(await page.locator('.background-item').count() === 1, 'switching mode back to None should not itself remove the pooled image');

  // --- Remove clears it back to the empty state. ---
  await page.locator('.background-item button', { hasText: 'Remove' }).click();
  await page.waitForFunction(() => {
    const m = document.getElementById('doc-state')!.textContent!.match(/ backgroundImages=(\d+)/);
    return !!m && m[1] === '0';
  }, null, { timeout: 5000 });
  assert(await page.locator('.background-item').count() === 0, 'Remove should clear the image from the panel');
  assert((await page.locator('#background-list').textContent())!.includes('No background images yet'), 'the panel should show its own empty state once the last image is removed');

  await page.click('#background-close');
  await page.waitForSelector('#background-panel.hidden', { state: 'hidden' });

  report(errors);
  await browser.close();
})();
