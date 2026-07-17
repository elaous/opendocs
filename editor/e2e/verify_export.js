// verify_export.js drives the toolbar's Export button end to end: a
// document with a heading, bold text, and a bullet item really
// downloads as document.md, and the downloaded file's own content is
// genuine Markdown -- not just that clicking the button didn't throw.
// See export.go's own doc comment for how the download itself is
// triggered (a momentarily-created <a download> element).
'use strict';

const fs = require('fs');
const { assert, clearDoc, clickCanvas, report, launchEditor } = require('./testkit');

(async () => {
  const port = process.env.PORT;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = await canvas.boundingBox();
  await clearDoc(page, box);
  await clickCanvas(canvas, 10, 10);
  await page.keyboard.type('# Heading\n');
  // Type the whole line and the bullet below it first, entirely
  // unformatted -- a newly typed character inherits the charFormat of
  // whatever precedes the cursor (see insert()'s own doc comment), so
  // toggling bold *before* typing more text would bleed the format
  // forward into everything typed afterward. Applying Control+b only
  // once, as the very last action before export, avoids that.
  await page.keyboard.type('some bold text\n- bullet item');
  await page.keyboard.press('ArrowUp');
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('ArrowRight'); // skip "some "
  // toggleSelectionFormatAllCursors is a no-op with no selection (see
  // its own doc comment) -- select "bold" via Shift+ArrowRight first.
  for (let i = 0; i < 4; i++) await page.keyboard.press('Shift+ArrowRight');
  await page.keyboard.press('Control+b');

  const [download] = await Promise.all([
    page.waitForEvent('download'),
    page.click('#toolbar-export'),
  ]);
  assert(download.suggestedFilename() === 'document.md',
    `suggestedFilename() = ${download.suggestedFilename()}, want document.md`);

  const path = await download.path();
  const content = fs.readFileSync(path, 'utf8');
  assert(content.startsWith('# Heading\n\n'), `content does not start with the heading: ${JSON.stringify(content)}`);
  assert(content.includes('some **bold** text'), `content missing bold text: ${JSON.stringify(content)}`);
  assert(content.includes('- bullet item'), `content missing bullet item: ${JSON.stringify(content)}`);

  await browser.close();
  report(errors);
})().catch(err => {
  console.error(err);
  process.exit(1);
});
