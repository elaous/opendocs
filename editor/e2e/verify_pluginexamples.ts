// verify_pluginexamples.ts drives task #104/#109's own example
// plugins (editor/examples/plugins/*.js) through the real Plugins
// panel end to end -- loading each one's own real file contents (not
// a copy pasted into this script, so the shipped files are exactly
// what gets exercised), running the command it registers, and
// asserting on what that command actually did, the same way any other
// plugin.go feature gets covered. Task #245's own multi-plugin
// support: loadPlugin no longer unloads whatever's already running, so
// by the time all three examples below have been loaded in turn, all
// three are simultaneously live -- the final block explicitly checks
// that (three separate .plugin-group sections, an earlier plugin's own
// command still runnable after a later one loads) and that unloading
// one by its own per-group button leaves the others untouched.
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

  // --- Task #245: all three plugins loaded above should still be
  // live at once, not just the most recently loaded one. ---
  const groupCount = await page.locator('.plugin-group').count();
  assert(groupCount === 3, `expected 3 loaded plugins (word-stats, straighten-quotes, clippy) still running at once, got ${groupCount}`);

  // word-stats.js was loaded first; its own command should still be
  // runnable after two more plugins loaded afterward. Close the panel
  // first -- clearDoc/typing click the canvas underneath it, which the
  // still-open modal would otherwise intercept -- then reopen it to
  // click Run.
  await page.click('#plugins-close');
  await clearDoc(page, box);
  await page.keyboard.type('one two three');
  await page.waitForTimeout(150);
  await page.click('#toolbar-plugins');
  await runCommand('Word & Reading Time Stats');
  await page.waitForFunction(() => {
    const log = document.querySelector('#plugins-log');
    return !!log && (log.textContent || '').includes('3 words');
  });
  logText = await page.locator('#plugins-log').textContent();
  assert(!!logText && logText.includes('3 words'), `expected the first-loaded plugin's own command to still work, got ${JSON.stringify(logText)}`);

  // Unloading one plugin (via its own group's Unload button) should
  // leave the other two's own groups/commands intact.
  const firstGroup = page.locator('.plugin-group').first();
  await firstGroup.locator('button', { hasText: 'Unload' }).click();
  const remainingCount = await page.locator('.plugin-group').count();
  assert(remainingCount === 2, `expected 2 plugin groups left after unloading one, got ${remainingCount}`);
  const clippyStillThere = await page.locator('#plugins-commands button', { hasText: 'Run: Ask Clippy for a Tip' }).count();
  assert(clippyStillThere === 1, 'expected clippy.js\'s own command button to survive unloading a different plugin');

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
