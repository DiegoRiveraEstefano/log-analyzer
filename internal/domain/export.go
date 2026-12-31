package domain

import (
	"fmt"
	"strings"
)

// ExportFormat identifies an output serialization format.
type ExportFormat string

const (
	ExportJSON     ExportFormat = "json"
	ExportJSONL    ExportFormat = "jsonl"
	ExportCSV      ExportFormat = "csv"
	ExportMarkdown ExportFormat = "markdown"
	ExportRaw      ExportFormat = "raw"
	ExportTable    ExportFormat = "table"
)

// ParseExportFormat normalizes an export format string and common aliases.
func ParseExportFormat(s string) (ExportFormat, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "json":
		return ExportJSON, nil
	case "jsonl", "ndjson":
		return ExportJSONL, nil
	case "csv":
		return ExportCSV, nil
	case "markdown", "md":
		return ExportMarkdown, nil
	case "raw", "text", "txt", "grep":
		return ExportRaw, nil
	case "table":
		return ExportTable, nil
	default:
		return "", fmt.Errorf("unsupported export format %q (supported: json, jsonl, csv, markdown, raw, table)", s)
	}
}

// String returns the canonical export format identifier.
func (f ExportFormat) String() string {
	return string(f)
}

// AllExportFormats returns all supported export formats in display order.
func AllExportFormats() []ExportFormat {
	return []ExportFormat{
		ExportJSON,
		ExportJSONL,
		ExportCSV,
		ExportMarkdown,
		ExportRaw,
		ExportTable,
	}
}

// ExportOptions configures how entries or frequency reports are serialized.
type ExportOptions struct {
	Format             ExportFormat
	Pretty             bool
	Fields             []string
	IncludeLineNumbers bool
	IncludeSource      bool
	Detail             bool
}
