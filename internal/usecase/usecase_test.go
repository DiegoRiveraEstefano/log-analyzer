package usecase

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/infrastructure/exporter"
)

func sampleEntries() []domain.LogEntry {
	t1 := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 30, 10, 1, 0, 0, time.UTC)
	t3 := time.Date(2026, 12, 30, 10, 2, 0, 0, time.UTC)
	return []domain.LogEntry{
		{
			ID: 1, Source: "app.jsonl", LineNumber: 1, Timestamp: &t1,
			Level: domain.LevelInfo, Format: domain.FormatJSON, Message: "user login",
			Fields: map[string]any{"service": "auth", "status": "200", "latency_ms": "20"},
			Raw:    `{"level":"INFO","service":"auth","status":200}`,
		},
		{
			ID: 2, Source: "app.jsonl", LineNumber: 2, Timestamp: &t2,
			Level: domain.LevelWarn, Format: domain.FormatJSON, Message: "Slow response",
			Fields: map[string]any{"service": "billing", "status": "429", "latency_ms": "900"},
			Raw:    `{"level":"WARN","service":"billing","status":429}`,
		},
		{
			ID: 3, Source: "access.log", LineNumber: 1, Timestamp: &t3,
			Level: domain.LevelError, Format: domain.FormatCLF, Message: "POST /checkout -> 500",
			Fields: map[string]any{"service": "billing", "status": "500", "latency_ms": "2500", "trace_id": "abc"},
			Raw:    `POST /checkout 500`,
		},
	}
}

func TestFilterUseCaseOperators(t *testing.T) {
	uc := NewFilterUseCase()
	entries := sampleEntries()
	t2 := time.Date(2026, 12, 30, 10, 1, 0, 0, time.UTC)

	tests := []struct {
		name    string
		query   domain.FilterQuery
		wantIDs []int
	}{
		{"empty", domain.FilterQuery{}, []int{1, 2, 3}},
		{"invert only returns all", domain.FilterQuery{InvertMatch: true}, []int{1, 2, 3}},
		{"search insensitive", domain.FilterQuery{Search: "slow"}, []int{2}},
		{"search sensitive miss", domain.FilterQuery{Search: "slow", CaseSensitive: true}, nil},
		{"regex grep", domain.FilterQuery{Regex: "429|500"}, []int{2, 3}},
		{"regex invert", domain.FilterQuery{Regex: "500", InvertMatch: true}, []int{1, 2}},
		{"level filter", domain.FilterQuery{Levels: []domain.Level{domain.LevelError}}, []int{3}},
		{"min level", domain.FilterQuery{MinLevel: domain.LevelWarn}, []int{2, 3}},
		{"kv equals", domain.FilterQuery{KeyValues: []domain.KeyValueFilter{{Key: "service", Op: domain.OpEquals, Value: "billing"}}}, []int{2, 3}},
		{"kv not equals", domain.FilterQuery{KeyValues: []domain.KeyValueFilter{{Key: "service", Op: domain.OpNotEquals, Value: "billing"}}}, []int{1}},
		{"kv contains", domain.FilterQuery{KeyValues: []domain.KeyValueFilter{{Key: "service", Op: domain.OpContains, Value: "ill"}}}, []int{2, 3}},
		{"kv regex", domain.FilterQuery{KeyValues: []domain.KeyValueFilter{{Key: "status", Op: domain.OpRegex, Value: "^5"}}}, []int{3}},
		{"kv numeric gte", domain.FilterQuery{KeyValues: []domain.KeyValueFilter{{Key: "status", Op: domain.OpGTE, Value: "429"}}}, []int{2, 3}},
		{"kv numeric gt", domain.FilterQuery{KeyValues: []domain.KeyValueFilter{{Key: "latency_ms", Op: domain.OpGT, Value: "900"}}}, []int{3}},
		{"kv numeric lte", domain.FilterQuery{KeyValues: []domain.KeyValueFilter{{Key: "latency_ms", Op: domain.OpLTE, Value: "900"}}}, []int{1, 2}},
		{"kv numeric lt", domain.FilterQuery{KeyValues: []domain.KeyValueFilter{{Key: "status", Op: domain.OpLT, Value: "400"}}}, []int{1}},
		{"kv exists", domain.FilterQuery{KeyValues: []domain.KeyValueFilter{{Key: "trace_id", Op: domain.OpExists}}}, []int{3}},
		{"since", domain.FilterQuery{Since: &t2}, []int{2, 3}},
		{"until", domain.FilterQuery{Until: &t2}, []int{1, 2}},
		{"source", domain.FilterQuery{Sources: []string{"access"}}, []int{3}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := uc.Apply(entries, tc.query)
			if err != nil {
				t.Fatalf("Apply error: %v", err)
			}
			if len(got) != len(tc.wantIDs) {
				t.Fatalf("got %d entries, want %d", len(got), len(tc.wantIDs))
			}
			for i, id := range tc.wantIDs {
				if got[i].ID != id {
					t.Fatalf("entry[%d].ID = %d, want %d", i, got[i].ID, id)
				}
			}
		})
	}
}

func TestFrequencyUseCase(t *testing.T) {
	uc := NewFrequencyUseCase()
	entries := sampleEntries()
	report := uc.Analyze(entries, entries, domain.FrequencyOptions{TopN: 10})

	if report.TotalEntries != 3 || report.FilteredEntries != 3 {
		t.Fatalf("unexpected totals: %+v", report)
	}
	svc := report.ByField["service"]
	if svc.TotalPresent != 3 || svc.UniqueValues != 2 || svc.TopValues[0].Value != "billing" || svc.TopValues[0].Count != 2 {
		t.Fatalf("unexpected service frequency: %+v", svc)
	}
	if len(report.Timeline) == 0 {
		t.Fatal("expected timeline buckets")
	}

	single := uc.Analyze(entries, entries, domain.FrequencyOptions{Field: "service", TopN: 1})
	if len(single.FieldNames) != 1 || single.FieldNames[0] != "service" {
		t.Fatalf("unexpected single field report: %+v", single.FieldNames)
	}
}

func TestExportUseCase(t *testing.T) {
	reg := exporter.NewDefaultRegistry()
	uc := NewExportUseCase(reg)
	entries := sampleEntries()

	var buf bytes.Buffer
	err := uc.ExportEntries(context.Background(), &buf, entries, domain.ExportOptions{Format: domain.ExportJSON})
	if err != nil {
		t.Fatalf("ExportEntries error: %v", err)
	}
	if buf.Len() == 0 {
		t.Fatal("expected non-empty export buffer")
	}

	outPath := filepath.Join(t.TempDir(), "nested", "out.csv")
	if err := uc.ExportEntriesToFile(context.Background(), outPath, entries, domain.ExportOptions{Format: domain.ExportCSV}); err != nil {
		t.Fatalf("ExportEntriesToFile error: %v", err)
	}
	if info, err := os.Stat(outPath); err != nil || info.Size() == 0 {
		t.Fatalf("expected non-empty file at %s (err=%v)", outPath, err)
	}
}
