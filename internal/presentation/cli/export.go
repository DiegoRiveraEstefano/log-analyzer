package cli

import (
	"fmt"
	"strings"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
	"github.com/spf13/cobra"
)

func newExportCmd(deps Dependencies) *cobra.Command {
	var (
		flags      FilterFlags
		exportType string
		formatRaw  string
		outPath    string
		fieldsRaw  string
		topN       int
		pretty     bool
		detail     bool
		lineNumber bool
	)

	cmd := &cobra.Command{
		Use:   "export [paths...]",
		Short: "Export filtered log queries or frequency reports in JSON, JSONL, CSV, Markdown, Raw, or Table format",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			query, err := flags.ToFilterQuery()
			if err != nil {
				return err
			}

			kind := strings.ToLower(strings.TrimSpace(exportType))
			if kind != "logs" && kind != "stats" {
				return fmt.Errorf("invalid --type %q (expected 'logs' or 'stats')", exportType)
			}

			expFmt, err := domain.ParseExportFormat(formatRaw)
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

			opts := domain.ExportOptions{
				Format:             expFmt,
				Pretty:             pretty,
				Fields:             splitFields(fieldsRaw),
				IncludeLineNumbers: lineNumber || strings.EqualFold(formatRaw, "grep"),
				IncludeSource:      strings.EqualFold(formatRaw, "grep"),
				Detail:             detail,
			}

			if kind == "stats" {
				report := deps.FreqUC.Analyze(res.Entries, filtered, domain.FrequencyOptions{TopN: topN})
				if outPath == "" || outPath == "-" {
					return deps.ExportUC.ExportFrequency(cmd.Context(), cmd.OutOrStdout(), report, opts)
				}
				if err := deps.ExportUC.ExportFrequencyToFile(cmd.Context(), outPath, report, opts); err != nil {
					return err
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "Exported frequency report (%s) to %s\n", expFmt, outPath)
				return nil
			}

			if outPath == "" || outPath == "-" {
				return deps.ExportUC.ExportEntries(cmd.Context(), cmd.OutOrStdout(), filtered, opts)
			}
			if err := deps.ExportUC.ExportEntriesToFile(cmd.Context(), outPath, filtered, opts); err != nil {
				return err
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "Exported %d entries (%s) to %s\n", len(filtered), expFmt, outPath)
			return nil
		},
	}

	flags.Bind(cmd)
	fs := cmd.Flags()
	fs.StringVar(&exportType, "type", "logs", "Data to export: logs or stats")
	fs.StringVarP(&formatRaw, "format", "f", "json", "Export format: json, jsonl, csv, markdown, raw, table")
	fs.StringVarP(&outPath, "out", "o", "-", "Output file path ('-' for stdout)")
	fs.StringVar(&fieldsRaw, "fields", "", "Comma-separated fields to include in exported logs")
	fs.IntVar(&topN, "top", 20, "Top N values per field when --type=stats")
	fs.BoolVar(&pretty, "pretty", true, "Pretty-print JSON output")
	fs.BoolVar(&detail, "detail", false, "Use expanded detail format when --format=table")
	fs.BoolVarP(&lineNumber, "line-number", "n", false, "Include line numbers when --format=raw")

	return cmd
}
