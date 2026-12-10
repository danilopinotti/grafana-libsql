import { CoreApp, DataQueryRequest, DataSourceInstanceSettings, ScopedVars } from '@grafana/data';
import { DataSourceWithBackend, getTemplateSrv } from '@grafana/runtime';

import { DEFAULT_QUERY, MyDataSourceOptions, MyQuery } from './types';

export class DataSource extends DataSourceWithBackend<MyQuery, MyDataSourceOptions> {
  constructor(instanceSettings: DataSourceInstanceSettings<MyDataSourceOptions>) {
    super(instanceSettings);
  }

  getDefaultQuery(_: CoreApp): Partial<MyQuery> {
    return DEFAULT_QUERY;
  }

  /**
   * Interpolates template variables (including `$__from` and `$__to`) before
   * the queries reach the backend. Time-range macros such as `$__timeFilter`
   * are expanded by the backend, which also covers alerting.
   */
  query(request: DataQueryRequest<MyQuery>) {
    const scopedVars: ScopedVars = {
      ...request.scopedVars,
      __from: { text: request.range.from.toISOString(), value: request.range.from.valueOf() },
      __to: { text: request.range.to.toISOString(), value: request.range.to.valueOf() },
    };

    const targets = request.targets.map((target) => ({
      ...target,
      rawSql: getTemplateSrv().replace(target.rawSql ?? '', scopedVars),
    }));

    return super.query({ ...request, targets, scopedVars });
  }

  /**
   * Used by alerting and other paths that skip `query()`.
   */
  applyTemplateVariables(query: MyQuery, scopedVars: ScopedVars): MyQuery {
    return {
      ...query,
      rawSql: getTemplateSrv().replace(query.rawSql ?? '', scopedVars),
    };
  }

  filterQuery(query: MyQuery): boolean {
    return !query.hide && !!query.rawSql && query.rawSql.trim() !== '';
  }
}
