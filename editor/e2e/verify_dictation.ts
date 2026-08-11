// verify_dictation.ts drives task #117's own Dictation end to end:
// the toolbar toggle (#toolbar-dictate) records the fake microphone
// track headless Chromium's own --use-fake-device-for-media-stream
// flag provides (testkit.ts's own launchEditor), and Stop transcribes
// whatever was captured through a configured Voice backend, inserting
// the result at the cursor. The real whisper.cpp-backed
// gojiberry/voiceserver isn't reachable from this sandboxed suite (and
// a synthetic fake audio track has no real speech in it to recognize
// even if it were), so /transcribe is mocked via page.route the same
// way verify_voiceover.ts's own /speak mock stands in for Piper --
// this only exercises OpenDocs's own capture/resample/encode/insert
// pipeline, not whisper.cpp's real recognition accuracy.
import { assert, docState, field, clearDoc, clickCanvas, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;

  // --- With no backend configured, the toolbar button explains why
  // instead of silently doing nothing (same nudge Read Aloud gives). ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  let dialogMessage = '';
  page.once('dialog', async d => {
    dialogMessage = d.message();
    await d.accept();
  });
  await page.click('#toolbar-dictate');
  await page.waitForTimeout(200);
  assert(dialogMessage.includes('Voice backend'), `expected a nudge to configure a Voice backend, got ${JSON.stringify(dialogMessage)}`);

  // --- Configure a (mocked) backend. ---
  let transcribeCalls = 0;
  await page.route('**/fakevoiceserver.test/transcribe', async route => {
    transcribeCalls++;
    await route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify({ text: 'hello from dictation' }) });
  });
  await page.click('#toolbar-settings');
  await page.fill('#settings-voice-backend-url', 'https://fakevoiceserver.test');
  await page.click('#settings-save');

  // --- Start dictation: the toolbar button flips to its own
  // "recording" state (mic access granted instantly against the fake
  // device, no real permission prompt in this sandbox). ---
  await page.click('#toolbar-dictate');
  await page.waitForFunction(() => document.getElementById('toolbar-dictate')!.classList.contains('active'));
  assert((await page.locator('#toolbar-dictate-icon').textContent()) === 'stop',
    'the toolbar icon should swap to "stop" while recording');

  // Let the fake device's own synthetic track feed a few
  // onaudioprocess callbacks before stopping, so there's really
  // something (even if not real speech) to resample/encode/upload.
  await page.waitForTimeout(500);

  // --- Stop: the toolbar reverts immediately, and the mocked
  // transcription lands at the cursor a moment later. ---
  await page.click('#toolbar-dictate');
  await page.waitForFunction(() => !document.getElementById('toolbar-dictate')!.classList.contains('active'));
  assert((await page.locator('#toolbar-dictate-icon').textContent()) === 'mic',
    'the toolbar icon should revert once stopped');

  await page.waitForFunction(() => {
    const s = document.getElementById('doc-state')!.textContent || '';
    return /text=hello from dictation/.test(s);
  }, null, { timeout: 15000 });
  const state = await docState(page);
  assert(field(state, 'text') === 'hello from dictation', `expected the mocked transcription inserted at the cursor, got ${JSON.stringify(field(state, 'text'))}`);
  assert(transcribeCalls === 1, `expected exactly one /transcribe call, got ${transcribeCalls}`);

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
