package exporter

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

// TableExporter renders aligned columnar output and ASCII frequency charts.
type TableExporter struct{}

// NewTableExporter creates a TableExporter.
func NewTableExporter() *TableExporter {
	return &TableExporter{}
}

// Format returns ExportTable.
func (e *TableExporter) Format() domain.ExportFormat {
	return domain.ExportTable
}

// ExportEntries renders entries as an aligned table or expanded detail blocks.
func (e *TableExporter) ExportEntries(ctx context.Context, w io.Writer, entries []domain.LogEntry, opts domain.ExportOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(entries) == 0 {
		_, err := io.WriteString(w, "No matching log entries.\n")
		return err
	}
	if opts.Detail {
		return writeDetailEntries(ctx, w, entries)
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	headers := []string{"ID", "TIME", "LEVEL", "FORMAT", "SOURCE:LINE", "MESSAGE"}
	for _, f := range opts.Fields {
		if f != "" {
			headers = append(headers, strings.ToUpper(f))
		}
	}
	fmt.Fprintln(tw, strings.Join(headers, "\t"))

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		src := filepath.Base(entry.Source)
		if opts.IncludeSource {
			src = entry.Source
		}
		msg := strings.ReplaceAll(entry.Message, "\n", " ")
		row := []string{
			fmt.Sprintf("%d", entry.ID),
			formatTimestamp(entry),
			entry.Level.String(),
			string(entry.Format),
			fmt.Sprintf("%s:%d", src, entry.LineNumber),
			msg,
		}
		for _, f := range opts.Fields {
			if f == "" {
				continue
			}
			val, _ := entry.FieldString(f)
			row = append(row, val)
		}
		fmt.Fprintln(tw, strings.Join(row, "\t"))
	}
	return tw.Flush()
}

func writeDetailEntries(ctx context.Context, w io.Writer, entries []domain.LogEntry) error {
	var b strings.Builder
	for i, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		if i > 0 {
			b.WriteString(strings.Repeat("-", 72) + "\n")
		}
		fmt.Fprintf(&b, "ID: %d | Source: %s:%d | Format: %s | Level: %s | Time: %s\n",
			entry.ID, entry.Source, entry.LineNumber, entry.Format, entry.Level, formatTimestamp(entry))
		fmt.Fprintf(&b, "Message: %s\n", entry.Message)
		keys := entry.SortedFieldKeys()
		if len(keys) > 0 {
			flat := entry.FlattenedFields()
			b.WriteString("Fields:\n")
			for _, k := range keys {
				fmt.Fprintf(&b, "  %s = %s\n", k, flat[k])
			}
		}
		fmt.Fprintf(&b, "Raw: %s\n", entry.Raw)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// ExportFrequency renders aligned frequency tables with ASCII distribution bars.
func (e *TableExporter) ExportFrequency(ctx context.Context, w io.Writer, report domain.FrequencyReport, _ domain.ExportOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	fmt.Fprintf(w, "Frequency Analysis (filtered: %d / total: %d)\n\n", report.FilteredEntries, report.TotalEntries)
	if report.FilteredEntries == 0 {
		_, err := io.WriteString(w, "No matching log entries.\n")
		return err
	}

	writeTableFreqSection(w, "LEVEL", report.ByLevel)
	writeTableFreqSection(w, "FORMAT", report.ByFormat)
	writeTableFreqSection(w, "SOURCE", report.BySource)

	for _, field := range report.FieldNames {
		if err := ctx.Err(); err != nil {
			return err
		}
		ff, ok := report.ByField[field]
		if !ok {
			continue
		}
		title := fmt.Sprintf("FIELD: %s (present: %d, coverage: %.1f%%, unique: %d)",
			field, ff.TotalPresent, ff.Coverage, ff.UniqueValues)
		writeTableFreqSection(w, title, ff.TopValues)
	}

	if len(report.Timeline) > 0 {
		fmt.Fprintln(w, "TIMELINE")
		maxCount := 0
		for _, b := range report.Timeline {
			if b.Count > maxCount {
				maxCount = b.Count
			}
		}
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		for _, b := range report.Timeline {
			fmt.Fprintf(tw, "  %s\t%s\t%d\n", b.Label, renderASCIIBar(b.Count, maxCount, 24), b.Count)
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}

	return nil
}

func writeTableFreqSection(w io.Writer, title string, items []domain.ValueFrequency) {
	if len(items) == 0 {
		return
	}
	fmt.Fprintln(w, title)
	maxCount := 0
	for _, item := range items {
		if item.Count > maxCount {
			maxCount = item.Count
		}
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, item := range items {
		val := item.Value
		if len(val) > 48 {
			val = val[:45] + "..."
		}
		fmt.Fprintf(tw, "  %s\t%s\t%d\t%5.1f%%\n", val, renderASCIIBar(item.Count, maxCount, 20), item.Count, item.Percentage)
	}
	_ = tw.Flush()
	fmt.Fprintln(w)
}

func renderASCIIBar(count, maxCount, width int) string {
	if maxCount <= 0 || count <= 0 || width <= 0 {
		return ""
	}
	filled := int(float64(count) / float64(maxCount) * float64(width))
	if filled == 0 {
		filled = 1
	}
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}
