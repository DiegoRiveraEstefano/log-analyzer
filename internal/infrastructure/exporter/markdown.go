package exporter

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

// MarkdownExporter serializes entries or frequency reports as Markdown tables.
type MarkdownExporter struct{}

// NewMarkdownExporter creates a MarkdownExporter.
func NewMarkdownExporter() *MarkdownExporter {
	return &MarkdownExporter{}
}

// Format returns ExportMarkdown.
func (e *MarkdownExporter) Format() domain.ExportFormat {
	return domain.ExportMarkdown
}

// ExportEntries renders log entries as a Markdown table.
func (e *MarkdownExporter) ExportEntries(ctx context.Context, w io.Writer, entries []domain.LogEntry, opts domain.ExportOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Log Analysis Results\n\nTotal entries: **%d**\n\n", len(entries))

	headers := []string{"ID", "Time", "Level", "Format", "Source:Line", "Message"}
	for _, f := range opts.Fields {
		if f != "" {
			headers = append(headers, f)
		}
	}

	b.WriteString("| " + strings.Join(escapeSlice(headers), " | ") + " |\n")
	seps := make([]string, len(headers))
	for i := range seps {
		seps[i] = "---"
	}
	b.WriteString("| " + strings.Join(seps, " | ") + " |\n")

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		row := []string{
			fmt.Sprintf("%d", entry.ID),
			formatTimestamp(entry),
			entry.Level.String(),
			string(entry.Format),
			fmt.Sprintf("%s:%d", entry.Source, entry.LineNumber),
			entry.Message,
		}
		for _, f := range opts.Fields {
			if f == "" {
				continue
			}
			val, _ := entry.FieldString(f)
			row = append(row, val)
		}
		b.WriteString("| " + strings.Join(escapeSlice(row), " | ") + " |\n")
	}

	_, err := io.WriteString(w, b.String())
	return err
}

// ExportFrequency renders frequency statistics as Markdown tables.
func (e *MarkdownExporter) ExportFrequency(ctx context.Context, w io.Writer, report domain.FrequencyReport, _ domain.ExportOptions) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# Frequency Analysis Report\n\n- Total entries: **%d**\n- Filtered entries: **%d**\n\n",
		report.TotalEntries, report.FilteredEntries)

	writeFreqSection(&b, "By Level", report.ByLevel)
	writeFreqSection(&b, "By Format", report.ByFormat)
	writeFreqSection(&b, "By Source", report.BySource)

	for _, field := range report.FieldNames {
		ff, ok := report.ByField[field]
		if !ok {
			continue
		}
		fmt.Fprintf(&b, "## Field: `%s`\n\n- Present: **%d** (%.1f%% coverage)\n- Unique values: **%d**\n\n",
			escapeMarkdown(field), ff.TotalPresent, ff.Coverage, ff.UniqueValues)
		writeFreqTable(&b, ff.TopValues)
	}

	_, err := io.WriteString(w, b.String())
	return err
}

func writeFreqSection(b *strings.Builder, title string, items []domain.ValueFrequency) {
	if len(items) == 0 {
		return
	}
	fmt.Fprintf(b, "## %s\n\n", title)
	writeFreqTable(b, items)
}

func writeFreqTable(b *strings.Builder, items []domain.ValueFrequency) {
	b.WriteString("| Value | Count | Percentage |\n")
	b.WriteString("| --- | ---: | ---: |\n")
	for _, item := range items {
		fmt.Fprintf(b, "| %s | %d | %.2f%% |\n", escapeMarkdown(item.Value), item.Count, item.Percentage)
	}
	b.WriteString("\n")
}

func escapeSlice(items []string) []string {
	out := make([]string, len(items))
	for i, s := range items {
		out[i] = escapeMarkdown(s)
	}
	return out
}

func escapeMarkdown(s string) string {
	r := strings.ReplaceAll(s, "\r\n", " ")
	r = strings.ReplaceAll(r, "\n", " ")
	r = strings.ReplaceAll(r, "|", "\\|")
	return r
}
