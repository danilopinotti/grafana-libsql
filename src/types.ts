import { DataSourceJsonData } from '@grafana/data';
import { DataQuery } from '@grafana/schema';

/**
 * Output format of a query.
 *
 * - `table` returns every row in a single table frame, keeping the database
 *   column types.
 * - `time_series` returns a wide time series frame built from the configured
 *   time column plus every numeric column.
 */
export type QueryFormat = 'table' | 'time_series';

export interface MyQuery extends DataQuery {
  /** Raw SQL statement executed against libsql. */
  rawSql?: string;
  format?: QueryFormat;
  /**
   * Column used as the time index by the `time_series` format. When empty the
   * backend auto-detects it.
   */
  timeColumn?: string;
}

export const DEFAULT_QUERY: Partial<MyQuery> = {
  rawSql: '',
  format: 'table',
};

/**
 * Non-secret options of a data source instance.
 */
export interface MyDataSourceOptions extends DataSourceJsonData {
  /** libsql target: libsql://, https://, ws:// or file: URL. */
  url?: string;
}

/**
 * Secrets, stored in secureJsonData and never sent to the browser.
 */
export interface MySecureJsonData {
  authToken?: string;
}
