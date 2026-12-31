package cli

import (
	"fmt"
	"strings"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
	"github.com/spf13/cobra"
)

func newSearchCmd(deps Dependencies) *cobra.Command {
	var (
		flags      FilterFlags
		output     string
		outFile    string
		lineNumber bool
		detail     bool
		fieldsRaw  string
		limit      int
		offset     int
		pretty     bool
	)

	cmd := &cobra.Command{
		Use:     "search [paths...]",
		Aliases: []string{"query", "grep"},
		Short:   "Filter and display matching log entries",
		Args:    cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			query, err := flags.ToFilterQuery()
			if err != nil {
				return err
			}

			outLower := strings.ToLower(strings.TrimSpace(output))
			includeSource := false
			includeLine := lineNumber
			if outLower == "grep" {
				includeSource = true
				includeLine = true
			}

			expFmt, err := domain.ParseExportFormat(outLower)
			if err != nil {
				return err
			}

			res, err := loadFromArgs(cmd, deps, args, flags.ToLoadOptions())
			printWarnings(cmd.ErrOrStderr(), res.Warnings)
			if err != nil {
				return err
			}

			filtered, err := deps.FilterUC.Apply(res.Entries, query)
			if err != nil {
				return err
			}

			filtered = applySlice(filtered, offset, limit)

			opts := domain.ExportOptions{
				Format:             expFmt,
				Pretty:             pretty,
				Fields:             splitFields(fieldsRaw),
				IncludeLineNumbers: includeLine,
				IncludeSource:      includeSource,
				Detail:             detail,
			}

			if outFile != "" {
				if err := deps.ExportUC.ExportEntriesToFile(cmd.Context(), outFile, filtered, opts); err != nil {
					return err
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "Exported %d entries to %s\n", len(filtered), outFile)
				return nil
			}
			return deps.ExportUC.ExportEntries(cmd.Context(), cmd.OutOrStdout(), filtered, opts)
		},
	}

	flags.Bind(cmd)
	fs := cmd.Flags()
	fs.StringVarP(&output, "output", "o", "table", "Output format: table, raw, grep, json, jsonl, csv, markdown")
	fs.StringVar(&outFile, "out-file", "", "Write output to a file instead of stdout")
	fs.BoolVarP(&lineNumber, "line-number", "n", false, "Include line numbers in raw/grep output")
	fs.BoolVar(&detail, "detail", false, "Show expanded multi-line detail view in table output")
	fs.StringVar(&fieldsRaw, "fields", "", "Comma-separated list of fields to include")
	fs.IntVar(&limit, "limit", 0, "Maximum number of entries to display (0 = unlimited)")
	fs.IntVar(&offset, "offset", 0, "Skip the first N matching entries")
	fs.BoolVar(&pretty, "pretty", true, "Pretty-print JSON output")

	return cmd
}

func applySlice(entries []domain.LogEntry, offset, limit int) []domain.LogEntry {
	if offset > 0 {
		if offset >= len(entries) {
			return nil
		}
		entries = entries[offset:]
	}
	if limit > 0 && limit < len(entries) {
		entries = entries[:limit]
	}
	return entries
}
