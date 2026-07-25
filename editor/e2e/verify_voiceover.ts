// verify_voiceover.ts drives task #116's own Read Aloud end to end:
// the toolbar toggle (#toolbar-readaloud) speaks the current
// selection when there is one, else the whole document; a configured
// ed.config.VoiceBackendURL is required first (an Alert dialog nudges
// otherwise); and clicking again while playing stops it. The real
// Piper-backed gojiberry/voiceserver isn't reachable from this
// sandboxed suite, so /speak is mocked via page.route the same way
// verify_canvascontextmenu.ts's own configured-Translate-backend case
// already mocks /translate -- this only exercises OnDesign's own
// request-shape/response-handling, not Piper's real audio quality.
import { assert, clearDoc, clickCanvas, launchEditor, report } from './testkit';

// A minimal-but-real 16-bit PCM mono WAV: 1 second of silence at
// 8000Hz, so the mocked /speak response gives the <audio> element
// real duration to play (and be stopped mid-playback) rather than a
// zero-length clip that could fire "ended" the instant play() starts,
// which would make the manual-stop assertion below racy.
function silentWavBuffer(seconds: number, sampleRate: number): Buffer {
  const dataSize = seconds * sampleRate * 2;
  const buf = Buffer.alloc(44 + dataSize);
  buf.write('RIFF', 0);
  buf.writeUInt32LE(36 + dataSize, 4);
  buf.write('WAVE', 8);
  buf.write('fmt ', 12);
  buf.writeUInt32LE(16, 16);
  buf.writeUInt16LE(1, 20);
  buf.writeUInt16LE(1, 22);
  buf.writeUInt32LE(sampleRate, 24);
  buf.writeUInt32LE(sampleRate * 2, 28);
  buf.writeUInt16LE(2, 32);
  buf.writeUInt16LE(16, 34);
  buf.write('data', 36);
  buf.writeUInt32LE(dataSize, 40);
  return buf; // the PCM data itself is left zeroed -- silence
}

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;

  // --- With no backend configured, the toolbar button explains why
  // instead of silently doing nothing. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('Hello world');
  let dialogMessage = '';
  page.once('dialog', async d => {
    dialogMessage = d.message();
    await d.accept();
  });
  await page.click('#toolbar-readaloud');
  await page.waitForTimeout(200);
  assert(dialogMessage.includes('Voice backend'), `expected a nudge to configure a Voice backend, got ${JSON.stringify(dialogMessage)}`);

  // --- Configure a (mocked) backend. ---
  let speakRequests: string[] = [];
  await page.route('**/fakevoiceserver.test/speak', async route => {
    const body = JSON.parse(route.request().postData() || '{}');
    speakRequests.push(body.text);
    await route.fulfill({ status: 200, contentType: 'audio/wav', body: silentWavBuffer(1, 8000) });
  });
  await page.click('#toolbar-settings');
  await page.fill('#settings-voice-backend-url', 'https://fakevoiceserver.test');
  await page.click('#settings-save');

  // --- No selection: reads the whole document. ---
  await page.click('#toolbar-readaloud');
  await page.waitForFunction(() => {
    const el = document.getElementById('voiceover-audio') as HTMLAudioElement;
    return el.src.startsWith('blob:');
  });
  assert(speakRequests.length === 1 && speakRequests[0] === 'Hello world',
    `expected /speak called once with the whole document text, got ${JSON.stringify(speakRequests)}`);
  assert(await page.locator('#toolbar-readaloud').evaluate(el => el.classList.contains('active')),
    'the toolbar button should show its own "playing" state once speech starts');
  assert((await page.locator('#toolbar-readaloud-icon').textContent()) === 'stop',
    'the toolbar icon should swap to "stop" while playing');

  // --- Clicking again mid-playback stops it. ---
  await page.click('#toolbar-readaloud');
  await page.waitForTimeout(150);
  assert(!(await page.locator('#toolbar-readaloud').evaluate(el => el.classList.contains('active'))),
    'the toolbar button should drop its own "playing" state once stopped');
  assert((await page.locator('#toolbar-readaloud-icon').textContent()) === 'record_voice_over',
    'the toolbar icon should revert once stopped');
  assert(await page.evaluate(() => (document.getElementById('voiceover-audio') as HTMLAudioElement).paused),
    'the audio element should actually be paused, not just the toolbar UI');

  // --- With a selection, only the selection is read. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('Hello world');
  await page.keyboard.press('Home');
  for (let i = 0; i < 5; i++) await page.keyboard.press('Shift+ArrowRight'); // select "Hello"
  await page.click('#toolbar-readaloud');
  for (let i = 0; i < 20 && speakRequests.length < 2; i++) await page.waitForTimeout(100);
  assert(speakRequests.length === 2 && speakRequests[1] === 'Hello',
    `expected /speak's second call to carry just the selection "Hello", got ${JSON.stringify(speakRequests)}`);

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
