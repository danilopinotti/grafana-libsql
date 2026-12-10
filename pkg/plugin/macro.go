package plugin

import (
	"regexp"
	"strconv"
	"time"
)

// isoTimeLayout is the canonical text layout used by $__timeFilter. It matches
// JavaScript's Date#toISOString, so text columns written by frontends compare
// correctly as strings.
const isoTimeLayout = "2006-01-02T15:04:05.000Z"

var macroPattern = regexp.MustCompile(`\$__(\w+)\s*\(\s*([^)]*?)\s*\)`)

// macroExpanders maps a macro name to its SQL expansion. Macros are expanded on
// the backend so that they also work in alerting, where the frontend never sees
// the time range.
var macroExpanders = map[string]func(column string, from, to time.Time) string{
	"timeFilter": func(column string, from, to time.Time) string {
		return column + " BETWEEN '" + from.UTC().Format(isoTimeLayout) + "' AND '" + to.UTC().Format(isoTimeLayout) + "'"
	},
	"unixEpochFilter": func(column string, from, to time.Time) string {
		return column + " BETWEEN " + strconv.FormatInt(from.Unix(), 10) + " AND " + strconv.FormatInt(to.Unix(), 10)
	},
	"unixEpochMsFilter": func(column string, from, to time.Time) string {
		return column + " BETWEEN " + strconv.FormatInt(from.UnixMilli(), 10) + " AND " + strconv.FormatInt(to.UnixMilli(), 10)
	},
}

// expandMacros replaces every supported macro with literals built from the
// query time range. Unknown macros are left untouched so the database reports
// them instead of silently running a different query.
func expandMacros(sql string, from, to time.Time) string {
	if sql == "" {
		return sql
	}

	return macroPattern.ReplaceAllStringFunc(sql, func(match string) string {
		parts := macroPattern.FindStringSubmatch(match)
		if len(parts) != 3 || parts[2] == "" {
			return match
		}

		expander, ok := macroExpanders[parts[1]]
		if !ok {
			return match
		}

		return expander(parts[2], from, to)
	})
}
