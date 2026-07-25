// verify_pluginexamples.ts drives task #104/#109's own example
// plugins (editor/examples/plugins/*.js) through the real Plugins
// panel end to end -- loading each one's own real file contents (not
// a copy pasted into this script, so the shipped files are exactly
// what gets exercised), running the command it registers, and
// asserting on what that command actually did, the same way any other
// plugin.go feature gets covered.
import { readFileSync } from 'fs';
import { assert, clearDoc, docState, field, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;
  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);

  const loadPlugin = async (source: string) => {
    await page.click('#toolbar-plugins');
    await page.waitForSelector('#plugins-panel:not(.hidden)');
    await page.fill('#plugins-source', source);
    await page.click('#plugins-load');
    await page.waitForFunction(() => {
      const log = document.querySelector('#plugins-log');
      return !!log && log.textContent!.includes('plugin loaded');
    });
  };

  const runCommand = async (label: string) => {
    const btn = page.locator('#plugins-commands button', { hasText: 'Run: ' + label });
    await btn.click();
  };

  // --- word-stats.js: getText()-only, reports word/char counts and a
  // reading-time estimate. ---
  await page.keyboard.type('one two three four five');
  await page.waitForTimeout(150);
  await loadPlugin(readFileSync('examples/plugins/word-stats.js', 'utf8'));
  await runCommand('Word & Reading Time Stats');
  await page.waitForFunction(() => {
    const log = document.querySelector('#plugins-log');
    return !!log && /\d+ words, \d+ characters/.test(log.textContent || '');
  });
  let logText = await page.locator('#plugins-log').textContent();
  assert(!!logText && logText.includes('5 words'), `expected the log to report "5 words", got ${JSON.stringify(logText)}`);
  await page.click('#plugins-close');

  // --- straighten-quotes.js: findReplace()-based, normalizes curly
  // quotes/dashes to their plain ASCII equivalents throughout the
  // document. ---
  await clearDoc(page, box);
  await page.keyboard.insertText('“Hello” — it’s a test…');
  await page.waitForTimeout(150);
  await loadPlugin(readFileSync('examples/plugins/straighten-quotes.js', 'utf8'));
  await runCommand('Straighten Quotes & Dashes');
  await page.waitForFunction(() => {
    const log = document.querySelector('#plugins-log');
    return !!log && /Straightened \d+ character/.test(log.textContent || '');
  });
  const state = await docState(page);
  const text = field(state, 'text')!;
  assert(text.includes('"Hello" -- it\'s a test...'), `expected straightened quotes/dashes in the document, got ${JSON.stringify(text)}`);
  assert(!text.includes('“') && !text.includes('’') && !text.includes('—'), `expected no curly quotes/em dashes left, got ${JSON.stringify(text)}`);
  await page.click('#plugins-close');

  // --- clippy.js: task #109's own fun plugin -- registers a command
  // that logs a random tip, no document effect. ---
  await clearDoc(page, box);
  await loadPlugin(readFileSync('examples/plugins/clippy.js', 'utf8'));
  await runCommand('Ask Clippy for a Tip');
  await page.waitForFunction(() => {
    const log = document.querySelector('#plugins-log');
    return !!log && log.textContent!.includes('\u{1F4CE}'); // 📎
  });
  logText = await page.locator('#plugins-log').textContent();
  assert(!!logText && logText.includes('📎'), `expected a Clippy-style tip in the log, got ${JSON.stringify(logText)}`);

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
