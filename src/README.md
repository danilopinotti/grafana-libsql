# LibSQL data source for Grafana

Query [libsql](https://github.com/tursodatabase/libsql) databases with SQL. Works with
[Turso](https://turso.tech) and with self-hosted `libsql-server` (sqld).

## Get started

1. Install the plugin and create a new **LibSQL** data source.
2. Set the **URL** to your endpoint, e.g. `libsql://my-database-my-org.turso.io`.
3. Paste the database **Auth token** (Turso dashboard → _Database_ → _Create token_).
4. Click **Save & test**.

## Querying

Each query target holds one SQL statement. Choose an output format:

- **Table** — one frame per query, with the database column types preserved.
- **Time series** — a wide frame built from a time column plus every numeric column.
  Leave _Time column_ empty to auto-detect it.

Time-range macros keep dashboards generic:

| Macro                          | Use for                   |
| ------------------------------ | ------------------------- |
| `$__timeFilter(column)`        | ISO-8601 text columns     |
| `$__unixEpochFilter(column)`   | Unix seconds columns      |
| `$__unixEpochMsFilter(column)` | Unix milliseconds columns |

```sql
SELECT ts, value
FROM demo_samples
WHERE host = $host AND $__unixEpochFilter(ts)
ORDER BY ts
```

Time-range macros are expanded by the backend, so they work in alerting too.

## Requirements

- Grafana 13.2 or newer.
- Reachability from the Grafana server to the libsql endpoint (`libsql://`, `https://`,
  `ws://` or `wss://`). Local `file:` databases are not supported.

## Documentation

Full configuration, formats and development notes:
[repository README](https://github.com/pinotti/libsql-datasource#readme).

## License

Apache-2.0.
