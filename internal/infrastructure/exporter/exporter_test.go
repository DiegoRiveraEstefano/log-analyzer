package exporter

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

func TestAllExportersEntriesAndFrequency(t *testing.T) {
	ts := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	entries := []domain.LogEntry{
		{
			ID: 1, Source: "app.jsonl", LineNumber: 1, Timestamp: &ts,
			Level: domain.LevelError, Format: domain.FormatJSON, Message: "pipe | failure",
			Fields: map[string]any{"service": "billing", "status": "500"},
			Raw:    `{"level":"ERROR","msg":"pipe | failure"}`,
		},
	}
	report := domain.FrequencyReport{
		TotalEntries:    1,
		FilteredEntries: 1,
		ByLevel:         []domain.ValueFrequency{{Value: "ERROR", Count: 1, Percentage: 100}},
		ByFormat:        []domain.ValueFrequency{{Value: "json", Count: 1, Percentage: 100}},
		BySource:        []domain.ValueFrequency{{Value: "app.jsonl", Count: 1, Percentage: 100}},
		FieldNames:      []string{"service"},
		ByField: map[string]domain.FieldFrequency{
			"service": {
				Field: "service", TotalPresent: 1, Coverage: 100, UniqueValues: 1,
				TopValues: []domain.ValueFrequency{{Value: "billing", Count: 1, Percentage: 100}},
			},
		},
		Timeline: []domain.TimelineBucket{{Label: "10:00", Start: ts, Count: 1}},
	}

	reg := NewDefaultRegistry()
	ctx := context.Background()

	for _, f := range domain.AllExportFormats() {
		exp, err := reg.Get(f)
		if err != nil {
			t.Fatalf("Get(%s): %v", f, err)
		}

		var entriesBuf bytes.Buffer
		err = exp.ExportEntries(ctx, &entriesBuf, entries, domain.ExportOptions{
			Format:             f,
			Pretty:             true,
			IncludeLineNumbers: true,
			IncludeSource:      true,
		})
		if err != nil {
			t.Fatalf("%s ExportEntries error: %v", f, err)
		}
		if entriesBuf.Len() == 0 {
			t.Fatalf("%s ExportEntries produced empty output", f)
		}

		var freqBuf bytes.Buffer
		err = exp.ExportFrequency(ctx, &freqBuf, report, domain.ExportOptions{Format: f, Pretty: true})
		if err != nil {
			t.Fatalf("%s ExportFrequency error: %v", f, err)
		}
		if freqBuf.Len() == 0 {
			t.Fatalf("%s ExportFrequency produced empty output", f)
		}

		switch f {
		case domain.ExportJSON:
			var arr []map[string]any
			if err := json.Unmarshal(entriesBuf.Bytes(), &arr); err != nil || len(arr) != 1 {
				t.Fatalf("invalid JSON entries: err=%v len=%d", err, len(arr))
			}
		case domain.ExportJSONL:
			lines := strings.Split(strings.TrimSpace(entriesBuf.String()), "\n")
			if len(lines) != 1 {
				t.Fatalf("expected 1 JSONL line, got %d", len(lines))
			}
		case domain.ExportCSV:
			rows, err := csv.NewReader(strings.NewReader(entriesBuf.String())).ReadAll()
			if err != nil || len(rows) != 2 {
				t.Fatalf("invalid CSV entries: err=%v rows=%d", err, len(rows))
			}
		case domain.ExportMarkdown:
			if !strings.Contains(entriesBuf.String(), `pipe \| failure`) {
				t.Fatalf("expected escaped markdown pipe, got:\n%s", entriesBuf.String())
			}
		case domain.ExportRaw:
			if !strings.HasPrefix(entriesBuf.String(), "app.jsonl:1:") {
				t.Fatalf("expected grep prefix, got %q", entriesBuf.String())
			}
		case domain.ExportTable:
			if !strings.Contains(freqBuf.String(), "█") {
				t.Fatalf("expected ASCII bar in table frequency report")
			}
		}
	}
}
