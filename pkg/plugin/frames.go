package plugin

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data"
)

// timeLayouts are the text layouts accepted when a time column is stored as
// text instead of a native date/time or epoch value.
var timeLayouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02 15:04:05.999999999-07:00",
	"2006-01-02T15:04:05.999999999",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02 15:04:05",
	"2006-01-02 15:04:05Z07:00",
	"2006-01-02",
	time.DateOnly,
}

// columnKind is the concrete kind inferred for a result column. SQLite is
// dynamically typed, so the declared database type alone is not reliable.
type columnKind int

const (
	kindString columnKind = iota
	kindInt
	kindFloat
	kindBool
	kindTime
)

// execute runs the query and converts the result set into data frames.
func (d *Datasource) execute(ctx context.Context, qm queryModel) (data.Frames, error) {
	rows, err := d.db.QueryContext(ctx, qm.RawSQL)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err := rows.Close(); err != nil {
			d.logger.Warn("error closing rows", "error", err.Error())
		}
	}()

	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil, err
	}

	raw := make([][]any, 0, 128)
	for rows.Next() {
		values := make([]any, len(columns))
		targets := make([]any, len(columns))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			return nil, err
		}
		raw = append(raw, values)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	declared := make([]string, len(columnTypes))
	for i, ct := range columnTypes {
		declared[i] = strings.ToUpper(ct.DatabaseTypeName())
	}

	switch qm.Format {
	case FormatTimeSeries:
		frame, err := buildTimeSeriesFrame(qm, columns, declared, raw)
		if err != nil {
			return nil, err
		}
		return data.Frames{frame}, nil
	default:
		return data.Frames{buildTableFrame(columns, declared, raw)}, nil
	}
}

// buildTableFrame returns a single frame with one field per column.
func buildTableFrame(columns, declared []string, raw [][]any) *data.Frame {
	fields := make([]*data.Field, 0, len(columns))

	for i, name := range columns {
		values := make([]any, len(raw))
		for r, row := range raw {
			values[r] = row[i]
		}

		fields = append(fields, newField(name, inferKind(values, declared[i]), values))
	}

	return data.NewFrame("response", fields...)
}

// buildTimeSeriesFrame builds a wide frame: one time field followed by every
// numeric column of the result set.
func buildTimeSeriesFrame(qm queryModel, columns, declared []string, raw [][]any) (*data.Frame, error) {
	timeIdx, err := resolveTimeColumn(qm.TimeColumn, columns, declared, raw)
	if err != nil {
		return nil, err
	}

	type point struct {
		ts  time.Time
		row []any
	}

	points := make([]point, 0, len(raw))
	for _, row := range raw {
		ts, ok := toTime(row[timeIdx])
		if !ok {
			// Rows without a usable timestamp cannot be plotted.
			continue
		}
		points = append(points, point{ts: ts, row: row})
	}

	sort.SliceStable(points, func(i, j int) bool { return points[i].ts.Before(points[j].ts) })

	timestamps := make([]time.Time, len(points))
	for i, p := range points {
		timestamps[i] = p.ts
	}

	fields := []*data.Field{data.NewField(columns[timeIdx], nil, timestamps)}

	for i, name := range columns {
		if i == timeIdx {
			continue
		}

		values := make([]any, len(points))
		for r, p := range points {
			values[r] = p.row[i]
		}

		kind := inferKind(values, declared[i])
		if kind != kindInt && kind != kindFloat {
			// Wide time series frames only carry numeric values; other
			// columns are ignored so that a "select *" still works.
			continue
		}

		fields = append(fields, newField(name, kind, values))
	}

	if len(fields) == 1 {
		return nil, fmt.Errorf(
			"time series format needs at least one numeric column besides the time column %q; "+
				"use the table format for non-numeric results",
			columns[timeIdx],
		)
	}

	return data.NewFrame("response", fields...), nil
}

// resolveTimeColumn finds the index of the configured time column, falling back
// to the first column that looks like a timestamp.
func resolveTimeColumn(configured string, columns, declared []string, raw [][]any) (int, error) {
	if configured != "" {
		for i, name := range columns {
			if strings.EqualFold(name, configured) {
				return i, nil
			}
		}
		return -1, fmt.Errorf("time column %q not found in query result", configured)
	}

	columnValues := make([][]any, len(columns))
	for i := range columns {
		values := make([]any, len(raw))
		for r, row := range raw {
			values[r] = row[i]
		}
		columnValues[i] = values
	}

	// 1. Native date/time columns.
	for i, dbType := range declared {
		if isTimeDatabaseType(dbType) && parsesAsTime(columnValues[i]) {
			return i, nil
		}
	}

	// 2. Columns whose name suggests a timestamp, e.g. ts, created_at, date.
	for i, name := range columns {
		if isTimeishName(name) && parsesAsTime(columnValues[i]) {
			return i, nil
		}
	}

	// 3. Text columns holding timestamps.
	for i, dbType := range declared {
		if strings.EqualFold(dbType, "TEXT") && parsesAsTime(columnValues[i]) {
			return i, nil
		}
	}

	return -1, fmt.Errorf("no time column found; set the time column name in the query editor")
}

// parsesAsTime reports whether a column has at least one value and every
// non-null value can be read as a timestamp.
func parsesAsTime(values []any) bool {
	found := false
	for _, v := range values {
		if v == nil {
			continue
		}
		if _, ok := toTime(v); !ok {
			return false
		}
		found = true
	}
	return found
}

var timeNameTokens = map[string]bool{
	"time":      true,
	"timestamp": true,
	"datetime":  true,
	"ts":        true,
	"date":      true,
	"day":       true,
	"created":   true,
	"createdat": true,
	"updated":   true,
	"updatedat": true,
}

func isTimeishName(name string) bool {
	lower := strings.ToLower(name)
	for _, token := range strings.FieldsFunc(lower, func(r rune) bool {
		return r == '_' || r == '-' || r == ' ' || r == '.'
	}) {
		if timeNameTokens[token] {
			return true
		}
	}
	return false
}

func isTimeDatabaseType(dbType string) bool {
	switch strings.ToUpper(dbType) {
	case "DATE", "DATETIME", "TIMESTAMP":
		return true
	}
	return false
}

// inferKind picks the concrete kind of a column from its values, with the
// declared database type as a fallback for empty result sets.
func inferKind(values []any, declared string) columnKind {
	var seenString, seenFloat, seenInt, seenBool, seenTime bool

	for _, v := range values {
		switch v.(type) {
		case nil:
			continue
		case []byte:
			seenString = true
		case string:
			seenString = true
		case float64:
			seenFloat = true
		case int64, int:
			seenInt = true
		case bool:
			seenBool = true
		case time.Time:
			seenTime = true
		}
	}

	switch {
	case seenString:
		return kindString
	case seenFloat:
		return kindFloat
	case seenInt:
		return kindInt
	case seenBool:
		return kindBool
	case seenTime:
		return kindTime
	}

	switch strings.ToUpper(declared) {
	case "INTEGER", "INT", "BIGINT", "SMALLINT":
		return kindInt
	case "REAL", "FLOAT", "DOUBLE", "NUMERIC", "DECIMAL":
		return kindFloat
	case "BOOLEAN", "BOOL":
		return kindBool
	case "DATETIME", "TIMESTAMP", "DATE":
		return kindTime
	}

	return kindString
}

// newField converts raw values into a typed data field, preserving nulls.
func newField(name string, kind columnKind, values []any) *data.Field {
	switch kind {
	case kindInt:
		out := make([]*int64, len(values))
		for i, v := range values {
			switch n := v.(type) {
			case int64:
				out[i] = &n
			case int:
				conv := int64(n)
				out[i] = &conv
			case float64:
				conv := int64(n)
				out[i] = &conv
			case bool:
				conv := int64(0)
				if n {
					conv = 1
				}
				out[i] = &conv
			}
		}
		return data.NewField(name, nil, out)

	case kindFloat:
		out := make([]*float64, len(values))
		for i, v := range values {
			switch n := v.(type) {
			case float64:
				out[i] = &n
			case int64:
				conv := float64(n)
				out[i] = &conv
			case int:
				conv := float64(n)
				out[i] = &conv
			}
		}
		return data.NewField(name, nil, out)

	case kindBool:
		out := make([]*bool, len(values))
		for i, v := range values {
			switch n := v.(type) {
			case bool:
				out[i] = &n
			case int64:
				conv := n != 0
				out[i] = &conv
			case float64:
				conv := n != 0
				out[i] = &conv
			}
		}
		return data.NewField(name, nil, out)

	case kindTime:
		out := make([]*time.Time, len(values))
		for i, v := range values {
			if ts, ok := toTime(v); ok {
				out[i] = &ts
			}
		}
		return data.NewField(name, nil, out)

	default:
		out := make([]*string, len(values))
		for i, v := range values {
			switch n := v.(type) {
			case string:
				out[i] = &n
			case []byte:
				conv := string(n)
				out[i] = &conv
			case int64:
				conv := fmt.Sprintf("%d", n)
				out[i] = &conv
			case float64:
				conv := fmt.Sprintf("%v", n)
				out[i] = &conv
			case bool:
				conv := fmt.Sprintf("%t", n)
				out[i] = &conv
			case time.Time:
				conv := n.Format(time.RFC3339Nano)
				out[i] = &conv
			}
		}
		return data.NewField(name, nil, out)
	}
}

// toTime converts a raw column value into a time. Numbers are treated as Unix
// epochs: seconds when the magnitude is small, milliseconds otherwise.
func toTime(v any) (time.Time, bool) {
	switch n := v.(type) {
	case time.Time:
		return n, true
	case int64:
		return epochToTime(float64(n)), true
	case int:
		return epochToTime(float64(n)), true
	case float64:
		return epochToTime(n), true
	case []byte:
		return parseTime(string(n))
	case string:
		return parseTime(n)
	}
	return time.Time{}, false
}

func epochToTime(value float64) time.Time {
	abs := value
	if abs < 0 {
		abs = -abs
	}
	switch {
	case abs > 1e17: // nanoseconds
		return time.Unix(0, int64(value)).UTC()
	case abs > 1e14: // microseconds
		return time.UnixMicro(int64(value)).UTC()
	case abs > 1e11: // milliseconds
		return time.UnixMilli(int64(value)).UTC()
	default: // seconds
		return time.Unix(int64(value), 0).UTC()
	}
}

func parseTime(value string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, false
	}

	for _, layout := range timeLayouts {
		if ts, err := time.Parse(layout, value); err == nil {
			return ts, true
		}
	}

	return time.Time{}, false
}
