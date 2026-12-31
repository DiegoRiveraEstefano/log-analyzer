package usecase

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

// ExportUseCase coordinates exporting log entries and frequency reports via registered exporters.
type ExportUseCase struct {
	registry domain.ExporterRegistry
}

// NewExportUseCase constructs an ExportUseCase.
func NewExportUseCase(registry domain.ExporterRegistry) *ExportUseCase {
	return &ExportUseCase{registry: registry}
}

// Formats returns all available export formats.
func (uc *ExportUseCase) Formats() []domain.ExportFormat {
	return uc.registry.Formats()
}

// ExportEntries writes entries to w using the exporter matching opts.Format.
func (uc *ExportUseCase) ExportEntries(ctx context.Context, w io.Writer, entries []domain.LogEntry, opts domain.ExportOptions) error {
	exp, err := uc.registry.Get(opts.Format)
	if err != nil {
		return err
	}
	return exp.ExportEntries(ctx, w, entries, opts)
}

// ExportEntriesToFile creates parent directories if needed and writes entries to filePath.
func (uc *ExportUseCase) ExportEntriesToFile(ctx context.Context, filePath string, entries []domain.LogEntry, opts domain.ExportOptions) error {
	return writeToFile(filePath, func(w io.Writer) error {
		return uc.ExportEntries(ctx, w, entries, opts)
	})
}

// ExportFrequency writes a FrequencyReport to w using the exporter matching opts.Format.
func (uc *ExportUseCase) ExportFrequency(ctx context.Context, w io.Writer, report domain.FrequencyReport, opts domain.ExportOptions) error {
	exp, err := uc.registry.Get(opts.Format)
	if err != nil {
		return err
	}
	return exp.ExportFrequency(ctx, w, report, opts)
}

// ExportFrequencyToFile creates parent directories if needed and writes a FrequencyReport to filePath.
func (uc *ExportUseCase) ExportFrequencyToFile(ctx context.Context, filePath string, report domain.FrequencyReport, opts domain.ExportOptions) error {
	return writeToFile(filePath, func(w io.Writer) error {
		return uc.ExportFrequency(ctx, w, report, opts)
	})
}

func writeToFile(filePath string, fn func(w io.Writer) error) error {
	dir := filepath.Dir(filePath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create output directory %s: %w", dir, err)
		}
	}

	f, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("create output file %s: %w", filePath, err)
	}

	if err := fn(f); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close output file %s: %w", filePath, err)
	}
	return nil
}
