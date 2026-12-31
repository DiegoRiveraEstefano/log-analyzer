package exporter

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

// CSVExporter serializes entries or frequency reports as RFC 4180 CSV.
type CSVExporter struct{}

// NewCSVExporter creates a CSVExporter.
func NewCSVExporter() *CSVExporter {
	return &CSVExporter{}
}

// Format returns ExportCSV.
func (e *CSVExporter) Format() domain.ExportFormat {
	return domain.ExportCSV
}

// ExportEntries writes a CSV header followed by one row per entry.
func (e *CSVExporter) ExportEntries(ctx context.Context, w io.Writer, entries []domain.LogEntry, opts domain.ExportOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	cw := csv.NewWriter(w)
	fieldCols := collectFieldColumns(entries, opts.Fields)

	header := []string{"id", "source", "line", "timestamp", "level", "format", "message"}
	header = append(header, fieldCols...)
	if err := cw.Write(header); err != nil {
		return err
	}

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		flat := entry.FlattenedFields()
		row := make([]string, 0, len(header))
		row = append(row,
			strconv.Itoa(entry.ID),
			entry.Source,
			strconv.Itoa(entry.LineNumber),
			formatTimestamp(entry),
			entry.Level.String(),
			string(entry.Format),
			entry.Message,
		)
		for _, col := range fieldCols {
			if val, ok := flat[col]; ok {
				row = append(row, val)
			} else if val, ok := entry.FieldString(col); ok {
				row = append(row, val)
			} else {
				row = append(row, "")
			}
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}

	cw.Flush()
	return cw.Error()
}

// ExportFrequency writes frequency statistics as category,field,value,count,percentage CSV rows.
func (e *CSVExporter) ExportFrequency(ctx context.Context, w io.Writer, report domain.FrequencyReport, _ domain.ExportOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"category", "field", "value", "count", "percentage"}); err != nil {
		return err
	}

	writeGroup := func(category, field string, items []domain.ValueFrequency) error {
		for _, item := range items {
			if err := ctx.Err(); err != nil {
				return err
			}
			row := []string{
				category,
				field,
				item.Value,
				strconv.Itoa(item.Count),
				fmt.Sprintf("%.2f", item.Percentage),
			}
			if err := cw.Write(row); err != nil {
				return err
			}
		}
		return nil
	}

	if err := writeGroup("meta", "level", report.ByLevel); err != nil {
		return err
	}
	if err := writeGroup("meta", "format", report.ByFormat); err != nil {
		return err
	}
	if err := writeGroup("meta", "source", report.BySource); err != nil {
		return err
	}
	for _, field := range report.FieldNames {
		ff, ok := report.ByField[field]
		if !ok {
			continue
		}
		if err := writeGroup("field", field, ff.TopValues); err != nil {
			return err
		}
	}

	cw.Flush()
	return cw.Error()
}
