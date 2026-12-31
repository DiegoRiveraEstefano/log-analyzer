package domain

import (
	"encoding/json"
	"testing"
)

func TestParseLevel(t *testing.T) {
	tests := []struct {
		in   string
		want Level
	}{
		{"trace", LevelTrace},
		{"TRC", LevelTrace},
		{"debug", LevelDebug},
		{"DBG", LevelDebug},
		{"info", LevelInfo},
		{"INF", LevelInfo},
		{"warn", LevelWarn},
		{"WARNING", LevelWarn},
		{"wrn", LevelWarn},
		{"error", LevelError},
		{"ERR", LevelError},
		{"severe", LevelError},
		{"fatal", LevelFatal},
		{"CRIT", LevelFatal},
		{"panic", LevelFatal},
		{"other", LevelUnknown},
	}

	for _, tc := range tests {
		if got := ParseLevel(tc.in); got != tc.want {
			t.Errorf("ParseLevel(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if !(LevelFatal.Severity() > LevelError.Severity() && LevelError.Severity() > LevelWarn.Severity()) {
		t.Fatal("expected strict severity ordering")
	}
}

func TestLogEntryFieldLookupAndFlattening(t *testing.T) {
	entry := LogEntry{
		Level:   LevelError,
		Format:  FormatJSON,
		Source:  "app.jsonl",
		Message: "boom",
		Fields: map[string]any{
			"order_id": json.Number("9876543210123"),
			"http": map[string]any{
				"status": json.Number("504"),
				"method": "POST",
			},
		},
	}

	if got, ok := entry.FieldString("order_id"); !ok || got != "9876543210123" {
		t.Fatalf("order_id = (%q, %v), want exact integer string", got, ok)
	}
	if got, ok := entry.FieldString("http.status"); !ok || got != "504" {
		t.Fatalf("http.status = (%q, %v), want (504, true)", got, ok)
	}
	if got, ok := entry.FieldString("HTTP.METHOD"); !ok || got != "POST" {
		t.Fatalf("case-insensitive nested lookup = (%q, %v), want (POST, true)", got, ok)
	}
	if got, ok := entry.FieldString("_level"); !ok || got != "ERROR" {
		t.Fatalf("virtual _level = (%q, %v), want (ERROR, true)", got, ok)
	}

	flat := entry.FlattenedFields()
	if flat["http.status"] != "504" || flat["http.method"] != "POST" || flat["order_id"] != "9876543210123" {
		t.Fatalf("unexpected flattened fields: %#v", flat)
	}
}

func TestParseKeyValueFilter(t *testing.T) {
	tests := []struct {
		expr    string
		wantKey string
		wantOp  KVOperator
		wantVal string
		wantErr bool
	}{
		{"service=auth", "service", OpEquals, "auth", false},
		{`msg="hello world"`, "msg", OpEquals, "hello world", false},
		{"env!=dev", "env", OpNotEquals, "dev", false},
		{"path~=api", "path", OpContains, "api", false},
		{"path=~^/api/v\\d", "path", OpRegex, "^/api/v\\d", false},
		{"status>=500", "status", OpGTE, "500", false},
		{"latency>100", "latency", OpGT, "100", false},
		{"retries<=3", "retries", OpLTE, "3", false},
		{"code<400", "code", OpLT, "400", false},
		{"user.id:*", "user.id", OpExists, "", false},
		{"exists:trace_id", "trace_id", OpExists, "", false},
		{"", "", "", "", true},
		{"badexpr", "", "", "", true},
		{"=val", "", "", "", true},
		{"key=", "", "", "", true},
	}

	for _, tc := range tests {
		got, err := ParseKeyValueFilter(tc.expr)
		if (err != nil) != tc.wantErr {
			t.Errorf("ParseKeyValueFilter(%q) err=%v, wantErr=%v", tc.expr, err, tc.wantErr)
			continue
		}
		if tc.wantErr {
			continue
		}
		if got.Key != tc.wantKey || got.Op != tc.wantOp || got.Value != tc.wantVal {
			t.Errorf("ParseKeyValueFilter(%q) = %+v, want {%q %q %q}", tc.expr, got, tc.wantKey, tc.wantOp, tc.wantVal)
		}
	}
}

func TestParseQueryStringAndChips(t *testing.T) {
	q, err := ParseQueryString(`level:error,warn minlevel:warn format:json source:app service=billing status>=500 user.id:* /timeout|panic/i "payment failed"`)
	if err != nil {
		t.Fatalf("ParseQueryString error: %v", err)
	}
	if len(q.Levels) != 2 || q.MinLevel != LevelWarn {
		t.Fatalf("unexpected levels: %+v min=%q", q.Levels, q.MinLevel)
	}
	if len(q.Formats) != 1 || q.Formats[0] != FormatJSON {
		t.Fatalf("unexpected formats: %+v", q.Formats)
	}
	if len(q.Sources) != 1 || q.Sources[0] != "app" {
		t.Fatalf("unexpected sources: %+v", q.Sources)
	}
	if len(q.KeyValues) != 3 {
		t.Fatalf("expected 3 kv filters, got %+v", q.KeyValues)
	}
	if q.Regex != "timeout|panic" || q.CaseSensitive {
		t.Fatalf("unexpected regex=%q caseSensitive=%v", q.Regex, q.CaseSensitive)
	}
	if q.Search != "payment failed" {
		t.Fatalf("unexpected search=%q", q.Search)
	}

	chips := q.ActiveChips()
	if len(chips) == 0 {
		t.Fatal("expected active chips")
	}
	before := len(chips)
	q.RemoveChip("search")
	q.RemoveChip("level:ERROR")
	q.RemoveChip("kv:0")
	after := len(q.ActiveChips())
	if after != before-3 {
		t.Fatalf("chip count after removal = %d, want %d", after, before-3)
	}
}
