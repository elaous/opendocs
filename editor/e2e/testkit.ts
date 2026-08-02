// testkit.ts holds the helpers every verify_*.ts e2e script shares:
// assert/docState/field for reading #doc-state (main.gox's
// updateDebugState, the only way to read a canvas-rendered document's
// state back at all), clearDoc/clickCanvas/pickFont/resetScroll/
// hasActiveClass/refocus for common interaction patterns, and
// launchEditor/report for the standard browser-launch and final
// pass/fail-summary boilerplate every script's own IIFE starts and
// ends with. Factored out so splitting the old, single ~2000-line
// verify.js into several independent, parallel-runnable files (and
// the fontserver-backed verify_fontpicker.ts/verify_specialchar.ts)
// doesn't leave each with its own copy to silently drift out of sync
// -- which had already happened once: verify.js's own field() grew
// special-casing for the "text"/"selStyleName"/"blockStyleName"
// fields (their values can themselves contain the " " that otherwise
// delimits #doc-state's own "key=value ..." pairs) that the other two
// scripts' copies never picked up.
import { chromium, type Browser, type Locator, type Page } from 'playwright';

export function assert(cond: boolean, msg: string): void {
  if (!cond) throw new Error('FAIL: ' + msg);
  console.log('ok:', msg);
}

export async function docState(page: Page): Promise<string> {
  // #doc-state is always present once the editor's finished booting --
  // see launchEditor's own waitForTimeout below -- so a non-null
  // assertion here just states that invariant instead of pushing a
  // `string | null` through every one of this file's own callers.
  return (await page.locator('#doc-state').textContent())!;
}

// field extracts one space-delimited key=value pair out of #doc-state.
// "text"/"selStyleName"/"blockStyleName"/"imageCaption" are
// special-cased since their own values can legitimately contain
// spaces (document text, a style name like "Heading 2", or a
// user-typed caption/legend, task #158) and so can't be delimited the
// same plain way the fields around them are -- each is anchored to
// the next known field's own name instead of a bare space.
export function field(state: string, name: string): string | undefined {
  if (name === 'text') {
    const m = state.match(/^text=([\s\S]*) cursor=/);
    return m ? m[1] : undefined;
  }
  if (name === 'selStyleName') {
    const m = state.match(/ selStyleName=([\s\S]*?) selFontSize=/);
    return m ? m[1] : undefined;
  }
  if (name === 'blockStyleName') {
    const m = state.match(/ blockStyleName=([\s\S]*?) scrollY=/);
    return m ? m[1] : undefined;
  }
  if (name === 'imageCaption') {
    const m = state.match(/ imageCaption=([\s\S]*?) cursorX=/);
    return m ? m[1] : undefined;
  }
  if (name === 'formFieldValue') {
    const m = state.match(/ formFieldValue=([\s\S]*?) formFieldChecked=/);
    return m ? m[1] : undefined;
  }
  const m = state.match(new RegExp(name + '=([^ ]*)'));
  return m ? m[1] : undefined;
}

export async function clearDoc(page: Page, box: { x: number; y: number }): Promise<void> {
  await page.mouse.click(box.x + 10, box.y + 10);
  await page.keyboard.press('Control+a');
  await page.keyboard.press('Backspace');
}

// clickCanvas clicks canvas-local position (x, y) via Playwright's
// element-relative click, which scrolls the target into view first --
// unlike clearDoc/most hand-computed box.x+.../box.y+... clicks (safe
// there, since box is captured right before use and the document is
// always short at that point), typing dozens of lines grows
// #doc-state enough that the browser scrolls the page to keep the
// focused hidden input in view, silently invalidating any
// boundingBox() captured before that scroll happened.
export async function clickCanvas(canvas: Locator, x: number, y: number): Promise<void> {
  await canvas.click({ position: { x, y } });
}

// pickFont opens the Font toolbar button's picker panel, types query
// into its search box (narrowing the rendered list to just name, so
// the exact-text click below can't accidentally match a different
// entry sharing a substring), and clicks the name item -- see
// fontpicker.go's own doc comment for the panel this drives. name ===
// '' picks the "Default" entry (clears the family override), the
// panel's replacement for the old plain <select>'s blank placeholder
// option.
export async function pickFont(page: Page, name: string): Promise<void> {
  await page.click('#toolbar-fontfamily-btn');
  const query = name === '' ? 'Default' : name;
  await page.fill('#font-picker-search', query);
  await page.click(`#font-picker-list .font-picker-item:text-is("${query}")`);
}

// resetScroll wheels the editor's own internal scroll position back to
// 0. Any test that computes canvas-local Y coordinates by hand (rows
// at topMargin + rowIndex*lineHeight) must call this first: editing
// leaves ed.scrollY wherever scrollToCursor last put it -- e.g. a
// cleared document snaps to topMargin-fontSize = 80, not 0 -- which
// would silently shift every hand-computed Y by that amount.
export async function resetScroll(page: Page, canvas: Locator): Promise<void> {
  await canvas.hover();
  await page.mouse.wheel(0, -100000);
}

// hasActiveClass reports whether the element at id shows the
// pressed/on look every toggle button in this app shares (the
// toolbar's alignment buttons, the find panel's Match Case/Whole
// Word/Regex/Find-in-Selection buttons, etc.) -- updateToolbarState's
// own setActive helper (main.gox) and its find-panel equivalents all
// add/remove this same "active" class.
export async function hasActiveClass(page: Page, id: string): Promise<boolean> {
  return await page.locator(id).evaluate(el => el.classList.contains('active'));
}

// menuItem locates a button inside container by its accessible name
// (the icon+tooltip pass gave every context-menu/File-menu button a
// leading Material Symbols <span aria-hidden="true">icon_name</span>
// followed by its own label text node -- Playwright's plain :text()/
// text= selectors don't match across that element boundary the way
// they do for a single text node, even though the two nodes'
// combined textContent visibly contains the label; getByRole's own
// accessible-name computation does, and is also the more correct
// query for an icon+label button in the first place). container is
// typically a class locator scoping to one open menu, e.g.
// page.locator('.canvas-contextmenu'). exact: true because every
// caller already passes a full, literal label -- without it, a label
// that's a substring of another one in the same menu (e.g. "Clear" vs.
// "Clear Formatting") resolves to both and throws a strict-mode
// violation instead of picking either.
export function menuItem(container: Locator, name: string): Locator {
  return container.getByRole('button', { name, exact: true });
}

// refocus returns keyboard focus to the hidden capture input a
// toolbar click/select just stole it from, without touching the
// canvas (which would move the cursor) -- so the next
// page.keyboard.press step acts on whatever selection/cursor state
// was already live, not a fresh click position.
export async function refocus(page: Page): Promise<void> {
  await page.focus('#editor-hidden-input');
}

export interface LaunchedEditor {
  browser: Browser;
  page: Page;
  canvas: Locator;
  errors: string[];
}

// launchEditor opens a fresh headless Chromium instance, navigates to
// index.html (plus an optional query-string suffix, e.g.
// "?fonts=http://..."), and returns the standard bundle every
// verify_*.ts script's own IIFE starts from. querySuffix must already
// include its own leading "?" when non-empty.
export async function launchEditor(port: string, chromiumPath: string, querySuffix: string): Promise<LaunchedEditor> {
  const browser = await chromium.launch({
    executablePath: chromiumPath,
    // --use-fake-device-for-media-stream/--use-fake-ui-for-media-stream
    // (task #117) make navigator.mediaDevices.getUserMedia resolve
    // instantly with a synthetic audio track instead of prompting for
    // a real permission grant or real hardware -- neither exists in
    // this headless sandbox. Harmless for every other script: nothing
    // else here touches microphone/camera APIs at all.
    args: ['--no-sandbox', '--use-fake-device-for-media-stream', '--use-fake-ui-for-media-stream'],
  });
  // Wide/tall enough to give the toolbar (which has grown across many
  // roadmap phases -- style/font/paragraph/zoom/image controls) real
  // headroom: a narrower or shorter viewport wraps it across more
  // rows, shrinking resizeCanvas's own available-height budget and,
  // with it, how much of the canvas hand-computed click positions can
  // assume is actually on screen.
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
  // Playwright's own per-action default (30000ms) is tuned for one
  // Chromium instance running alone -- CI runs this script as one of
  // up to ~43 concurrently-launched instances (editor_test.go's own
  // 40-script parallel batch plus the sibling t.Parallel() top-level
  // e2e tests, all sharing one Go `-parallel` gate and, underneath
  // that, this runner's own small core count), and a real, reproducible
  // pattern of CI-only (not locally reproducible on quieter hardware)
  // "element not visible"/timeout failures across otherwise-unrelated
  // scripts -- a different handful each run -- matches CPU contention
  // among those instances outrunning that fixed budget, not a bug in
  // any one script. Doubling it buys real headroom under that
  // contention without touching the already-settled "why isn't this
  // just serial" concurrency decision (see editorE2EScripts' own doc
  // comment in editor_test.go for that investigation) -- a slow local
  // run still finishes in well under 60s per action either way, so this
  // only matters when CI's own contention is real.
  page.setDefaultTimeout(60000);
  const errors: string[] = [];
  page.on('console', msg => { if (msg.type() === 'error') errors.push(msg.text()); });
  page.on('pageerror', err => errors.push(String(err)));

  await page.goto(`http://localhost:${port}/index.html${querySuffix || ''}`, { waitUntil: 'networkidle' });
  await page.waitForTimeout(800);

  const canvas = page.locator('#editor-canvas');
  return { browser, page, canvas, errors };
}

// report prints the final pass/fail summary every verify_*.ts script
// ends with, ignoring "Failed to load resource" console errors (a
// 404'd favicon, say) -- expected degradation, not a real application
// failure -- and sets process.exitCode so the calling `bun` process
// (and so the Go test driving it) reports failure correctly. The
// fonts are no longer part of that expected-degradation list since
// task #173 vendored them locally under assets/fonts/ -- a failed
// fetch there is a real bug (a bad path, a missing file), not a
// sandboxed test environment's own lack of internet access the way a
// Google-hosted stylesheet's own unreachability used to be.
export function report(errors: string[]): void {
  const realErrors = errors.filter(e => !e.includes('Failed to load resource'));
  if (realErrors.length) {
    console.error('console/page errors encountered:', realErrors);
    process.exitCode = 1;
  } else {
    console.log('\nALL CHECKS PASSED');
  }
}
