package tui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

// FormatEntryDetail renders a human-readable structured breakdown of a single log line.
func FormatEntryDetail(entry domain.LogEntry, width int, th theme) string {
	var b strings.Builder
	maxW := max(24, width-2)

	ts := entry.RawTime
	if entry.Timestamp != nil {
		ts = entry.Timestamp.Format(time.RFC3339Nano)
	}
	if ts == "" {
		ts = "(none)"
	}

	b.WriteString(th.sectionTitle.Render("METADATA") + "\n")
	fmt.Fprintf(&b, "  ID:     %d\n", entry.ID)
	fmt.Fprintf(&b, "  Source: %s:%d\n", entry.Source, entry.LineNumber)
	fmt.Fprintf(&b, "  Format: %s\n", entry.Format)
	fmt.Fprintf(&b, "  Level:  %s\n", levelBadge(entry.Level))
	fmt.Fprintf(&b, "  Time:   %s\n", ts)

	b.WriteString("\n" + th.sectionTitle.Render("MESSAGE") + "\n")
	b.WriteString("  " + entry.Message + "\n")

	keys := entry.SortedFieldKeys()
	if len(keys) > 0 {
		flat := entry.FlattenedFields()
		b.WriteString("\n" + th.sectionTitle.Render(fmt.Sprintf("FIELDS (%d)", len(keys))) + "\n")
		maxKeyLen := 0
		for _, k := range keys {
			if len(k) > maxKeyLen {
				maxKeyLen = len(k)
			}
		}
		if maxKeyLen > maxW/2 {
			maxKeyLen = maxW / 2
		}
		for _, k := range keys {
			fmt.Fprintf(&b, "  %s  %s\n",
				th.keyHint.Render(padRight(k, maxKeyLen)),
				th.valueLabel.Render(flat[k]),
			)
		}
	}

	if entry.Format == domain.FormatJSON {
		var pretty bytes.Buffer
		if err := json.Indent(&pretty, []byte(strings.TrimSpace(entry.Raw)), "  ", "  "); err == nil {
			b.WriteString("\n" + th.sectionTitle.Render("JSON") + "\n  ")
			b.WriteString(pretty.String())
			b.WriteByte('\n')
		}
	}

	b.WriteString("\n" + th.sectionTitle.Render("RAW") + "\n")
	b.WriteString("  " + th.dimText.Render(entry.Raw) + "\n")

	return b.String()
}

func padRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}

func truncate(s string, maxLen int) string {
	if maxLen <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return string(r[:maxLen])
	}
	return string(r[:maxLen-3]) + "..."
}
