// screenshots.ts is task #103's own screenshot capture pass: not a
// test (nothing here asserts anything, and it's deliberately NOT
// registered in editor_test.go's editorE2EScripts, so `go test`
// never runs it) -- a one-off docs-generation tool, run by hand
// (`bun run screenshots.ts` against a `make wasm && python3 -m
// http.server 8080`-style local server, or see the invocation this
// file's own comment history used) to (re)populate
// docs/images/userguide/*.png, the images docs/USERGUIDE.md embeds.
// Reuses testkit.ts's launchEditor/clearDoc the same way every
// verify_*.ts script does, since a screenshot needs the exact same
// real, canvas-rendered editor state a test does -- just captured with
// page.screenshot() instead of asserted on via #doc-state.
import { launchEditor, clearDoc } from './testkit';

// Resolved relative to this script's own invocation cwd, which mirrors
// every other verify_*.ts script's own convention (editor_test.go's
// exec.Command runs bun with cwd=editor/, no explicit script-relative
// path resolution) -- run this from editor/ (`bun e2e/screenshots.ts`
// against a server already serving editor/, e.g. `python3 -m
// http.server 8080` after `make wasm`), not from e2e/ itself.
const OUT = '../docs/images/userguide';

async function shot(page: any, name: string, opts: { clip?: any } = {}) {
  await page.waitForTimeout(150);
  await page.screenshot({ path: `${OUT}/${name}.png`, ...opts });
  console.log('captured', name);
}

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas } = await launchEditor(port, chromiumPath, '');
  const box = (await canvas.boundingBox())!;

  // #doc-state is real page content (main.gox's updateDebugState),
  // there for e2e scripts to assert against -- not meant for a real
  // reader's eyes, so it's hidden here purely for these screenshots,
  // without touching the actual page every other script still relies
  // on it being visible/present in.
  await page.addStyleTag({ content: '#doc-state { display: none !important; }' });
  await page.evaluate(() => window.scrollTo(0, 0));

  await page.mouse.click(box.x + 10, box.y + 10);
  await clearDoc(page, box);

  // --- 1. The blank editor + toolbar, the very first thing anyone sees. ---
  await page.keyboard.type('Untitled Document');
  await page.keyboard.press('Enter');
  await page.keyboard.type('Start writing here. This is a canvas-rendered, block-based editor -- select text and use the toolbar above, or the keyboard shortcuts in Help > Keyboard Shortcuts.');
  await page.waitForTimeout(150);
  await shot(page, '01-overview');

  // --- 2. Text formatting: a selection with Bold/Italic/color active. ---
  await clearDoc(page, box);
  await page.keyboard.type('This sentence mixes bold, italic, and colored text.');
  await page.keyboard.press('Home');
  for (let i = 0; i < 4; i++) await page.keyboard.press('Shift+ArrowRight');
  await page.click('#toolbar-bold');
  await page.waitForTimeout(100);
  await shot(page, '02-text-formatting');

  // --- 3. File menu: New/Templates/Snippets/Open/Export etc. ---
  await clearDoc(page, box);
  await page.click('#toolbar-file-btn');
  await page.waitForSelector('#file-menu:not(.hidden)');
  await shot(page, '03-file-menu');
  await page.click('#file-menu-export-btn');
  await page.waitForTimeout(150);
  await shot(page, '04-file-menu-export-submenu');
  await page.click('#file-menu-backdrop');

  // --- 5. New from Template. ---
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-templates');
  await page.waitForSelector('#templates-panel:not(.hidden)');
  await shot(page, '05-templates-panel');
  await page.click('#templates-close');

  // --- 6. Insert Snippet (task #102). ---
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-snippets');
  await page.waitForSelector('#snippets-panel:not(.hidden)');
  await shot(page, '06-snippets-panel');
  await page.click('#snippets-close');

  // --- 7. Insert Table, filled in with real content. ---
  await clearDoc(page, box);
  await page.click('#toolbar-insert-table');
  await page.waitForSelector('#table-panel:not(.hidden)');
  await page.fill('#table-rows', '2');
  await page.fill('#table-cols', '3');
  await page.click('#table-insert');
  await page.waitForTimeout(150);
  await page.keyboard.type('Name');
  await page.keyboard.press('Tab');
  await page.keyboard.type('Class');
  await page.keyboard.press('Tab');
  await page.keyboard.type('Level');
  await page.keyboard.press('Tab');
  await page.keyboard.type('Vareth');
  await page.keyboard.press('Tab');
  await page.keyboard.type('Ranger');
  await page.keyboard.press('Tab');
  await page.keyboard.type('5');
  await page.waitForTimeout(150);
  await shot(page, '07-table');

  // --- 8. Insert Formula: no dialog needed -- it's just a visually
  // distinct block, its own LaTeX-ish text typed straight into it
  // (formula.go's own doc comment: "there's no dialog to collect
  // parameters through -- a formula has none"). ---
  await clearDoc(page, box);
  await page.keyboard.type('The mass-energy equivalence:');
  await page.keyboard.press('Enter');
  await page.click('#toolbar-insert-formula');
  await page.keyboard.type('E = mc^2');
  await page.waitForTimeout(150);
  await shot(page, '08-formula');

  // --- 9. Styles: applying a named paragraph style (a plain <select>,
  // #toolbar-style) and the Style Editor panel for authoring one. ---
  await clearDoc(page, box);
  await page.keyboard.type('Chapter One');
  await page.keyboard.press('Home');
  for (let i = 0; i < 11; i++) await page.keyboard.press('Shift+ArrowRight');
  await page.selectOption('#toolbar-style', { label: 'Heading 1' });
  await page.waitForTimeout(150);
  await shot(page, '09-named-style-applied');
  await page.click('#toolbar-styleeditor');
  await page.waitForSelector('#style-editor:not(.hidden)');
  await shot(page, '10-style-editor');
  await page.click('#style-editor-close');

  // --- 11. Page layout: column-layout picker. ---
  await page.click('#toolbar-columns-2-1');
  await page.waitForTimeout(150);
  await shot(page, '11-columns');
  await page.click('#toolbar-columns-1');

  // --- 12. Comments panel: an actual comment thread. ---
  await clearDoc(page, box);
  await page.keyboard.type('This paragraph has a comment attached to it.');
  await page.keyboard.press('Home');
  for (let i = 0; i < 12; i++) await page.keyboard.press('Shift+ArrowRight');
  await page.click('#toolbar-add-comment');
  await page.waitForSelector('#comment-panel:not(.hidden)');
  await page.fill('#comment-text', 'Should this be a proper noun -- capitalize?');
  await page.click('#comment-insert');
  await page.click('#toolbar-comments');
  await page.waitForSelector('#comments-panel:not(.hidden)');
  await page.waitForTimeout(200);
  await shot(page, '12-comments-panel');
  await page.click('#comments-close');

  // --- 13. Document manager. ---
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-open');
  await page.waitForSelector('#docmanager-panel:not(.hidden)');
  await page.waitForTimeout(200);
  await shot(page, '13-document-manager');
  await page.click('#docmanager-close');

  // --- 14. Share panel. ---
  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-share');
  await page.waitForSelector('#share-panel:not(.hidden)');
  await shot(page, '14-share-panel');
  await page.click('#share-close');

  // --- 15. Find & Replace. ---
  await clearDoc(page, box);
  await page.keyboard.type('The quick brown fox jumps over the lazy dog. The fox runs fast.');
  await page.click('#toolbar-find');
  await page.waitForSelector('#find-panel:not(.hidden)');
  await page.fill('#find-query', 'fox');
  await page.waitForTimeout(150);
  await shot(page, '15-find-replace');
  await page.click('#find-close');

  // --- 16. Spell/Grammar panel. ---
  await page.click('#toolbar-spellgrammar');
  await page.waitForSelector('#spellgrammar-panel:not(.hidden)');
  await page.waitForTimeout(150);
  await shot(page, '16-spellgrammar-panel');
  await page.click('#spellgrammar-close');

  // --- 17. Document outline/navigator. Outline() (model/outline.go)
  // reads a block's own Kind (BlockHeading1/2/3), not just a named
  // style's own StyleName -- #toolbar-style's <select> only sets the
  // latter (main.gox), so the outline needs a real heading block,
  // made the same "# " Markdown-shortcut way a person actually would. ---
  await clearDoc(page, box);
  await page.keyboard.type('# Introduction');
  await page.keyboard.press('Enter');
  await page.keyboard.type('## Background');
  await page.click('#toolbar-outline');
  await page.waitForSelector('#outline-panel:not(.hidden)');
  await page.waitForTimeout(150);
  await shot(page, '17-outline-panel');
  await page.click('#outline-close');

  // --- 18. Settings/Configuration panel. ---
  await page.click('#toolbar-settings');
  await page.waitForSelector('#settings-panel:not(.hidden)');
  await shot(page, '18-settings-panel');
  await page.click('#settings-close');

  // --- 19. Keyboard shortcuts reference. ---
  await page.click('#toolbar-shortcuts');
  await page.waitForSelector('#shortcuts-panel:not(.hidden)');
  await shot(page, '19-shortcuts-panel');
  await page.click('#shortcuts-close');

  console.log('\nDone -- screenshots written to', OUT);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
