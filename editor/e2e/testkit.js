// testkit.js holds the helpers every verify_*.js e2e script shares:
// assert/docState/field for reading #doc-state (main.gox's
// updateDebugState, the only way to read a canvas-rendered document's
// state back at all), clearDoc/clickCanvas/pickFont/resetScroll/
// hasActiveClass/refocus for common interaction patterns, and
// launchEditor/report for the standard browser-launch and final
// pass/fail-summary boilerplate every script's own IIFE starts and
// ends with. Factored out so splitting the old, single ~2000-line
// verify.js into several independent, parallel-runnable files (and
// the fontserver-backed verify_fontpicker.js/verify_specialchar.js)
// doesn't leave each with its own copy to silently drift out of sync
// -- which had already happened once: verify.js's own field() grew
// special-casing for the "text"/"selStyleName"/"blockStyleName"
// fields (their values can themselves contain the " " that otherwise
// delimits #doc-state's own "key=value ..." pairs) that the other two
// scripts' copies never picked up.
'use strict';

function assert(cond, msg) {
  if (!cond) throw new Error('FAIL: ' + msg);
  console.log('ok:', msg);
}

async function docState(page) {
  return await page.locator('#doc-state').textContent();
}

// field extracts one space-delimited key=value pair out of #doc-state.
// "text"/"selStyleName"/"blockStyleName" are special-cased since their
// own values can legitimately contain spaces (document text, or a
// style name like "Heading 2") and so can't be delimited the same
// plain way the fields around them are -- each is anchored to the
// next known field's own name instead of a bare space.
function field(state, name) {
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
  const m = state.match(new RegExp(name + '=([^ ]*)'));
  return m ? m[1] : undefined;
}

async function clearDoc(page, box) {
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
async function clickCanvas(canvas, x, y) {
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
async function pickFont(page, name) {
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
async function resetScroll(page, canvas) {
  await canvas.hover();
  await page.mouse.wheel(0, -100000);
}

// hasActiveClass reports whether the element at id shows the
// pressed/on look every toggle button in this app shares (the
// toolbar's alignment buttons, the find panel's Match Case/Whole
// Word/Regex/Find-in-Selection buttons, etc.) -- updateToolbarState's
// own setActive helper (main.gox) and its find-panel equivalents all
// add/remove this same "active" class.
async function hasActiveClass(page, id) {
  return await page.locator(id).evaluate(el => el.classList.contains('active'));
}

// refocus returns keyboard focus to the hidden capture input a
// toolbar click/select just stole it from, without touching the
// canvas (which would move the cursor) -- so the next
// page.keyboard.press step acts on whatever selection/cursor state
// was already live, not a fresh click position.
async function refocus(page) {
  await page.focus('#editor-hidden-input');
}

// launchEditor opens a fresh headless Chromium instance, navigates to
// index.html (plus an optional query-string suffix, e.g.
// "?fonts=http://..."), and returns the standard bundle every
// verify_*.js script's own IIFE starts from. querySuffix must already
// include its own leading "?" when non-empty.
async function launchEditor(port, chromiumPath, querySuffix) {
  const { chromium } = require('playwright');
  const browser = await chromium.launch({ executablePath: chromiumPath, args: ['--no-sandbox'] });
  // Wide/tall enough to give the toolbar (which has grown across many
  // roadmap phases -- style/font/paragraph/zoom/image controls) real
  // headroom: a narrower or shorter viewport wraps it across more
  // rows, shrinking resizeCanvas's own available-height budget and,
  // with it, how much of the canvas hand-computed click positions can
  // assume is actually on screen.
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
  const errors = [];
  page.on('console', msg => { if (msg.type() === 'error') errors.push(msg.text()); });
  page.on('pageerror', err => errors.push(String(err)));

  await page.goto(`http://localhost:${port}/index.html${querySuffix || ''}`, { waitUntil: 'networkidle' });
  await page.waitForTimeout(800);

  const canvas = page.locator('#editor-canvas');
  return { browser, page, canvas, errors };
}

// report prints the final pass/fail summary every verify_*.js script
// ends with, ignoring "Failed to load resource" console errors (a
// 404'd favicon, the Google Fonts link unreachable in a sandboxed
// test environment) -- expected degradation, not a real application
// failure -- and sets process.exitCode so the calling `node` process
// (and so the Go test driving it) reports failure correctly.
function report(errors) {
  const realErrors = errors.filter(e => !e.includes('Failed to load resource'));
  if (realErrors.length) {
    console.error('console/page errors encountered:', realErrors);
    process.exitCode = 1;
  } else {
    console.log('\nALL CHECKS PASSED');
  }
}

module.exports = {
  assert, docState, field, clearDoc, clickCanvas, pickFont, resetScroll,
  hasActiveClass, refocus, launchEditor, report,
};
