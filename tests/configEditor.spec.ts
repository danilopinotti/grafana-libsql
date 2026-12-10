import { test, expect } from '@grafana/plugin-e2e';
import { MyDataSourceOptions, MySecureJsonData } from '../src/types';

test('smoke: should render config editor', async ({ createDataSourceConfigPage, page }) => {
  await createDataSourceConfigPage({ type: 'pinotti-libsql-datasource' });

  await expect(page.getByLabel('URL')).toBeVisible();
  await expect(page.getByLabel('Auth token')).toBeVisible();
});

test('"Save & test" should be successful when the database is reachable', async ({
  createDataSourceConfigPage,
  readProvisionedDataSource,
  page,
}) => {
  const ds = await readProvisionedDataSource<MyDataSourceOptions, MySecureJsonData>({
    fileName: 'datasources.yml',
  });
  const configPage = await createDataSourceConfigPage({ type: ds.type });

  await page.getByLabel('URL').fill(ds.jsonData.url ?? '');

  await expect(configPage.saveAndTest()).toBeOK();
});

test('"Save & test" should fail when the URL is missing', async ({ createDataSourceConfigPage, page }) => {
  const configPage = await createDataSourceConfigPage({ type: 'pinotti-libsql-datasource' });

  await page.getByLabel('URL').fill('');

  await expect(configPage.saveAndTest()).not.toBeOK();
  await expect(configPage).toHaveAlert('error', { hasText: 'libsql URL is required' });
});
