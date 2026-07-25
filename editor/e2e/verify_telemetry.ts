// verify_telemetry.ts drives task #178's own opt-in, command-only
// telemetry end to end: mocks the configured collector's own
// /telemetry endpoint via page.route (the same "mock the backend, not
// the UI" approach verify_saveerror.ts/verify_fetchtimeout.ts already
// take) and asserts three things a payload-inspection-free UI test
// couldn't -- (1) configuring a backend URL alone never sends
// anything, the checkbox itself is the real opt-in; (2) once actually
// opted in, firing a keyboard-shortcut command (Ctrl+B) and waiting
// past one flush interval produces exactly the "commands: {bold: N}"
// shape, nothing else; (3) the payload never contains the document's
// own text, proving the hard allowlist (editor/telemetry.Commands),
// not just caller discipline, is what keeps content out.
import { assert, clearDoc, clickCanvas, launchEditor, refocus, report, resetScroll } from './testkit';

async function waitFor(predicate: () => boolean, timeoutMs: number, intervalMs = 250): Promise<void> {
  const start = Date.now();
  while (Date.now() - start < timeoutMs) {
    if (predicate()) return;
    await new Promise(resolve => setTimeout(resolve, intervalMs));
  }
  throw new Error(`timed out after ${timeoutMs}ms waiting for condition`);
}

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;

  // Fulfills every request matching the URL, including the CORS
  // preflight OPTIONS a JSON POST triggers -- falling the preflight
  // back to the real network (a nonexistent test domain) would fail
  // it and, with it, the POST that depends on it passing. Only a real
  // POST's own body is recorded; the same shape
  // verify_canvascontextmenu.ts's own translate-backend mock already
  // uses successfully for this exact JSON-POST-to-a-fake-domain case.
  const requests: any[] = [];
  await page.route('**/telemetrycollector.test/telemetry', async route => {
    if (route.request().method() === 'POST') {
      requests.push(JSON.parse(route.request().postData() || '{}'));
    }
    await route.fulfill({ status: 200, contentType: 'application/json', body: '{}' });
  });

  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('a very secret sentence nobody should ever see leave this browser');
  await resetScroll(page, canvas);

  // --- Configure a collector URL but leave the opt-in checkbox
  // unchecked -- applyTelemetryConfig never arms the flush timer
  // unless both TelemetryEnabled and TelemetryBackendURL are set, so
  // firing a real command here should produce zero requests, not just
  // eventually-zero after some wait. ---
  await page.click('#toolbar-settings');
  await page.fill('#settings-telemetry-backend-url', 'https://telemetrycollector.test');
  await page.click('#settings-save');
  await refocus(page); // closing the panel leaves focus off #editor-hidden-input

  await page.keyboard.press('Control+b'); // CommandBold, via runCommand
  await page.waitForTimeout(500);
  assert(requests.length === 0, `expected zero telemetry requests with the checkbox unchecked, got ${requests.length}`);

  // --- Now actually opt in. ---
  await page.click('#toolbar-settings');
  await page.check('#settings-telemetry-enabled');
  await page.click('#settings-save');
  await refocus(page);

  // Ctrl+B twice (bold on, bold off) and one Ctrl+Z (undo) -- three
  // command firings total, two distinct identifiers.
  await page.keyboard.press('Control+b');
  await page.keyboard.press('Control+b');
  await page.keyboard.press('Control+z');

  // telemetryFlushIntervalMs (telemetry_wiring.go) is 20s -- wait
  // comfortably past it for the self-rescheduling timer to actually
  // fire and flush.
  await waitFor(() => requests.length >= 1, 25000);

  const payload = requests[0];
  assert(typeof payload === 'object' && payload !== null, `expected a JSON object payload, got ${JSON.stringify(payload)}`);
  assert(typeof payload.commands === 'object', `expected payload.commands to be an object, got ${JSON.stringify(payload)}`);
  assert(payload.commands.bold === 2, `expected payload.commands.bold === 2, got ${JSON.stringify(payload.commands)}`);
  assert(payload.commands.undo === 1, `expected payload.commands.undo === 1, got ${JSON.stringify(payload.commands)}`);
  assert(typeof payload.intervalStart === 'string' && typeof payload.intervalEnd === 'string',
    `expected string intervalStart/intervalEnd, got ${JSON.stringify(payload)}`);

  // --- The hard allowlist, not caller discipline, is what keeps
  // content out -- confirm the actual wire bytes never contain the
  // document's own text, any document id, or a raw keystroke. ---
  const raw = JSON.stringify(payload);
  assert(!raw.includes('secret sentence'), `telemetry payload leaked document content: ${raw}`);
  assert(!('documentId' in payload) && !('docId' in payload) && !('text' in payload) && !('selection' in payload) && !('user' in payload),
    `telemetry payload had a field beyond intervalStart/intervalEnd/commands: ${raw}`);
  assert(Object.keys(payload).sort().join(',') === 'commands,intervalEnd,intervalStart',
    `expected payload's only top-level keys to be commands/intervalEnd/intervalStart, got ${raw}`);

  // --- Reset to leave global config as found, matching every other
  // e2e script's own convention. ---
  await page.click('#toolbar-settings');
  await page.uncheck('#settings-telemetry-enabled');
  await page.fill('#settings-telemetry-backend-url', '');
  await page.click('#settings-save');

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
