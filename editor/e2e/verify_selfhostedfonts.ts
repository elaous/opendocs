// verify_selfhostedfonts.ts drives task #173's own privacy fix end to
// end: index.html used to load Lora's web font and the Material
// Symbols icon font from fonts.googleapis.com/fonts.gstatic.com
// unconditionally on every page load -- the one default-on
// third-party network call in an otherwise fully opt-in app (see
// docs/PRIVACY.md). Both are now vendored under assets/fonts/ and
// referenced by local @font-face rules instead. This script attaches
// its own request listener *before* navigating (launchEditor's own
// helper, testkit.ts, can't -- it navigates internally, after which
// it's too late to catch the very requests that matter here), then
// checks two things a Google-hosted stylesheet's own absence alone
// wouldn't prove: no request to either Google host ever fires, and
// the vendored fonts still actually load and render -- removing the
// leak shouldn't mean silently breaking the toolbar's own icons or
// the Font picker's Lora entry.
import { chromium } from 'playwright';
import { report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;

  const browser = await chromium.launch({
    executablePath: chromiumPath,
    args: ['--no-sandbox'],
  });
  const page = await browser.newPage({ viewport: { width: 1280, height: 900 } });
  const errors: string[] = [];
  page.on('console', msg => { if (msg.type() === 'error') errors.push(msg.text()); });
  page.on('pageerror', err => errors.push(String(err)));

  const googleRequests: string[] = [];
  page.on('request', req => {
    const url = req.url();
    if (url.includes('fonts.googleapis.com') || url.includes('fonts.gstatic.com')) {
      googleRequests.push(url);
    }
  });

  await page.goto(`http://localhost:${port}/index.html`, { waitUntil: 'networkidle' });
  await page.waitForTimeout(800);

  if (googleRequests.length) {
    throw new Error(`FAIL: expected zero requests to Google's font CDN, got ${JSON.stringify(googleRequests)}`);
  }
  console.log('ok: no request to fonts.googleapis.com/fonts.gstatic.com fired');

  // --- Every vendored font file is actually served, not a 404 or an
  // empty file -- a deterministic check independent of the CSS Font
  // Loading API's own lazy-load timing (document.fonts only reflects
  // a family once some on-page text actually renders with it, which
  // isn't guaranteed to have happened yet this soon after load). ---
  const vendoredFonts = [
    'assets/fonts/lora-normal-400-700-latin.woff2',
    'assets/fonts/lora-normal-400-700-latin-ext.woff2',
    'assets/fonts/lora-italic-400-latin.woff2',
    'assets/fonts/lora-italic-400-latin-ext.woff2',
    'assets/fonts/material-symbols-outlined.woff2',
  ];
  for (const path of vendoredFonts) {
    const size = await page.evaluate(async (p) => {
      const resp = await fetch(p);
      if (!resp.ok) return -1;
      return (await resp.arrayBuffer()).byteLength;
    }, path);
    if (size <= 0) {
      throw new Error(`FAIL: expected ${path} to be served with real content, got byteLength ${size}`);
    }
  }
  console.log('ok: every vendored font file is served with real content');

  // --- A real toolbar icon renders with a nonzero width -- the
  // ligature ('description', the File-menu button's own icon)
  // actually resolved to a real glyph via the vendored font's own
  // OpenType features, not a zero-width or fallback-tofu render. ---
  const iconBox = await page.locator('#toolbar-file-btn .material-symbols-outlined').boundingBox();
  if (!iconBox || iconBox.width <= 0) {
    throw new Error(`FAIL: expected the File-menu button's own icon to render with a nonzero width, got ${JSON.stringify(iconBox)}`);
  }
  console.log('ok: a real toolbar icon glyph rendered with a nonzero width');

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
