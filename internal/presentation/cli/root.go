package cli

import (
	"fmt"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/usecase"
	"github.com/spf13/cobra"
)

// TUILauncher starts the interactive TUI with loaded entries and an optional initial filter.
type TUILauncher func(
	entries []domain.LogEntry,
	sources []string,
	initialQuery domain.FilterQuery,
	warnings []domain.LoadWarning,
) error

// Dependencies holds the use cases and TUI callback injected into the CLI layer.
type Dependencies struct {
	LoadUC    *usecase.LoadUseCase
	FilterUC  *usecase.FilterUseCase
	FreqUC    *usecase.FrequencyUseCase
	ExportUC  *usecase.ExportUseCase
	LaunchTUI TUILauncher
}

// NewRootCmd constructs the root Cobra command and registers all subcommands.
func NewRootCmd(deps Dependencies) *cobra.Command {
	var flags FilterFlags

	rootCmd := &cobra.Command{
		Use:   "log-analyzer [paths...]",
		Short: "Analyze structured and unstructured logs via CLI and interactive TUI",
		Long: "log-analyzer inspects single log files, folders (including .gz archives), or stdin.\n" +
			"It auto-detects JSON, Logfmt, CLF/Combined, Syslog, and Plain formats,\n" +
			"supports greppable regex and key=value filtering, frequency analysis, and multi-format export.",
		Args:          cobra.ArbitraryArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 && !hasPipedStdin(cmd.InOrStdin()) {
				return cmd.Help()
			}
			return runTUI(cmd, deps, args, &flags)
		},
	}

	flags.Bind(rootCmd)

	rootCmd.AddCommand(
		newTUICmd(deps),
		newSearchCmd(deps),
		newStatsCmd(deps),
		newInspectCmd(deps),
		newExportCmd(deps),
	)

	return rootCmd
}

func runTUI(cmd *cobra.Command, deps Dependencies, args []string, flags *FilterFlags) error {
	if deps.LaunchTUI == nil {
		return fmt.Errorf("TUI launcher is not configured")
	}

	query, err := flags.ToFilterQuery()
	if err != nil {
		return err
	}

	res, err := loadFromArgs(cmd, deps, args, flags.ToLoadOptions())
	if err != nil {
		return err
	}

	return deps.LaunchTUI(res.Entries, res.Sources, query, res.Warnings)
}
