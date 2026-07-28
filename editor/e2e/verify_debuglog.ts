// verify_debuglog.ts drives the ?debug=1 console-logging aid
// (main.gox's own updateDebugState, at the very end of the file)
// end to end: without the flag, no [doc-state] lines ever reach the
// console at all; with it, the same #doc-state string that already
// backs every other verify_*.ts script's own docState()/field() reads
// gets printed too, but only when it actually changed since the last
// print -- one line per real state transition (a keystroke, a
// formatting change), not one per redraw or an unbroken stream while
// idle. Added as a lightweight aid for manual testing (task #213-218's
// own bug reports), reusing state updateDebugState was already
// computing every redraw regardless.
import { assert, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const allErrors: string[] = [];

  // --- Without ?debug=1: no [doc-state] console output at all. ---
  {
    const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');
    const logs: string[] = [];
    page.on('console', msg => logs.push(msg.text()));

    await canvas.click({ position: { x: 10, y: 10 } });
    await page.keyboard.type('typing with no debug flag');
    await page.waitForTimeout(300);

    assert(logs.filter(l => l.includes('[doc-state]')).length === 0,
      'no ?debug=1 should mean zero [doc-state] console lines, got ' +
      logs.filter(l => l.includes('[doc-state]')).length);

    allErrors.push(...errors);
    await browser.close();
  }

  // --- With ?debug=1: real, changing lines that reflect real state,
  // and no spam while idle. launchEditor's own page.goto already
  // happens before it returns here, so a console listener attached
  // only after that (the only point one *can* be attached, since
  // launchEditor owns page creation) can legitimately miss the very
  // first, load-time line -- afterLoad is whatever's been captured by
  // the time this listener got attached, not asserted non-zero on its
  // own; what matters is that real typing afterward provably adds
  // more. ---
  {
    const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '?debug=1');
    const logs: string[] = [];
    page.on('console', msg => logs.push(msg.text()));
    const debugLines = () => logs.filter(l => l.includes('[doc-state]'));

    const afterLoad = debugLines().length;

    await canvas.click({ position: { x: 10, y: 10 } });
    await page.keyboard.type('typing with debug enabled');
    await page.waitForTimeout(300);

    const afterType = debugLines().length;
    assert(afterType > afterLoad,
      `typing should have produced new [doc-state] lines, got ${afterLoad} -> ${afterType}`);

    const last = debugLines().at(-1)!;
    assert(last.includes('text=typing with debug enabled'),
      'the most recent [doc-state] line should reflect the real typed text, got: ' + last);

    // Idle, no further edits: no new lines -- change-gated logging,
    // not a per-frame/per-tick dump.
    const beforeIdle = debugLines().length;
    await page.waitForTimeout(1000);
    const afterIdle = debugLines().length;
    assert(afterIdle === beforeIdle,
      `idle time with no state change shouldn't add lines, got ${beforeIdle} -> ${afterIdle}`);

    allErrors.push(...errors);
    await browser.close();
  }

  report(allErrors);
})();
