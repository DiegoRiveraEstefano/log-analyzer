package exporter

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

// RawExporter emits greppable raw log lines or tab-separated frequency rows.
type RawExporter struct{}

// NewRawExporter creates a RawExporter.
func NewRawExporter() *RawExporter {
	return &RawExporter{}
}

// Format returns ExportRaw.
func (e *RawExporter) Format() domain.ExportFormat {
	return domain.ExportRaw
}

// ExportEntries writes raw lines, optionally prefixed with source:line: like grep -Hn.
func (e *RawExporter) ExportEntries(ctx context.Context, w io.Writer, entries []domain.LogEntry, opts domain.ExportOptions) error {
	var b strings.Builder
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		if opts.IncludeSource && opts.IncludeLineNumbers {
			fmt.Fprintf(&b, "%s:%d:%s\n", entry.Source, entry.LineNumber, entry.Raw)
		} else if opts.IncludeSource {
			fmt.Fprintf(&b, "%s:%s\n", entry.Source, entry.Raw)
		} else if opts.IncludeLineNumbers {
			fmt.Fprintf(&b, "%d:%s\n", entry.LineNumber, entry.Raw)
		} else {
			b.WriteString(entry.Raw)
			b.WriteByte('\n')
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// ExportFrequency writes tab-separated field, value, count, and percentage lines.
func (e *RawExporter) ExportFrequency(ctx context.Context, w io.Writer, report domain.FrequencyReport, _ domain.ExportOptions) error {
	var b strings.Builder
	write := func(field string, items []domain.ValueFrequency) error {
		for _, item := range items {
			if err := ctx.Err(); err != nil {
				return err
			}
			fmt.Fprintf(&b, "%s\t%s\t%d\t%.2f%%\n", field, item.Value, item.Count, item.Percentage)
		}
		return nil
	}
	if err := write("level", report.ByLevel); err != nil {
		return err
	}
	if err := write("format", report.ByFormat); err != nil {
		return err
	}
	if err := write("source", report.BySource); err != nil {
		return err
	}
	for _, field := range report.FieldNames {
		ff, ok := report.ByField[field]
		if !ok {
			continue
		}
		if err := write(field, ff.TopValues); err != nil {
			return err
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}
