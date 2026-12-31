package domain

import (
	"context"
	"io"
)

// LoadOptions configures file and directory discovery when loading logs.
type LoadOptions struct {
	Recursive    bool
	Glob         string
	MaxLineBytes int
}

// LoadWarning records a non-fatal error encountered while loading a source.
type LoadWarning struct {
	Source string
	Err    error
}

// LogParser parses a single raw log line into a structured LogEntry.
type LogParser interface {
	Name() Format
	Parse(line string) (*LogEntry, bool)
}

// LogSourceRepository discovers and loads log entries from files, folders, or readers.
type LogSourceRepository interface {
	Discover(ctx context.Context, paths []string, opts LoadOptions) ([]string, error)
	Load(ctx context.Context, paths []string, opts LoadOptions) ([]LogEntry, []LoadWarning, error)
	LoadReader(ctx context.Context, sourceName string, r io.Reader) ([]LogEntry, error)
}

// Exporter serializes log entries or frequency reports in a specific format.
type Exporter interface {
	Format() ExportFormat
	ExportEntries(ctx context.Context, w io.Writer, entries []LogEntry, opts ExportOptions) error
	ExportFrequency(ctx context.Context, w io.Writer, report FrequencyReport, opts ExportOptions) error
}

// ExporterRegistry resolves exporters by format.
type ExporterRegistry interface {
	Get(format ExportFormat) (Exporter, error)
	Formats() []ExportFormat
}
