package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

type freqFieldItem struct {
	Key          string
	Label        string
	TotalPresent int
	Coverage     float64
	UniqueValues int
	Values       []domain.ValueFrequency
}

func buildFreqFieldItems(report domain.FrequencyReport) []freqFieldItem {
	if report.FilteredEntries == 0 {
		return nil
	}
	items := []freqFieldItem{
		{
			Key:          "_level",
			Label:        "level (meta)",
			TotalPresent: report.FilteredEntries,
			Coverage:     100,
			UniqueValues: len(report.ByLevel),
			Values:       report.ByLevel,
		},
		{
			Key:          "_format",
			Label:        "format (meta)",
			TotalPresent: report.FilteredEntries,
			Coverage:     100,
			UniqueValues: len(report.ByFormat),
			Values:       report.ByFormat,
		},
		{
			Key:          "_source",
			Label:        "source (meta)",
			TotalPresent: report.FilteredEntries,
			Coverage:     100,
			UniqueValues: len(report.BySource),
			Values:       report.BySource,
		},
	}

	for _, name := range report.FieldNames {
		ff, ok := report.ByField[name]
		if !ok {
			continue
		}
		items = append(items, freqFieldItem{
			Key:          name,
			Label:        name,
			TotalPresent: ff.TotalPresent,
			Coverage:     ff.Coverage,
			UniqueValues: ff.UniqueValues,
			Values:       ff.TopValues,
		})
	}
	return items
}

func renderFrequencyView(
	items []freqFieldItem,
	report domain.FrequencyReport,
	fieldCursor int,
	valueCursor int,
	rightFocused bool,
	width int,
	height int,
	th theme,
) string {
	if len(items) == 0 {
		return th.pane.Width(max(10, width)).Height(max(5, height)).Render("No matching log entries to analyze.")
	}

	timelineH := 0
	if len(report.Timeline) > 0 && height >= 14 {
		timelineH = 5
	}
	mainH := max(6, height-timelineH)
	leftW := max(26, min(38, width/3))
	rightW := max(30, width-leftW-2)

	leftInnerW := max(10, leftW-4)
	rightInnerW := max(12, rightW-4)
	visibleRows := max(3, mainH-4)

	// Left pane: selectable fields.
	var lb strings.Builder
	lb.WriteString(th.sectionTitle.Render("FIELDS") + "\n")
	startF := scrollStart(fieldCursor, len(items), visibleRows)
	for i := startF; i < len(items) && i < startF+visibleRows; i++ {
		item := items[i]
		label := fmt.Sprintf("%-18s %3d (%3.0f%%)", truncate(item.Label, 18), item.UniqueValues, item.Coverage)
		label = padRight(truncate(label, leftInnerW), leftInnerW)
		if i == fieldCursor {
			lb.WriteString(th.selectedItem.Render(label) + "\n")
		} else {
			lb.WriteString(th.normalItem.Render(label) + "\n")
		}
	}

	leftStyle := th.pane
	rightStyle := th.pane
	if rightFocused {
		rightStyle = th.paneFocused
	} else {
		leftStyle = th.paneFocused
	}
	leftBox := leftStyle.Width(leftW).Height(mainH).Render(strings.TrimRight(lb.String(), "\n"))

	// Right pane: top values with bars.
	selectedField := items[fieldCursor]
	var rb strings.Builder
	header := fmt.Sprintf("%s  (present: %d, coverage: %.1f%%, unique: %d)",
		selectedField.Label, selectedField.TotalPresent, selectedField.Coverage, selectedField.UniqueValues)
	rb.WriteString(th.sectionTitle.Render(truncate(header, rightInnerW)) + "\n")
	rb.WriteString(th.dimText.Render("Press Enter on a value to add it as a filter") + "\n")

	if len(selectedField.Values) == 0 {
		rb.WriteString("(no values)")
	} else {
		maxCount := 0
		for _, v := range selectedField.Values {
			if v.Count > maxCount {
				maxCount = v.Count
			}
		}
		barW := max(8, min(26, rightInnerW/3))
		valW := max(10, rightInnerW-barW-16)
		valRows := max(2, visibleRows-1)
		startV := scrollStart(valueCursor, len(selectedField.Values), valRows)
		for i := startV; i < len(selectedField.Values) && i < startV+valRows; i++ {
			v := selectedField.Values[i]
			valStr := padRight(truncate(v.Value, valW), valW)
			bar := renderBar(v.Count, maxCount, barW, th)
			stats := fmt.Sprintf("%5d %5.1f%%", v.Count, v.Percentage)
			if i == valueCursor && rightFocused {
				rb.WriteString(th.selectedItem.Render(valStr) + " " + bar + " " + th.selectedItem.Render(stats) + "\n")
			} else {
				rb.WriteString(valStr + " " + bar + " " + th.dimText.Render(stats) + "\n")
			}
		}
	}
	rightBox := rightStyle.Width(rightW).Height(mainH).Render(strings.TrimRight(rb.String(), "\n"))

	top := lipgloss.JoinHorizontal(lipgloss.Top, leftBox, rightBox)
	if timelineH == 0 {
		return top
	}

	return lipgloss.JoinVertical(lipgloss.Left, top, renderTimeline(report.Timeline, width, timelineH, th))
}

func renderTimeline(buckets []domain.TimelineBucket, width, height int, th theme) string {
	maxCount := 0
	for _, b := range buckets {
		if b.Count > maxCount {
			maxCount = b.Count
		}
	}
	blocks := []rune{'▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}
	var spark strings.Builder
	for _, b := range buckets {
		if maxCount == 0 || b.Count == 0 {
			spark.WriteString(th.barEmpty.Render("·"))
			continue
		}
		ratio := float64(b.Count) / float64(maxCount)
		idx := int(ratio * float64(len(blocks)-1))
		if idx < 0 {
			idx = 0
		}
		if idx >= len(blocks) {
			idx = len(blocks) - 1
		}
		spark.WriteString(gradientStyle(ratio, th).Render(string(blocks[idx])))
	}
	firstLabel := buckets[0].Label
	lastLabel := buckets[len(buckets)-1].Label
	content := fmt.Sprintf("%s  (max: %d/bucket, buckets: %d)\n  %s\n  %s  →  %s",
		th.sectionTitle.Render("TIMELINE"),
		maxCount,
		len(buckets),
		spark.String(),
		th.dimText.Render(firstLabel),
		th.dimText.Render(lastLabel),
	)
	return th.pane.Width(max(10, width)).Height(height).Render(content)
}

func renderBar(count, maxCount, width int, th theme) string {
	if maxCount <= 0 || width <= 0 {
		return ""
	}
	filled := int(float64(count) / float64(maxCount) * float64(width))
	if count > 0 && filled == 0 {
		filled = 1
	}
	if filled > width {
		filled = width
	}
	var b strings.Builder
	for i := range filled {
		ratio := float64(i+1) / float64(width)
		b.WriteString(gradientStyle(ratio, th).Render("█"))
	}
	if filled < width {
		b.WriteString(th.barEmpty.Render(strings.Repeat("░", width-filled)))
	}
	return b.String()
}

func gradientStyle(ratio float64, th theme) lipgloss.Style {
	switch {
	case ratio >= 0.8:
		return th.barHigh
	case ratio >= 0.5:
		return th.barMid
	default:
		return th.barLow
	}
}

func scrollStart(cursor, total, visible int) int {
	if total <= visible || cursor < visible {
		return 0
	}
	start := cursor - visible + 1
	if start > total-visible {
		start = total - visible
	}
	if start < 0 {
		return 0
	}
	return start
}
