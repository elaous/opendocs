// verify_featureconfig.ts drives task #244's own deployment-time
// feature gating end to end: editor_test.go's own
// TestFeatureConfigEndToEnd serves this directory through
// featureserver.NewHandler (not the plain http.FileServer every other
// verify_*.ts script's own TestEditorEndToEnd uses) with a fixed
// feature config baked in -- comments "hidden", grammar "disabled",
// images "hidden", formatting "disabled" -- so this script only needs
// one page load to check gated features from both single-element
// entries and a multi-element one (formatting, which gates ~30
// controls at once -- toolbar-bold checked as a representative
// sample, not every one of them) plus one ungated feature (plugins),
// confirming an absent config key leaves its own element untouched.
import { assert, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;

  const { browser, page, errors } = await launchEditor(port, chromiumPath, '');

  const classList = (id: string) => page.locator('#' + id).getAttribute('class');
  const isDisabled = (id: string) => page.locator('#' + id).isDisabled();
  const isHidden = async (id: string) => ((await classList(id)) || '').split(/\s+/).includes('hidden');

  assert(await isHidden('toolbar-comments'),
    'comments configured "hidden" should add the hidden class to #toolbar-comments');
  assert(await isDisabled('toolbar-spellgrammar'),
    'grammar configured "disabled" should set disabled on #toolbar-spellgrammar');
  assert(await isHidden('toolbar-insert-image'),
    'images configured "hidden" should add the hidden class to #toolbar-insert-image');
  assert(await isDisabled('toolbar-bold'),
    'formatting configured "disabled" should set disabled on #toolbar-bold (one of its own many gated controls)');
  assert(await isDisabled('toolbar-align-center'),
    'formatting configured "disabled" should set disabled on #toolbar-align-center too');
  assert(!(await isHidden('toolbar-plugins')),
    'plugins has no config entry, so #toolbar-plugins should not be hidden');
  assert(!(await isDisabled('toolbar-plugins')),
    'plugins has no config entry, so #toolbar-plugins should not be disabled');
  assert(!(await isDisabled('toolbar-insert-table')),
    'tables has no config entry, so #toolbar-insert-table should not be disabled');

  await browser.close();
  report(errors);
})();
