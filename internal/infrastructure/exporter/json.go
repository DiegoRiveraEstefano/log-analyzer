package exporter

import (
	"context"
	"encoding/json"
	"io"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

// JSONExporter serializes entries or frequency reports as JSON.
type JSONExporter struct{}

// NewJSONExporter creates a JSONExporter.
func NewJSONExporter() *JSONExporter {
	return &JSONExporter{}
}

// Format returns ExportJSON.
func (e *JSONExporter) Format() domain.ExportFormat {
	return domain.ExportJSON
}

// ExportEntries writes a JSON array of normalized log entries.
func (e *JSONExporter) ExportEntries(ctx context.Context, w io.Writer, entries []domain.LogEntry, opts domain.ExportOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dtos := make([]entryDTO, len(entries))
	for i, entry := range entries {
		dtos[i] = toEntryDTO(entry, opts.Fields)
	}
	return encodeJSON(w, dtos, opts.Pretty)
}

// ExportFrequency writes a JSON object representing the FrequencyReport.
func (e *JSONExporter) ExportFrequency(ctx context.Context, w io.Writer, report domain.FrequencyReport, opts domain.ExportOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return encodeJSON(w, report, opts.Pretty)
}

func encodeJSON(w io.Writer, v any, pretty bool) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if pretty {
		enc.SetIndent("", "  ")
	}
	return enc.Encode(v)
}
