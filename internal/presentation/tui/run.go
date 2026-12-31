package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/usecase"
)

// Config provides loaded data and use cases to start the interactive TUI.
type Config struct {
	Entries      []domain.LogEntry
	Sources      []string
	InitialQuery domain.FilterQuery
	Warnings     []domain.LoadWarning
	FilterUC     *usecase.FilterUseCase
	FreqUC       *usecase.FrequencyUseCase
	ExportUC     *usecase.ExportUseCase
}

// Run launches the Bubble Tea v2 program and blocks until exit.
func Run(cfg Config) error {
	model := NewAppModel(cfg)
	p := tea.NewProgram(model)
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("run TUI: %w", err)
	}
	return nil
}
