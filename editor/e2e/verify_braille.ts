// verify_braille.ts drives task #180's own File > Export > Braille
// (.brf) end to end: with no Braille backend configured, the File
// menu item explains why instead of silently doing nothing (the same
// "Alert dialog nudges the user" shape verify_voiceover.ts's own
// toggleReadAloud check already establishes) -- there's no offline
// fallback the way Translate/Voice have one, so this is the *only*
// feedback a misconfigured deployment gets. With a (mocked)
// gojiberry/brailleserver configured, the real download comes back as
// document.brf with the mocked backend's own translated content, and
// the request sent to it carries the document's own plain text, not
// canvas-rendered formatting.
import * as fs from 'node:fs';
import { assert, clearDoc, clickCanvas, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('hello world');

  // --- With no backend configured, File > Export > Braille explains
  // why instead of attempting anything. ---
  let dialogMessage = '';
  page.once('dialog', async d => {
    dialogMessage = d.message();
    await d.accept();
  });
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-export-btn');
  await page.click('#file-menu-export-brf');
  await page.waitForTimeout(200);
  assert(dialogMessage.includes('Braille backend'), `expected a nudge to configure a Braille backend, got ${JSON.stringify(dialogMessage)}`);

  // --- Configure a (mocked) gojiberry/brailleserver. Fulfills every
  // request matching the URL, including the CORS preflight OPTIONS a
  // JSON POST triggers -- the same shape verify_canvascontextmenu.ts's
  // own translate-backend mock already uses successfully for this
  // exact JSON-POST-to-a-fake-domain case. ---
  const translateRequests: unknown[] = [];
  await page.route('**/fakebrailleserver.test/translate', async route => {
    if (route.request().method() === 'POST') {
      translateRequests.push(JSON.parse(route.request().postData() || '{}'));
    }
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ braille: ',hello world' }),
    });
  });

  await page.click('#toolbar-settings');
  await page.fill('#settings-braille-backend-url', 'https://fakebrailleserver.test');
  await page.click('#settings-save');

  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-export-btn');
  const [download] = await Promise.all([
    page.waitForEvent('download'),
    page.click('#file-menu-export-brf'),
  ]);

  assert(download.suggestedFilename() === 'document.brf',
    `suggestedFilename() = ${download.suggestedFilename()}, want document.brf`);
  const path = (await download.path())!;
  const content = fs.readFileSync(path, 'utf8');
  assert(content === ',hello world', `downloaded .brf content = ${JSON.stringify(content)}, want the mocked backend's own translated braille verbatim`);

  assert(translateRequests.length === 1, `expected exactly one /translate request, got ${translateRequests.length}`);
  const req = translateRequests[0] as { text: string };
  assert(req.text.trim() === 'hello world', `expected the request's own text to be the document's plain text "hello world" (ExportText's own trailing newline aside), got ${JSON.stringify(req.text)}`);

  // --- Reset the backend URL back to unconfigured so it doesn't leak
  // into any other test file sharing this same browser profile. ---
  await page.click('#toolbar-settings');
  await page.fill('#settings-braille-backend-url', '');
  await page.click('#settings-save');

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
