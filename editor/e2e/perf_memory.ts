// perf_memory.ts drives a long, realistic edit/undo/clear cycle
// against the running editor and samples the page's own JS heap size
// (performance.memory.usedJSHeapSize -- Chrome-only, non-standard, but
// Playwright's bundled Chromium qualifies) at regular intervals
// throughout, forcing a real GC pass first (via window.gc(), only
// callable because this script's own Chromium launch adds
// --js-flags=--expose-gc) so transient garbage doesn't show up as
// apparent growth. Unlike every other verify_*.ts script here, this
// doesn't assert a fixed pass/fail expectation about the document or
// UI -- see perf_test.go's own BenchmarkMemoryGrowth for what happens
// with the RESULT: bytes-of-growth-per-iteration number and the full
// sample curve this prints.
//
// Mirrors gojiberry/examples/domrt-bench's own e2e/bench.js pattern (a
// dedicated non-verify_*.ts script that reports one RESULT: line
// instead of asserting pass/fail) but samples heap growth over a
// scripted UI sequence instead of timing a single patch call -- see
// ROADMAP.md's own "Performance/memory-leak testing" entry for why: the
// thing being measured (real WASM heap growth over a long-lived
// session) only exists once the wasm module is actually running in a
// real browser, so a native Go benchmark can't compute it directly.
//
// Deliberately not using testkit.ts's own launchEditor: this is the
// one script in this directory that needs a non-default Chromium
// launch flag (--js-flags=--expose-gc, to make window.gc() callable at
// all), and adding that to launchEditor's own fixed arg list would
// affect every other verify_*.ts script for no reason.
import { chromium } from 'playwright';
import { clearDoc, docState, field } from './testkit';

const port = process.env.PORT!;
const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
const iterations = parseInt(process.env.PERF_ITERATIONS || '300', 10);
const sampleEvery = parseInt(process.env.PERF_SAMPLE_EVERY || '10', 10);

(async () => {
  const browser = await chromium.launch({
    executablePath: chromiumPath,
    args: ['--no-sandbox', '--js-flags=--expose-gc'],
  });
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
  const errors: string[] = [];
  page.on('console', msg => { if (msg.type() === 'error') errors.push(msg.text()); });
  page.on('pageerror', err => errors.push(String(err)));

  await page.goto(`http://localhost:${port}/index.html`, { waitUntil: 'networkidle' });
  await page.waitForTimeout(800);

  const canvas = page.locator('#editor-canvas');
  const box = (await canvas.boundingBox())!;

  // Two window.gc() passes with a short pause between them: a single
  // pass, tried first, still showed a few hundred KB of noise between
  // otherwise-identical back-to-back samples under manual testing --
  // window.gc() only requests a collection, it doesn't block until
  // everything's actually been swept.
  const sampleHeap = async (): Promise<number> => {
    return await page.evaluate(async () => {
      const w = window as unknown as { gc: () => void };
      w.gc();
      await new Promise(r => setTimeout(r, 50));
      w.gc();
      return (performance as unknown as { memory: { usedJSHeapSize: number } }).memory.usedJSHeapSize;
    });
  };

  const samples: number[] = [];
  samples.push(await sampleHeap());

  for (let i = 0; i < iterations; i++) {
    // Type a full sentence (one coalesced undo step per undo.go's own
    // 700ms grouping window, since these keystrokes land well within
    // it), undo it away, then clear again as a safety net -- the
    // document's own text is back to empty at the end of every
    // iteration either way, so any heap growth this measures reflects
    // real leaks (unreleased listeners, an unbounded undo/version
    // stack) rather than legitimate growth from more content existing.
    await clearDoc(page, box);
    await page.keyboard.type('The quick brown fox jumps over the lazy dog.');
    await page.keyboard.press('Control+z');
    await clearDoc(page, box);

    if ((i + 1) % sampleEvery === 0) {
      samples.push(await sampleHeap());
    }
  }

  const state = await docState(page);
  if (field(state, 'text') !== '') {
    console.error('document not empty at end of run:', JSON.stringify(field(state, 'text')));
    process.exit(1);
  }

  const realErrors = errors.filter(e => !e.includes('Failed to load resource'));
  if (realErrors.length) {
    console.error('console/page errors encountered:', realErrors);
    process.exit(1);
  }

  console.log('heap samples (bytes):', JSON.stringify(samples));
  const growthPerIteration = (samples[samples.length - 1]! - samples[0]!) / iterations;
  console.log('RESULT:' + growthPerIteration);

  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
