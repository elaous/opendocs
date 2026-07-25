// verify_print.ts drives task #93's Print support end to end: the
// File menu's own Print… item (print.go) generates the current
// document as a real PDF (export/pdf.go's own pipeline, already
// exercised by verify_export.ts's own PDF case) and opens it in a new
// tab -- window.open is stubbed to capture the URL rather than letting
// headless Chromium try to spawn a real popup tab, the same technique
// verify_canvascontextmenu.ts's own Open Link case already uses.
import { assert, clearDoc, clickCanvas, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('Printable content');
  await page.waitForTimeout(150);

  await page.evaluate(() => {
    (window as unknown as { __printedURL: string | null }).__printedURL = null;
    window.open = (url?: string | URL) => {
      (window as unknown as { __printedURL: string | null }).__printedURL = String(url);
      return null;
    };
  });

  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-print');
  await page.waitForFunction(() => (window as unknown as { __printedURL: string | null }).__printedURL !== null);

  const url = await page.evaluate(() => (window as unknown as { __printedURL: string }).__printedURL);
  assert(url.startsWith('blob:'), `Print should open a blob: object URL, got ${JSON.stringify(url)}`);

  const isPDF = await page.evaluate(async (u: string) => {
    const resp = await fetch(u);
    const buf = await resp.arrayBuffer();
    return new TextDecoder().decode(new Uint8Array(buf.slice(0, 5))) === '%PDF-';
  }, url);
  assert(isPDF, 'the opened blob should be a real PDF (starts with the %PDF- magic bytes)');

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
