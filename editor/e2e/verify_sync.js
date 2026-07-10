// verify_sync.js drives OnDesign's CRDT collaboration end to end: two
// separate, storage-isolated browser contexts (so the *only* channel
// between them is the sync relay, never shared localStorage) open the
// same editor URL with the same ?sync= param, and an edit in one
// (including a Markdown-shortcut block-kind conversion) must appear in
// the other purely through gojiberry/syncserver's POST/GET relay. Run
// via sync_e2e_test.go (`go test`), which starts both the editor's
// HTTP file server and a real syncserver.Server, passing their
// addresses in PORT/SYNC_URL; see that file for how this gets invoked
// and skipped when node/playwright/chromium aren't available.
const { chromium } = require('playwright');

const port = process.env.PORT;
const syncURL = process.env.SYNC_URL;
const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM || '/opt/pw-browsers/chromium';

function assert(cond, msg) {
  if (!cond) throw new Error('FAIL: ' + msg);
  console.log('ok:', msg);
}

async function docState(page) {
  return await page.locator('#doc-state').textContent();
}

function field(state, name) {
  if (name === 'text') {
    const m = state.match(/^text=([\s\S]*) cursor=/);
    return m ? m[1] : undefined;
  }
  const m = state.match(new RegExp(name + '=([^ ]*)'));
  return m ? m[1] : undefined;
}

// waitForField polls page's #doc-state (the sync tick runs on its own
// 1.2s timer inside the page, not something a test action can force to
// completion the way a click/keypress can) until field(state, name)
// satisfies want, or fails the whole run once timeoutMs elapses.
async function waitForField(page, name, want, timeoutMs = 8000) {
  const start = Date.now();
  let last;
  while (Date.now() - start < timeoutMs) {
    const state = await docState(page);
    last = field(state, name);
    if (want(last)) return last;
    await page.waitForTimeout(200);
  }
  throw new Error(`FAIL: timed out waiting for ${name}, last value: ${JSON.stringify(last)}`);
}

(async () => {
  const browser = await chromium.launch({ executablePath: chromiumPath, args: ['--no-sandbox'] });
  const errors = [];

  // Separate contexts, not just separate pages/tabs: newPage() alone
  // would still share the same origin's localStorage, letting the
  // "Welcome to OnDesign" seed or a saved doc leak between them
  // outside of the sync relay this test means to exercise.
  const contextA = await browser.newContext({ viewport: { width: 900, height: 700 } });
  const contextB = await browser.newContext({ viewport: { width: 900, height: 700 } });
  const pageA = await contextA.newPage();
  const pageB = await contextB.newPage();
  for (const p of [pageA, pageB]) {
    p.on('console', msg => { if (msg.type() === 'error') errors.push(msg.text()); });
    p.on('pageerror', err => errors.push(String(err)));
  }

  const url = `http://localhost:${port}/index.html?sync=${encodeURIComponent(syncURL)}`;
  await pageA.goto(url, { waitUntil: 'networkidle' });
  await pageB.goto(url, { waitUntil: 'networkidle' });
  await pageA.waitForTimeout(800);
  await pageB.waitForTimeout(800);

  // Both start blank -- loadDocument skips the demo welcome text
  // whenever ?sync= is set, so there's no "Welcome to OnDesign" seed
  // from either side to confuse this test's assertions with.
  let stateA = await docState(pageA);
  let stateB = await docState(pageB);
  assert(field(stateA, 'text') === '', 'page A starts blank (no welcome text) with sync enabled');
  assert(field(stateB, 'text') === '', 'page B starts blank (no welcome text) with sync enabled');

  // --- An edit in A appears in B, purely via the relay ---
  const boxA = await pageA.locator('#editor-canvas').boundingBox();
  await pageA.mouse.click(boxA.x + 10, boxA.y + 10);
  await pageA.keyboard.type('hello from A');

  const bText = await waitForField(pageB, 'text', v => v === 'hello from A');
  assert(bText === 'hello from A', 'B received A\'s edit through the sync relay, got: ' + JSON.stringify(bText));

  // --- B's own edit (a new line) merges in alongside A's, not over it ---
  const boxB = await pageB.locator('#editor-canvas').boundingBox();
  await pageB.mouse.click(boxB.x + 10, boxB.y + 10);
  await pageB.keyboard.press('End');
  await pageB.keyboard.press('Enter');
  await pageB.keyboard.type('hello from B');

  const aText = await waitForField(pageA, 'text', v => v === 'hello from A\nhello from B');
  assert(aText === 'hello from A\nhello from B', 'A received B\'s new line, both edits survived, got: ' + JSON.stringify(aText));

  // --- A Markdown-shortcut block-kind conversion on one side syncs to the other ---
  await pageA.keyboard.press('Control+a');
  await pageA.keyboard.press('Backspace');
  await pageA.keyboard.type('# Shared Heading');

  const bBlocks = await waitForField(pageB, 'blocks', v => v === 'heading1');
  assert(bBlocks === 'heading1', 'B saw A\'s "# " Markdown-shortcut conversion to heading1, got blocks=' + bBlocks);
  const bText2 = await waitForField(pageB, 'text', v => v === 'Shared Heading');
  assert(bText2 === 'Shared Heading', 'B saw the heading\'s text (trigger consumed), got: ' + JSON.stringify(bText2));

  // Resource-load failures (a 404'd favicon, the Google Fonts link
  // unreachable in a sandboxed test environment) are not application
  // errors -- the app is built to degrade to fallback fonts. Real app
  // failures surface as pageerror/console.error with their own text.
  const realErrors = errors.filter(e => !e.includes('Failed to load resource'));
  if (realErrors.length) {
    console.error('console/page errors encountered:', realErrors);
    process.exitCode = 1;
  } else {
    console.log('\nALL CHECKS PASSED');
  }
  await browser.close();
})().catch(e => { console.error(e); process.exit(1); });
