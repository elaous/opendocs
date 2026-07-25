// verify_templates.ts drives task #94's own document templates: the
// File menu's "New from Template…" item opens #templates-panel
// (templates.go), listing every model.BuiltinTemplates entry as its
// own .template-item card (reusing VersionPanel's own CSS, see
// templates.go's doc comment); clicking a card's "Use Template" button
// starts a brand new document pre-filled with that template's own
// heading/bullet/paragraph structure via model.ApplyTemplate, cursor
// reset to the very top.
import { assert, docState, field, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;
  const { browser, page, canvas, errors } = await launchEditor(port, chromiumPath, '');

  await page.click('#toolbar-file-btn');
  await page.click('#file-menu-templates');
  await page.waitForSelector('#templates-panel:not(.hidden)');

  const items = page.locator('#templates-list .template-item');
  assert(await items.count() === 4, `expected 4 built-in templates, got ${await items.count()}`);
  const labels = await page.locator('#templates-list .template-item-label').allTextContents();
  assert(labels.includes('Meeting Notes'), `expected "Meeting Notes" among template names, got ${JSON.stringify(labels)}`);
  assert(labels.includes('Resume'), `expected "Resume" among template names, got ${JSON.stringify(labels)}`);
  assert(labels.includes('Business Letter'), `expected "Business Letter" among template names, got ${JSON.stringify(labels)}`);
  assert(labels.includes('Project Report'), `expected "Project Report" among template names, got ${JSON.stringify(labels)}`);

  // Picking "Meeting Notes" starts a brand new document pre-filled with
  // its own heading/bullet structure, closes both the templates panel
  // and (had it been open) the document manager, and lands the cursor
  // at the very top.
  const meetingNotes = page.locator('#templates-list .template-item', { has: page.locator('.template-item-label', { hasText: 'Meeting Notes' }) });
  await meetingNotes.locator('button', { hasText: 'Use Template' }).click();
  await page.waitForSelector('#templates-panel.hidden', { state: 'hidden' });

  const state = await docState(page);
  assert(field(state, 'text')!.startsWith('Meeting Notes'), `expected the new document to start with "Meeting Notes", got ${JSON.stringify(field(state, 'text'))}`);
  assert(field(state, 'text')!.includes('Agenda'), `expected "Agenda" in the templated text, got ${JSON.stringify(field(state, 'text'))}`);
  assert(field(state, 'text')!.includes('Action Items'), `expected "Action Items" in the templated text, got ${JSON.stringify(field(state, 'text'))}`);
  assert(field(state, 'cursor') === '0', `expected the cursor reset to the top of the new document, got cursor=${field(state, 'cursor')}`);

  const blocks = field(state, 'blocks')!.split(',');
  assert(blocks[0] === 'heading1', `expected the first block to be heading1 ("Meeting Notes"), got ${blocks[0]}`);
  assert(blocks[2] === 'heading2', `expected the third block to be heading2 ("Agenda"), got ${blocks[2]}`);
  assert(blocks[3] === 'bullet', `expected the fourth block to be a bullet item, got ${blocks[3]}`);

  report(errors);
  await browser.close();
})().catch(err => {
  console.error(err);
  process.exit(1);
});
