#!/bin/sh
# Seeds the development libsql-server with a small dataset.
set -eu

BASE="${LIBSQL_URL:-http://libsql:8080}"

until curl -sf "${BASE}/health" >/dev/null 2>&1; do
  sleep 1
done

cat >/tmp/seed.json <<'JSON'
{"requests":[
  {"type":"execute","stmt":{"sql":"create table if not exists demo_samples (ts integer not null, host text, value real)"}},
  {"type":"execute","stmt":{"sql":"delete from demo_samples"}},
  {"type":"execute","stmt":{"sql":"insert into demo_samples (ts, host, value) values (1765300000, 'db-1', 12.5), (1765300060, 'db-1', 13.5), (1765300120, 'db-1', 11.0), (1765300000, 'db-2', 9.0), (1765300060, 'db-2', 9.5), (1765300120, 'db-2', 10.0)"}},
  {"type":"execute","stmt":{"sql":"create table if not exists demo_events (created_at text not null, name text, duration_ms integer)"}},
  {"type":"execute","stmt":{"sql":"delete from demo_events"}},
  {"type":"execute","stmt":{"sql":"insert into demo_events (created_at, name, duration_ms) values ('2025-12-09T20:00:00Z', 'deploy', 1200), ('2025-12-09T20:05:00Z', 'migrate', 400), ('2025-12-09T20:10:00Z', 'deploy', 900)"}},
  {"type":"close"}
]}
JSON

curl -sf -X POST "${BASE}/v2/pipeline" \
  -H 'content-type: application/json' \
  --data-binary @/tmp/seed.json >/dev/null

echo "libsql demo data ready"
