package main

import (
	"fmt"
	"os"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/infrastructure/exporter"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/infrastructure/parser"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/infrastructure/source"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/presentation/cli"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/presentation/tui"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/usecase"
)

var (
	version   = "dev"
	commit    = "none"
	buildDate = "unknown"
)

func main() {
	logParser := parser.NewCompositeParser()
	logSource := source.NewFileSystemSource(logParser)
	registry := exporter.NewDefaultRegistry()

	loadUC := usecase.NewLoadUseCase(logSource)
	filterUC := usecase.NewFilterUseCase()
	freqUC := usecase.NewFrequencyUseCase()
	exportUC := usecase.NewExportUseCase(registry)

	deps := cli.Dependencies{
		LoadUC:   loadUC,
		FilterUC: filterUC,
		FreqUC:   freqUC,
		ExportUC: exportUC,
		BuildInfo: cli.BuildInfo{
			Version: version,
			Commit:  commit,
			Date:    buildDate,
		},
		LaunchTUI: func(
			entries []domain.LogEntry,
			sources []string,
			initialQuery domain.FilterQuery,
			warnings []domain.LoadWarning,
		) error {
			return tui.Run(tui.Config{
				Entries:      entries,
				Sources:      sources,
				InitialQuery: initialQuery,
				Warnings:     warnings,
				FilterUC:     filterUC,
				FreqUC:       freqUC,
				ExportUC:     exportUC,
			})
		},
	}

	rootCmd := cli.NewRootCmd(deps)
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
