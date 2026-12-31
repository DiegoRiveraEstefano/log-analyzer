package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
	"github.com/spf13/cobra"
)

func newInspectCmd(deps Dependencies) *cobra.Command {
	var (
		lineNum int
		entryID int
	)

	cmd := &cobra.Command{
		Use:   "inspect <path>",
		Short: "Show full parsed detail for a single log line",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if lineNum <= 0 && entryID <= 0 {
				return fmt.Errorf("specify --line <n> or --id <n>")
			}

			res, err := loadFromArgs(cmd, deps, args, domain.LoadOptions{Recursive: true})
			printWarnings(cmd.ErrOrStderr(), res.Warnings)
			if err != nil {
				return err
			}

			var found *domain.LogEntry
			for i := range res.Entries {
				e := &res.Entries[i]
				if entryID > 0 && e.ID == entryID {
					found = e
					break
				}
				if lineNum > 0 && e.LineNumber == lineNum {
					found = e
					break
				}
			}

			if found == nil {
				if entryID > 0 {
					return fmt.Errorf("no entry found with id %d in %s", entryID, args[0])
				}
				return fmt.Errorf("no entry found at line %d in %s", lineNum, args[0])
			}

			_, err = fmt.Fprint(cmd.OutOrStdout(), renderEntryDetail(*found))
			return err
		},
	}

	fs := cmd.Flags()
	fs.IntVar(&lineNum, "line", 0, "1-based line number to inspect")
	fs.IntVar(&entryID, "id", 0, "Entry ID to inspect")

	return cmd
}

func renderEntryDetail(e domain.LogEntry) string {
	var b strings.Builder
	ts := e.RawTime
	if e.Timestamp != nil {
		ts = e.Timestamp.Format(time.RFC3339Nano)
	}
	if ts == "" {
		ts = "(none)"
	}

	fmt.Fprintf(&b, "Log Entry Detail\n")
	fmt.Fprintf(&b, "================\n")
	fmt.Fprintf(&b, "ID:        %d\n", e.ID)
	fmt.Fprintf(&b, "Source:    %s\n", e.Source)
	fmt.Fprintf(&b, "Line:      %d\n", e.LineNumber)
	fmt.Fprintf(&b, "Format:    %s\n", e.Format)
	fmt.Fprintf(&b, "Level:     %s\n", e.Level)
	fmt.Fprintf(&b, "Timestamp: %s\n", ts)
	fmt.Fprintf(&b, "Message:   %s\n", e.Message)

	keys := e.SortedFieldKeys()
	if len(keys) > 0 {
		flat := e.FlattenedFields()
		b.WriteString("\nParsed Fields:\n")
		for _, k := range keys {
			fmt.Fprintf(&b, "  %s = %s\n", k, flat[k])
		}
	}

	if e.Format == domain.FormatJSON {
		var pretty bytes.Buffer
		if err := json.Indent(&pretty, []byte(strings.TrimSpace(e.Raw)), "", "  "); err == nil {
			b.WriteString("\nFormatted JSON:\n")
			b.WriteString(pretty.String())
			b.WriteByte('\n')
		}
	}

	fmt.Fprintf(&b, "\nRaw:\n  %s\n", e.Raw)
	return b.String()
}
