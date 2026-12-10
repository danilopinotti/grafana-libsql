import { test, expect } from '@grafana/plugin-e2e';

test('smoke: should render query editor', async ({ panelEditPage, readProvisionedDataSource }) => {
  const ds = await readProvisionedDataSource({ fileName: 'datasources.yml' });
  await panelEditPage.datasource.set(ds.name);

  const editorRow = panelEditPage.getQueryEditorRow('A');
  // Newer Grafana versions render the data source picker inside the same row,
  // so target our field by its accessible name.
  await expect(editorRow.getByRole('combobox', { name: 'Format' })).toBeVisible();
  await expect(editorRow.locator('.monaco-editor')).toBeVisible();
});

test('data query should return the selected rows', async ({ panelEditPage, readProvisionedDataSource, page }) => {
  const ds = await readProvisionedDataSource({ fileName: 'datasources.yml' });
  await panelEditPage.datasource.set(ds.name);

  const editorRow = panelEditPage.getQueryEditorRow('A');
  const sql = "select ts, value from demo_samples where host = 'db-1'";

  await editorRow.locator('.monaco-editor').click();
  await page.keyboard.type(sql);

  await panelEditPage.setVisualization('Table');
  await expect(panelEditPage.refreshPanel()).toBeOK();
  await expect(panelEditPage.panel.data).toContainText(['12.5']);
});
