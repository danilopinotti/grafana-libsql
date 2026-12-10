# Grafana LibSQL data source

Query [libsql](https://github.com/tursodatabase/libsql) databases from Grafana with plain SQL.
Works with [Turso](https://turso.tech) and with self-hosted `libsql-server` (sqld).

## Features

- Go backend using [`tursodatabase/libsql-client-go`](https://github.com/tursodatabase/libsql-client-go),
  so the database token never reaches the browser and there is no CORS to fight.
- SQL editor with syntax highlighting, `table` and `time_series` output formats.
- Time-range macros and template-variable interpolation.
- Alerting and recorded queries (backend only, `alerting: true`).
- Health check that actually connects to the database (`Save & test`).

## Requirements

- Grafana 13.2 or newer.
- Network access from the Grafana server to your database. Supported targets:
  - `libsql://<db>-<org>.turso.io` — Turso over HTTPS (auth token required).
  - `https://<host>` — a self-hosted sqld instance.
  - `ws://` / `wss://` — a websocket endpoint (self-hosted sqld).
- Local `file:` databases are **not** supported: the plugin does not bundle a native
  SQLite engine.

## Configuration

| Field        | Description                                                        |
| ------------ | ------------------------------------------------------------------ |
| `URL`        | libsql endpoint. Bare hosts get a `libsql://` scheme automatically. |
| `Auth token` | Turso database token (or your sqld token). Stored in secureJsonData. |

Click **Save & test**; the plugin reports the reachable SQLite version on success.

## Query syntax

The query editor holds a single SQL statement per query target.

### Output formats

**Table** (default) returns every row in one frame, keeping the column types
(`int`, `float`, `string`, `bool`, `time`) and NULLs.

**Time series** returns a wide frame: the configured time column becomes the frame
index and every numeric column becomes a series. String columns are ignored, so
`SELECT *` still works. The time column is auto-detected when the field is empty:
native `DATE`/`DATETIME`/`TIMESTAMP` columns, then timestamp-looking names
(`ts`, `created_at`, `date`, ...), then text columns with parseable timestamps.

Time values can be:

- `time.Time` (native date/time column),
- Unix epoch numbers — seconds, milliseconds, microseconds or nanoseconds are
  detected by magnitude,
- ISO-8601 / `YYYY-MM-DD` text.

Rows are sorted by time before the frame is built. Rows with an unparseable
timestamp are dropped.

### Macros

Macros are expanded on the backend with the panel time range, so they also work
in alerting and recorded queries. The SQL that reaches the database contains
plain literals.

| Macro                        | Expands to                                             | Use for                      |
| ---------------------------- | ------------------------------------------------------ | ---------------------------- |
| `$__timeFilter(column)`      | `column BETWEEN '<from>' AND '<to>'` (ISO-8601 UTC)    | Text timestamp columns       |
| `$__unixEpochFilter(column)` | `column BETWEEN <from> AND <to>` (Unix seconds)        | Integer second columns       |
| `$__unixEpochMsFilter(column)` | `column BETWEEN <from> AND <to>` (Unix milliseconds) | Integer millisecond columns  |

Template variables (`$var`, `${var:sqlstring}`) are interpolated as well.

Example:

```sql
SELECT ts, value
FROM demo_samples
WHERE host = $host AND $__unixEpochFilter(ts)
ORDER BY ts
```

## Local development

Requirements: Node.js 24, Go 1.26, Docker, and [mage](https://magefile.org)
(`go install github.com/magefile/mage@latest`).

```bash
npm install
npm run dev                    # watch frontend into ./dist
mage -v build:linux            # build the backend into ./dist
docker compose up -d --build   # Grafana on :3000 + seeded sqld on :8080
```

The compose stack provisions a `libsql` data source pointing at
`http://libsql:8080` and seeds two tables (`demo_samples`, `demo_events`) through
`docker/seed.sh`.

```bash
npm run typecheck
npm run lint
npm run test:ci
go test ./pkg/...
npx playwright test            # e2e, needs `docker compose up`
```

> Any change to `plugin.json` requires a Grafana restart.

## Layout

```
pkg/plugin/datasource.go   QueryData, CheckHealth, connection pool
pkg/plugin/frames.go       SQL rows -> Grafana data frames
pkg/plugin/macro.go        $__timeFilter and friends
pkg/models/settings.go     jsonData / secureJsonData parsing
src/datasource.ts          template-variable interpolation
src/components/            config and query editors
```

## License

Apache-2.0.
