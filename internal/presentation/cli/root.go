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

// BuildInfo holds version metadata injected at link time via -ldflags.
type BuildInfo struct {
	Version string
	Commit  string
	Date    string
}

// String formats build metadata for --version and the version subcommand.
func (b BuildInfo) String() string {
	if b.Version == "" {
		return "dev"
	}
	commit := b.Commit
	if commit == "" {
		commit = "none"
	}
	date := b.Date
	if date == "" {
		date = "unknown"
	}
	return fmt.Sprintf("%s (commit %s, built %s)", b.Version, commit, date)
}

// Dependencies holds the use cases and TUI callback injected into the CLI layer.
type Dependencies struct {
	LoadUC    *usecase.LoadUseCase
	FilterUC  *usecase.FilterUseCase
	FreqUC    *usecase.FrequencyUseCase
	ExportUC  *usecase.ExportUseCase
	LaunchTUI TUILauncher
	BuildInfo BuildInfo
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
		Version:       deps.BuildInfo.String(),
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
		newVersionCmd(deps.BuildInfo),
	)

	return rootCmd
}

func newVersionCmd(info BuildInfo) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print build version metadata",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "log-analyzer %s\n", info.String())
			return err
		},
	}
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
