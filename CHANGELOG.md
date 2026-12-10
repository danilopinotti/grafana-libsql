# Changelog

## 1.0.0

- Initial release.
- libsql backend data source (Turso, self-hosted sqld) with auth-token support.
- `table` and `time_series` output formats, with time-column auto-detection and
  epoch conversion.
- Time-range macros: `$__timeFilter`, `$__unixEpochFilter`, `$__unixEpochMsFilter`.
- Health check, alerting support, and a provisioned development environment.
