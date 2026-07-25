// compose_roundtrip.js drives the real docker-compose.yml stack end to
// end: opens the nginx-served client (the "editor" service, :8888),
// points its Storage backend at the real docstore container (:8090)
// over the compose network's own published ports (never a container-
// internal hostname -- see docker-compose.yml's own top comment for
// why), types a document, waits for a real save to actually reach
// docstore, reloads the page, and confirms the text survived --
// proving a document really round-trips through docstore's HTTP API
// from a real headless browser hitting the real nginx-served client,
// not the in-process httptest.Server + mocked-at-the-browser-layer
// coverage every other e2e script here settles for (see
// docs/ROADMAP.md's own "Real, multi-service integration tests" entry
// for why that distinction matters). compose_test.go (Go) is what
// actually brings the stack up/down around this script.
const { chromium } = require('playwright');

(async () => {
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM;
  const editorPort = process.env.EDITOR_PORT || '8888';
  const docstorePort = process.env.DOCSTORE_PORT || '8090';

  const browser = await chromium.launch({ executablePath: chromiumPath, args: ['--no-sandbox'] });
  const page = await browser.newPage();
  const errors = [];
  page.on('pageerror', err => errors.push(String(err)));
  page.on('console', msg => { if (msg.type() === 'error') errors.push(msg.text()); });

  await page.goto(`http://localhost:${editorPort}/index.html`, { waitUntil: 'networkidle' });
  await page.waitForSelector('#editor-canvas');
  await page.waitForTimeout(800); // wasm boot, same settle time launchEditor's own doc comment budgets

  const marker = 'compose integration ' + Date.now();

  await page.click('#toolbar-settings');
  await page.selectOption('#settings-storage-backend', 'remote');
  await page.fill('#settings-storage-remote-url', `http://localhost:${docstorePort}`);
  await page.click('#settings-save');

  const canvas = page.locator('#editor-canvas');
  const box = await canvas.boundingBox();
  await canvas.click({ position: { x: 10, y: 10 } });
  await page.keyboard.press('Control+a');
  await page.keyboard.press('Backspace');
  await page.keyboard.type(marker);

  await page.waitForFunction(
    () => document.getElementById('save-status').textContent === 'Saved',
    null, { timeout: 15000 },
  );

  // Confirm directly against docstore's own HTTP API (not just the
  // UI's own optimistic "Saved" status) that the bytes genuinely
  // landed there -- the whole point of this test over the mocked
  // page.route coverage every other save-related e2e script settles
  // for.
  const stored = await page.evaluate(async (port) => {
    const resp = await fetch(`http://localhost:${port}/docs/default`);
    if (!resp.ok) return null;
    return await resp.text();
  }, docstorePort);
  if (!stored || !stored.includes(marker)) {
    console.error(`expected docstore's own /docs/default to contain the typed marker, got: ${JSON.stringify(stored)}`);
    process.exit(1);
  }
  console.log('ok: document actually persisted to the real docstore container over the compose network');

  // Reload and confirm the client reads it back from the same real
  // backend, completing the round trip.
  await page.reload({ waitUntil: 'networkidle' });
  await page.waitForSelector('#editor-canvas');
  await page.waitForTimeout(800);
  const state = await page.locator('#doc-state').textContent();
  if (!state || !state.includes(`text=${marker}`)) {
    console.error(`expected a reload to restore the marker text from docstore, got #doc-state: ${JSON.stringify(state)}`);
    process.exit(1);
  }
  console.log('ok: a reload restored the document from docstore, completing the round trip');

  await browser.close();

  const realErrors = errors.filter(e => !e.includes('Failed to load resource'));
  if (realErrors.length) {
    console.error('console/page errors encountered:', realErrors);
    process.exit(1);
  }
  console.log('ALL CHECKS PASSED');
})().catch(err => {
  console.error(err);
  process.exit(1);
});
