package tui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

type modalKind int

const (
	modalNone modalKind = iota
	modalSearch
	modalGrep
	modalKV
	modalQuery
	modalExport
	modalHelp
)

type exportTarget int

const (
	exportLogs exportTarget = iota
	exportStats
)

func (m *AppModel) openInputModal(kind modalKind) tea.Cmd {
	m.modal = kind
	m.modalErr = ""
	m.input.SetValue("")
	m.input.CursorEnd()

	switch kind {
	case modalSearch:
		m.input.Placeholder = "Search text across message and fields..."
		m.input.SetValue(m.query.Search)
	case modalGrep:
		m.input.Placeholder = "Regex pattern (e.g. timeout|status=5\\d\\d)"
		m.input.SetValue(m.query.Regex)
	case modalKV:
		m.input.Placeholder = "key=val | key!=val | key~=sub | status>=500 | key:*"
	case modalQuery:
		m.input.Placeholder = "level:error,warn status>=500 /timeout/"
		m.input.SetValue(m.lastQueryDSL)
	}
	m.input.CursorEnd()
	return m.input.Focus()
}

func (m *AppModel) openExportModal() tea.Cmd {
	m.modal = modalExport
	m.modalErr = ""
	m.exportFocus = 0
	m.exportCustomName = false
	if m.view == viewFrequency {
		m.exportTarget = exportStats
	} else {
		m.exportTarget = exportLogs
	}
	m.syncExportDefaultFilename()
	m.exportInput.Blur()
	return nil
}

func (m *AppModel) syncExportDefaultFilename() {
	if m.exportCustomName {
		return
	}
	formats := m.exportFormats()
	if len(formats) == 0 {
		return
	}
	f := formats[m.exportFormatIdx]
	ext := string(f)
	if f == domain.ExportMarkdown {
		ext = "md"
	} else if f == domain.ExportRaw || f == domain.ExportTable {
		ext = "txt"
	}
	prefix := "export-logs"
	if m.exportTarget == exportStats {
		prefix = "export-stats"
	}
	m.exportInput.SetValue(prefix + "." + ext)
	m.exportInput.CursorEnd()
}

func (m *AppModel) exportFormats() []domain.ExportFormat {
	if m.exportUC != nil {
		return m.exportUC.Formats()
	}
	return domain.AllExportFormats()
}

func (m *AppModel) closeModal() {
	m.modal = modalNone
	m.modalErr = ""
	m.input.Blur()
	m.exportInput.Blur()
}

func (m *AppModel) updateModal(msg tea.Msg) tea.Cmd {
	kp, isKey := msg.(tea.KeyPressMsg)
	if isKey && kp.String() == "ctrl+c" {
		return tea.Quit
	}

	switch m.modal {
	case modalSearch, modalGrep, modalKV, modalQuery:
		return m.updateInputModal(msg)
	case modalExport:
		return m.updateExportModal(msg)
	case modalHelp:
		if isKey {
			switch kp.String() {
			case "esc", "?", "q", "enter":
				m.closeModal()
			}
		}
		return nil
	default:
		return nil
	}
}

func (m *AppModel) updateInputModal(msg tea.Msg) tea.Cmd {
	if kp, ok := msg.(tea.KeyPressMsg); ok {
		switch kp.String() {
		case "esc":
			m.closeModal()
			return nil
		case "enter":
			return m.submitInputModal()
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return cmd
}

func (m *AppModel) submitInputModal() tea.Cmd {
	val := strings.TrimSpace(m.input.Value())
	switch m.modal {
	case modalSearch:
		m.query.Search = val
		if err := m.applyFilters(); err != nil {
			m.modalErr = err.Error()
			return nil
		}
		m.closeModal()
		if val == "" {
			m.setStatus("Cleared text search", false)
		} else {
			m.setStatus(fmt.Sprintf("Search: %q (%d matches)", val, len(m.filtered)), false)
		}
	case modalGrep:
		candidate := m.query.Clone()
		candidate.Regex = val
		if _, err := m.filterUC.Compile(candidate); err != nil {
			m.modalErr = err.Error()
			return nil
		}
		m.query = candidate
		if err := m.applyFilters(); err != nil {
			m.modalErr = err.Error()
			return nil
		}
		m.closeModal()
		if val == "" {
			m.setStatus("Cleared regex filter", false)
		} else {
			m.setStatus(fmt.Sprintf("Regex: /%s/ (%d matches)", val, len(m.filtered)), false)
		}
	case modalKV:
		if val == "" {
			m.closeModal()
			return nil
		}
		kv, err := domain.ParseKeyValueFilter(val)
		if err != nil {
			m.modalErr = err.Error()
			return nil
		}
		candidate := m.query.Clone()
		candidate.AddKeyValue(kv)
		if _, err := m.filterUC.Compile(candidate); err != nil {
			m.modalErr = err.Error()
			return nil
		}
		m.query = candidate
		if err := m.applyFilters(); err != nil {
			m.modalErr = err.Error()
			return nil
		}
		m.closeModal()
		m.setStatus(fmt.Sprintf("Added filter %s (%d matches)", kv.String(), len(m.filtered)), false)
	case modalQuery:
		if val == "" {
			m.query.Reset()
			m.lastQueryDSL = ""
			_ = m.applyFilters()
			m.closeModal()
			m.setStatus("Cleared all filters", false)
			return nil
		}
		parsed, err := domain.ParseQueryString(val)
		if err != nil {
			m.modalErr = err.Error()
			return nil
		}
		if _, err := m.filterUC.Compile(parsed); err != nil {
			m.modalErr = err.Error()
			return nil
		}
		m.query = parsed
		m.lastQueryDSL = val
		if err := m.applyFilters(); err != nil {
			m.modalErr = err.Error()
			return nil
		}
		m.closeModal()
		m.setStatus(fmt.Sprintf("Applied query (%d matches)", len(m.filtered)), false)
	}
	return nil
}

func (m *AppModel) updateExportModal(msg tea.Msg) tea.Cmd {
	formats := m.exportFormats()
	if kp, ok := msg.(tea.KeyPressMsg); ok {
		switch kp.String() {
		case "esc":
			m.closeModal()
			return nil
		case "tab", "down":
			m.exportFocus = (m.exportFocus + 1) % 3
			if m.exportFocus == 2 {
				return m.exportInput.Focus()
			}
			m.exportInput.Blur()
			return nil
		case "shift+tab", "up":
			m.exportFocus = (m.exportFocus + 2) % 3
			if m.exportFocus == 2 {
				return m.exportInput.Focus()
			}
			m.exportInput.Blur()
			return nil
		case "enter":
			return m.executeExport()
		}

		if m.exportFocus == 0 {
			switch kp.String() {
			case "left", "right", "h", "l", " ":
				if m.exportTarget == exportLogs {
					m.exportTarget = exportStats
				} else {
					m.exportTarget = exportLogs
				}
				m.syncExportDefaultFilename()
			}
			return nil
		}

		if m.exportFocus == 1 {
			switch kp.String() {
			case "left", "h":
				m.exportFormatIdx = (m.exportFormatIdx + len(formats) - 1) % len(formats)
				m.syncExportDefaultFilename()
			case "right", "l", " ":
				m.exportFormatIdx = (m.exportFormatIdx + 1) % len(formats)
				m.syncExportDefaultFilename()
			}
			return nil
		}
	}

	if m.exportFocus == 2 {
		before := m.exportInput.Value()
		var cmd tea.Cmd
		m.exportInput, cmd = m.exportInput.Update(msg)
		if m.exportInput.Value() != before {
			m.exportCustomName = true
		}
		return cmd
	}
	return nil
}

func (m *AppModel) executeExport() tea.Cmd {
	if m.exportUC == nil {
		m.modalErr = "export service is not configured"
		return nil
	}
	filename := strings.TrimSpace(m.exportInput.Value())
	if filename == "" {
		m.modalErr = "output file path cannot be empty"
		return nil
	}
	formats := m.exportFormats()
	if len(formats) == 0 {
		m.modalErr = "no export formats available"
		return nil
	}
	format := formats[m.exportFormatIdx]
	opts := domain.ExportOptions{
		Format:             format,
		Pretty:             format == domain.ExportJSON,
		IncludeLineNumbers: format == domain.ExportRaw,
		IncludeSource:      format == domain.ExportRaw,
	}

	ctx := context.Background()
	if m.exportTarget == exportStats {
		if err := m.exportUC.ExportFrequencyToFile(ctx, filename, m.report, opts); err != nil {
			m.modalErr = err.Error()
			return nil
		}
		m.closeModal()
		m.setStatus(fmt.Sprintf("Exported frequency report (%s) to %s", format, filename), false)
		return nil
	}

	if err := m.exportUC.ExportEntriesToFile(ctx, filename, m.filtered, opts); err != nil {
		m.modalErr = err.Error()
		return nil
	}
	m.closeModal()
	m.setStatus(fmt.Sprintf("Exported %d entries (%s) to %s", len(m.filtered), format, filename), false)
	return nil
}

func (m AppModel) renderModalOverlay() string {
	modalW := max(42, min(78, m.width-8))
	var body strings.Builder

	switch m.modal {
	case modalSearch:
		body.WriteString(m.th.modalTitle.Render("Text Search") + "\n\n")
		body.WriteString(m.input.View() + "\n")
		body.WriteString("\n" + m.th.dimText.Render("Matches message, raw line, and fields. Enter to apply, Esc to cancel."))
	case modalGrep:
		body.WriteString(m.th.modalTitle.Render("Greppable Regex Search") + "\n\n")
		body.WriteString(m.input.View() + "\n")
		body.WriteString("\n" + m.th.dimText.Render("Go RE2 regex against raw lines. Enter to apply, Esc to cancel."))
	case modalKV:
		body.WriteString(m.th.modalTitle.Render("Add Key=Value Filter") + "\n\n")
		body.WriteString(m.input.View() + "\n")
		if len(m.report.FieldNames) > 0 {
			hintFields := m.report.FieldNames
			if len(hintFields) > 8 {
				hintFields = hintFields[:8]
			}
			body.WriteString("\n" + m.th.dimText.Render("Fields: "+strings.Join(hintFields, ", ")))
		}
		body.WriteString("\n" + m.th.dimText.Render("Ops: =  !=  ~=  =~  >  >=  <  <=  key:*  |  Enter to add, Esc to cancel."))
	case modalQuery:
		body.WriteString(m.th.modalTitle.Render("Unified Query DSL") + "\n\n")
		body.WriteString(m.input.View() + "\n")
		body.WriteString("\n" + m.th.dimText.Render("Examples: level:error,warn status>=500 /timeout/ service=auth"))
		body.WriteString("\n" + m.th.dimText.Render("Empty input clears all filters. Enter to apply, Esc to cancel."))
	case modalExport:
		body.WriteString(m.th.modalTitle.Render("Export Query Results") + "\n\n")
		targetLogs := "Logs"
		targetStats := "Frequency Report"
		if m.exportTarget == exportLogs {
			targetLogs = m.th.tabActive.Render("Logs")
			targetStats = m.th.tabInactive.Render("Frequency Report")
		} else {
			targetLogs = m.th.tabInactive.Render("Logs")
			targetStats = m.th.tabActive.Render("Frequency Report")
		}
		targetPrefix := "  "
		if m.exportFocus == 0 {
			targetPrefix = "▸ "
		}
		body.WriteString(targetPrefix + "Target:   " + targetLogs + "  " + targetStats + "\n\n")

		formats := m.exportFormats()
		var fmtParts []string
		for i, f := range formats {
			if i == m.exportFormatIdx {
				fmtParts = append(fmtParts, m.th.tabActive.Render(string(f)))
			} else {
				fmtParts = append(fmtParts, m.th.tabInactive.Render(string(f)))
			}
		}
		fmtPrefix := "  "
		if m.exportFocus == 1 {
			fmtPrefix = "▸ "
		}
		body.WriteString(fmtPrefix + "Format:   " + strings.Join(fmtParts, " ") + "\n\n")

		filePrefix := "  "
		if m.exportFocus == 2 {
			filePrefix = "▸ "
		}
		body.WriteString(filePrefix + "File:     " + m.exportInput.View() + "\n")
		body.WriteString("\n" + m.th.dimText.Render("tab/↑/↓ field • ←/→ option • enter export • esc cancel"))
	case modalHelp:
		body.WriteString(m.th.modalTitle.Render("log-analyzer — Keyboard Shortcuts") + "\n\n")
		rows := [][2]string{
			{"↑/k, ↓/j", "Move cursor / scroll"},
			{"enter", "Open Log Detail view / drill down in Frequency"},
			{"esc / bksp", "Back from Log Detail view / close modal"},
			{"p / ←, n / →", "Prev / Next entry in Log Detail view"},
			{"tab", "Switch Logs ↔ Frequency Analysis"},
			{"←/h, →/l", "Switch pane (Frequency tab)"},
			{"/", "Text search"},
			{"g", "Greppable regex filter"},
			{"=", "Add key=value filter"},
			{":", "Unified query DSL"},
			{"1..6 / 0", "Toggle TRACE..FATAL / clear levels"},
			{"i / v", "Toggle case-sensitive / invert match"},
			{"f", "Focus Filter Bar (←/→ select, enter/x/bksp remove)"},
			{"c", "Reset all filters (or click [↺ Reset (c)] / ×)"},
			{"e", "Export filtered logs or frequency report"},
			{"? / q", "Toggle help / quit"},
		}
		for _, r := range rows {
			body.WriteString(m.th.keyHint.Render(padRight(r[0], 15)) + m.th.normalItem.Render(r[1]) + "\n")
		}
		body.WriteString("\n" + m.th.dimText.Render("Press Esc or ? to close"))
	}

	if m.modalErr != "" {
		body.WriteString("\n\n" + m.th.statusErr.Render("Error: "+m.modalErr))
	}

	box := m.th.modal.Width(modalW).Render(body.String())
	return lipgloss.Place(max(1, m.width), max(1, m.height), lipgloss.Center, lipgloss.Center, box)
}
