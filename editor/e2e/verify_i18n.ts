// verify_i18n.ts drives task #134's own deliberately scoped slice of
// internationalization: CJK/Cyrillic/Korean/Greek round-trip correctly
// through the existing per-character layout model with no code change
// needed (ROADMAP.md's own "closer in difficulty to Latin" framing --
// each of their own codepoints is already an independently-positioned
// glyph), and Left/Right (plus Ctrl+Left/Right) cursor movement treats
// a Thai base consonant plus its own combining vowel/tone marks as one
// atomic step rather than landing mid-cluster (model/graphemes.go's
// NextGraphemeBoundary/PrevGraphemeBoundary, isWordChar). Real script
// shaping (Arabic/Hebrew RTL, Thai/Devanagari contextual reordering)
// is still open -- see ROADMAP.md's own entry for why that's a
// separate, much larger rendering-engine change from this file's own
// narrower scope.
import { assert, docState, field, clearDoc, clickCanvas, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  const box = (await canvas.boundingBox())!;

  // --- CJK, Korean, Cyrillic, Greek: no shaping needed, so typing,
  // measuring, wrapping, and reading the text back should all just
  // work under today's per-character model. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  const mixed = '你好世界 こんにちは 안녕하세요 Привет Γειά σου';
  await page.keyboard.type(mixed);
  let state = await docState(page);
  assert(field(state, 'text') === mixed, `expected the CJK/Korean/Cyrillic/Greek text to round-trip exactly, got ${JSON.stringify(field(state, 'text'))}`);
  assert(field(state, 'cursor') === String([...mixed].length), `expected the cursor after typing at the end (rune count ${[...mixed].length}), got cursor=${field(state, 'cursor')}`);

  // --- Thai: a base consonant (ก) plus a combining vowel sign (ี) and
  // combining tone mark (่) form one visual cluster, always separate
  // codepoints -- Thai has no precomposed forms the way Vietnamese's
  // Latin-plus-diacritic letters usually do -- followed by a plain "x"
  // so there's an unambiguous fourth position to land on. ---
  await clickCanvas(canvas, 10, 10);
  await clearDoc(page, box);
  await page.keyboard.type('กี่x');
  state = await docState(page);
  assert(field(state, 'text') === 'กี่x', `expected the Thai cluster plus "x" to round-trip exactly, got ${JSON.stringify(field(state, 'text'))}`);
  assert(field(state, 'cursor') === '4', `expected the cursor at the end after typing, got cursor=${field(state, 'cursor')}`);

  // ArrowLeft from the end steps past "x" first (one plain codepoint),
  // then past the whole Thai cluster in one further step -- never
  // stopping between the base consonant and its own marks.
  await page.keyboard.press('ArrowLeft');
  state = await docState(page);
  assert(field(state, 'cursor') === '3', `ArrowLeft past "x" should land at 3, got cursor=${field(state, 'cursor')}`);
  await page.keyboard.press('ArrowLeft');
  state = await docState(page);
  assert(field(state, 'cursor') === '0', `ArrowLeft past the whole Thai cluster should land at 0 in one step, not mid-cluster, got cursor=${field(state, 'cursor')}`);

  // ArrowRight mirrors it back: past the cluster, then past "x".
  await page.keyboard.press('ArrowRight');
  state = await docState(page);
  assert(field(state, 'cursor') === '3', `ArrowRight past the whole Thai cluster should land at 3 in one step, got cursor=${field(state, 'cursor')}`);
  await page.keyboard.press('ArrowRight');
  state = await docState(page);
  assert(field(state, 'cursor') === '4', `ArrowRight past "x" should land at 4, got cursor=${field(state, 'cursor')}`);

  // Ctrl+Left from the end jumps the whole "word" -- the Thai cluster
  // and the "x" together count as one contiguous word-char run
  // (isWordChar now treats a combining mark as part of its word) --
  // straight back to the start in a single word jump.
  await page.keyboard.press('Control+ArrowLeft');
  state = await docState(page);
  assert(field(state, 'cursor') === '0', `Ctrl+ArrowLeft should jump the whole cluster+"x" word in one step, got cursor=${field(state, 'cursor')}`);

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
