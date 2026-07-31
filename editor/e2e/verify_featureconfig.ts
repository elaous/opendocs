// verify_featureconfig.ts drives task #244's own deployment-time
// feature gating end to end: editor_test.go's own
// TestFeatureConfigEndToEnd serves this directory through
// featureserver.NewHandler (not the plain http.FileServer every other
// verify_*.ts script's own TestEditorEndToEnd uses) with a fixed
// feature config baked in -- comments "hidden", grammar "disabled" --
// so this script only needs one page load to check both gated
// features plus one ungated one (plugins), confirming an absent
// config key leaves its own element untouched.
import { assert, launchEditor, report } from './testkit';

(async () => {
  const port = process.env.PORT!;
  const chromiumPath = process.env.PLAYWRIGHT_CHROMIUM!;

  const { browser, page, errors } = await launchEditor(port, chromiumPath, '');

  const classList = (id: string) => page.locator('#' + id).getAttribute('class');
  const isDisabled = (id: string) => page.locator('#' + id).isDisabled();

  assert(((await classList('toolbar-comments')) || '').split(/\s+/).includes('hidden'),
    'comments configured "hidden" should add the hidden class to #toolbar-comments');
  assert(await isDisabled('toolbar-spellgrammar'),
    'grammar configured "disabled" should set disabled on #toolbar-spellgrammar');
  assert(!((await classList('toolbar-plugins')) || '').split(/\s+/).includes('hidden'),
    'plugins has no config entry, so #toolbar-plugins should not be hidden');
  assert(!(await isDisabled('toolbar-plugins')),
    'plugins has no config entry, so #toolbar-plugins should not be disabled');

  await browser.close();
  report(errors);
})();
