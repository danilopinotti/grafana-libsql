package plugin

import (
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data"
)

func TestInferKind(t *testing.T) {
	cases := []struct {
		name     string
		values   []any
		declared string
		want     columnKind
	}{
		{"floats", []any{float64(1), float64(2)}, "REAL", kindFloat},
		{"ints", []any{int64(1), int64(2)}, "INTEGER", kindInt},
		{"strings", []any{"a", "b"}, "TEXT", kindString},
		{"bytes", []any{[]byte("a")}, "BLOB", kindString},
		{"bools", []any{true, false}, "BOOLEAN", kindBool},
		{"times", []any{time.Now()}, "DATETIME", kindTime},
		{"mixed int and float widens to float", []any{int64(1), float64(2)}, "INTEGER", kindFloat},
		{"mixed number and text becomes text", []any{int64(1), "x"}, "INTEGER", kindString},
		{"nulls fall back to declared type", []any{nil, nil}, "INTEGER", kindInt},
		{"nulls fall back to declared real", []any{nil}, "REAL", kindFloat},
		{"unknown declared type defaults to text", []any{nil}, "", kindString},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := inferKind(tc.values, tc.declared); got != tc.want {
				t.Errorf("inferKind() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestBuildTableFramePreservesTypesAndNulls(t *testing.T) {
	columns := []string{"id", "name", "score", "active", "notes"}
	declared := []string{"INTEGER", "TEXT", "REAL", "BOOLEAN", "TEXT"}
	raw := [][]any{
		{int64(1), "cpu", float64(0.5), true, nil},
		{int64(2), "mem", nil, false, "ok"},
	}

	frame := buildTableFrame(columns, declared, raw)

	if len(frame.Fields) != len(columns) {
		t.Fatalf("expected %d fields, got %d", len(columns), len(frame.Fields))
	}
	if frame.Fields[0].Len() != 2 {
		t.Fatalf("expected 2 rows, got %d", frame.Fields[0].Len())
	}
	if frame.Fields[0].Type() != data.FieldTypeNullableInt64 {
		t.Errorf("id field type = %s, want nullable int64", frame.Fields[0].Type())
	}
	if frame.Fields[1].Type() != data.FieldTypeNullableString {
		t.Errorf("name field type = %s, want nullable string", frame.Fields[1].Type())
	}
	if frame.Fields[2].Type() != data.FieldTypeNullableFloat64 {
		t.Errorf("score field type = %s, want nullable float64", frame.Fields[2].Type())
	}
	if frame.Fields[3].Type() != data.FieldTypeNullableBool {
		t.Errorf("active field type = %s, want nullable bool", frame.Fields[3].Type())
	}

	// Nulls must survive the conversion.
	if score := frame.Fields[2].At(1).(*float64); score != nil {
		t.Errorf("expected null score, got %v", *score)
	}
	if note := frame.Fields[4].At(1).(*string); note == nil || *note != "ok" {
		t.Errorf("expected notes 'ok', got %v", note)
	}
}

func TestBuildTimeSeriesFrameSortsAndSkipsNonNumeric(t *testing.T) {
	qm := queryModel{Format: FormatTimeSeries, TimeColumn: "ts"}
	columns := []string{"ts", "host", "value"}
	declared := []string{"INTEGER", "TEXT", "REAL"}
	base := time.Date(2025, 12, 9, 20, 0, 0, 0, time.UTC)
	raw := [][]any{
		{base.Add(2 * time.Minute).Unix(), "a", float64(3)},
		{base.Unix(), "a", float64(1)},
		{base.Add(time.Minute).Unix(), "a", float64(2)},
	}

	frame, err := buildTimeSeriesFrame(qm, columns, declared, raw)
	if err != nil {
		t.Fatal(err)
	}

	if len(frame.Fields) != 2 {
		t.Fatalf("expected time + value fields, got %d", len(frame.Fields))
	}
	if frame.Fields[0].Type() != data.FieldTypeTime {
		t.Fatalf("first field type = %s, want time", frame.Fields[0].Type())
	}
	if frame.Fields[1].Name != "value" {
		t.Fatalf("second field = %q, want value", frame.Fields[1].Name)
	}

	for i, want := range []time.Time{base, base.Add(time.Minute), base.Add(2 * time.Minute)} {
		got := frame.Fields[0].At(i).(time.Time)
		if !got.Equal(want) {
			t.Errorf("row %d time = %s, want %s", i, got, want)
		}
	}
	if v := frame.Fields[1].At(0).(*float64); v == nil || *v != 1 {
		t.Errorf("first value = %v, want 1", v)
	}
}

func TestBuildTimeSeriesFrameRequiresNumericColumn(t *testing.T) {
	qm := queryModel{Format: FormatTimeSeries, TimeColumn: "created_at"}
	columns := []string{"created_at", "name"}
	declared := []string{"DATETIME", "TEXT"}
	raw := [][]any{{time.Now(), "deploy"}}

	if _, err := buildTimeSeriesFrame(qm, columns, declared, raw); err == nil {
		t.Fatal("expected an error when there is no numeric column")
	}
}

func TestResolveTimeColumn(t *testing.T) {
	columns := []string{"label", "created_at", "value"}
	declared := []string{"TEXT", "TEXT", "REAL"}
	raw := [][]any{{"x", "2025-12-09T20:00:00Z", float64(1)}}

	// Configured column wins.
	idx, err := resolveTimeColumn("created_at", columns, declared, raw)
	if err != nil || idx != 1 {
		t.Fatalf("resolveTimeColumn(configured) = %d, %v; want 1, nil", idx, err)
	}

	// Auto-detection understands ISO text columns by name.
	idx, err = resolveTimeColumn("", columns, declared, raw)
	if err != nil || idx != 1 {
		t.Fatalf("resolveTimeColumn(auto) = %d, %v; want 1, nil", idx, err)
	}

	// Auto-detection also understands native datetime columns.
	idx, err = resolveTimeColumn(
		"",
		[]string{"label", "recorded", "value"},
		[]string{"TEXT", "DATETIME", "REAL"},
		[][]any{{"x", time.Now(), float64(1)}},
	)
	if err != nil || idx != 1 {
		t.Fatalf("resolveTimeColumn(datetime) = %d, %v; want 1, nil", idx, err)
	}

	// Columns that are not timestamp-like are not picked.
	if _, err := resolveTimeColumn(
		"",
		[]string{"requests", "value"},
		[]string{"INTEGER", "REAL"},
		[][]any{{int64(42), float64(1)}},
	); err == nil {
		t.Fatal("expected an error when no column looks like a timestamp")
	}

	if _, err := resolveTimeColumn("missing", columns, declared, raw); err == nil {
		t.Fatal("expected an error for a configured column that does not exist")
	}
}

func TestEpochToTime(t *testing.T) {
	const seconds = int64(1765300000)

	cases := []struct {
		value float64
		want  int64
	}{
		{float64(seconds), seconds},
		{float64(seconds) * 1e3, seconds},
		{float64(seconds) * 1e6, seconds},
		{float64(seconds) * 1e9, seconds},
	}

	for _, tc := range cases {
		if got := epochToTime(tc.value).Unix(); got != tc.want {
			t.Errorf("epochToTime(%v) = %d, want %d", tc.value, got, tc.want)
		}
	}
}

func TestParseTime(t *testing.T) {
	for _, value := range []string{
		"2024-01-02T03:04:05Z",
		"2024-01-02T03:04:05.123Z",
		"2024-01-02 03:04:05",
		"2024-01-02",
	} {
		if _, ok := parseTime(value); !ok {
			t.Errorf("expected %q to parse as a timestamp", value)
		}
	}

	if _, ok := parseTime("not a date"); ok {
		t.Error("expected invalid timestamp to fail")
	}
	if _, ok := parseTime("   "); ok {
		t.Error("expected blank timestamp to fail")
	}
}
