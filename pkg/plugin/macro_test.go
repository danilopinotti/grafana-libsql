package plugin

import (
	"testing"
	"time"
)

func TestExpandMacros(t *testing.T) {
	from := time.Date(2025, 12, 9, 20, 0, 0, 0, time.UTC)
	to := time.Date(2025, 12, 9, 21, 0, 0, 0, time.UTC)

	cases := []struct {
		name string
		sql  string
		want string
	}{
		{
			name: "empty query",
			sql:  "",
			want: "",
		},
		{
			name: "timeFilter uses ISO text",
			sql:  "select * from t where $__timeFilter(created_at)",
			want: "select * from t where created_at BETWEEN '2025-12-09T20:00:00.000Z' AND '2025-12-09T21:00:00.000Z'",
		},
		{
			name: "unixEpochFilter uses seconds",
			sql:  "select * from t where $__unixEpochFilter(ts)",
			want: "select * from t where ts BETWEEN 1765310400 AND 1765314000",
		},
		{
			name: "unixEpochMsFilter uses milliseconds",
			sql:  "select * from t where $__unixEpochMsFilter(ts)",
			want: "select * from t where ts BETWEEN 1765310400000 AND 1765314000000",
		},
		{
			name: "multiple macros and extra spaces",
			sql:  "where $__unixEpochFilter( a ) and $__unixEpochFilter(b)",
			want: "where a BETWEEN 1765310400 AND 1765314000 and b BETWEEN 1765310400 AND 1765314000",
		},
		{
			name: "unknown macro is preserved",
			sql:  "select $__timeGroup(a, 1m) from t",
			want: "select $__timeGroup(a, 1m) from t",
		},
		{
			name: "macro without column is preserved",
			sql:  "select $__timeFilter() from t",
			want: "select $__timeFilter() from t",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := expandMacros(tc.sql, from, to); got != tc.want {
				t.Errorf("expandMacros() = %q, want %q", got, tc.want)
			}
		})
	}
}
