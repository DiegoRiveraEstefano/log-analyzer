package exporter

import (
	"context"
	"encoding/json"
	"io"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

type frequencyRowDTO struct {
	Category   string  `json:"category"`
	Field      string  `json:"field"`
	Value      string  `json:"value"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

// JSONLExporter serializes entries or frequency rows as newline-delimited JSON.
type JSONLExporter struct{}

// NewJSONLExporter creates a JSONLExporter.
func NewJSONLExporter() *JSONLExporter {
	return &JSONLExporter{}
}

// Format returns ExportJSONL.
func (e *JSONLExporter) Format() domain.ExportFormat {
	return domain.ExportJSONL
}

// ExportEntries writes one compact JSON object per log entry.
func (e *JSONLExporter) ExportEntries(ctx context.Context, w io.Writer, entries []domain.LogEntry, opts domain.ExportOptions) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := enc.Encode(toEntryDTO(entry, opts.Fields)); err != nil {
			return err
		}
	}
	return nil
}

// ExportFrequency writes one JSON object per frequency row.
func (e *JSONLExporter) ExportFrequency(ctx context.Context, w io.Writer, report domain.FrequencyReport, _ domain.ExportOptions) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)

	writeRows := func(category, field string, items []domain.ValueFrequency) error {
		for _, item := range items {
			if err := ctx.Err(); err != nil {
				return err
			}
			row := frequencyRowDTO{
				Category:   category,
				Field:      field,
				Value:      item.Value,
				Count:      item.Count,
				Percentage: item.Percentage,
			}
			if err := enc.Encode(row); err != nil {
				return err
			}
		}
		return nil
	}

	if err := writeRows("meta", "level", report.ByLevel); err != nil {
		return err
	}
	if err := writeRows("meta", "format", report.ByFormat); err != nil {
		return err
	}
	if err := writeRows("meta", "source", report.BySource); err != nil {
		return err
	}
	for _, field := range report.FieldNames {
		ff, ok := report.ByField[field]
		if !ok {
			continue
		}
		if err := writeRows("field", field, ff.TopValues); err != nil {
			return err
		}
	}
	return nil
}
