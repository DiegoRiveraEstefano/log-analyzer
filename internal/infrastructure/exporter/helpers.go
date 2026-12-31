package exporter

import (
	"slices"
	"sort"
	"time"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

type entryDTO struct {
	ID        int               `json:"id"`
	Source    string            `json:"source"`
	Line      int               `json:"line"`
	Timestamp string            `json:"timestamp,omitempty"`
	Level     string            `json:"level"`
	Format    string            `json:"format"`
	Message   string            `json:"message"`
	Fields    map[string]string `json:"fields,omitempty"`
	Raw       string            `json:"raw"`
}

func toEntryDTO(e domain.LogEntry, selectedFields []string) entryDTO {
	ts := e.RawTime
	if e.Timestamp != nil {
		ts = e.Timestamp.Format(time.RFC3339Nano)
	}
	flat := e.FlattenedFields()
	if len(selectedFields) > 0 {
		filtered := make(map[string]string, len(selectedFields))
		for _, k := range selectedFields {
			if val, ok := flat[k]; ok {
				filtered[k] = val
			} else if val, ok := e.FieldString(k); ok {
				filtered[k] = val
			}
		}
		flat = filtered
	}
	return entryDTO{
		ID:        e.ID,
		Source:    e.Source,
		Line:      e.LineNumber,
		Timestamp: ts,
		Level:     e.Level.String(),
		Format:    string(e.Format),
		Message:   e.Message,
		Fields:    flat,
		Raw:       e.Raw,
	}
}

func formatTimestamp(e domain.LogEntry) string {
	if e.Timestamp != nil {
		return e.Timestamp.Format(time.RFC3339)
	}
	return e.RawTime
}

func collectFieldColumns(entries []domain.LogEntry, explicit []string) []string {
	if len(explicit) > 0 {
		out := make([]string, 0, len(explicit))
		for _, f := range explicit {
			if f != "" && !slices.Contains(out, f) {
				out = append(out, f)
			}
		}
		return out
	}

	seen := make(map[string]struct{})
	for _, e := range entries {
		for k := range e.FlattenedFields() {
			seen[k] = struct{}{}
		}
	}
	cols := make([]string, 0, len(seen))
	for k := range seen {
		cols = append(cols, k)
	}
	sort.Strings(cols)
	return cols
}
