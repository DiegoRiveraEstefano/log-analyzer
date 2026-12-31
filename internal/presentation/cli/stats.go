package cli

import (
	"fmt"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
	"github.com/spf13/cobra"
)

func newStatsCmd(deps Dependencies) *cobra.Command {
	var (
		flags   FilterFlags
		field   string
		topN    int
		output  string
		outFile string
		pretty  bool
	)

	cmd := &cobra.Command{
		Use:     "stats [paths...]",
		Aliases: []string{"freq", "frequency"},
		Short:   "Compute frequency analysis for levels, formats, sources, and parsed fields",
		Args:    cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			query, err := flags.ToFilterQuery()
			if err != nil {
				return err
			}

			expFmt, err := domain.ParseExportFormat(output)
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

			report := deps.FreqUC.Analyze(res.Entries, filtered, domain.FrequencyOptions{
				TopN:  topN,
				Field: field,
			})

			opts := domain.ExportOptions{
				Format: expFmt,
				Pretty: pretty,
			}

			if outFile != "" {
				if err := deps.ExportUC.ExportFrequencyToFile(cmd.Context(), outFile, report, opts); err != nil {
					return err
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "Exported frequency report to %s\n", outFile)
				return nil
			}
			return deps.ExportUC.ExportFrequency(cmd.Context(), cmd.OutOrStdout(), report, opts)
		},
	}

	flags.Bind(cmd)
	fs := cmd.Flags()
	fs.StringVar(&field, "field", "", "Focus frequency analysis on a single field name")
	fs.IntVar(&topN, "top", 10, "Number of top values to show per field")
	fs.StringVarP(&output, "output", "o", "table", "Output format: table, json, jsonl, csv, markdown, raw")
	fs.StringVar(&outFile, "out-file", "", "Write output to a file instead of stdout")
	fs.BoolVar(&pretty, "pretty", true, "Pretty-print JSON output")

	return cmd
}
