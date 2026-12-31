package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/infrastructure/exporter"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/usecase"
)

func keyMsg(s string) tea.KeyPressMsg {
	switch s {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	default:
		r := []rune(s)
		return tea.KeyPressMsg{Code: r[0], Text: s}
	}
}

func typeText(m AppModel, text string) AppModel {
	for _, r := range text {
		next, _ := m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		m = next.(AppModel)
	}
	return m
}

func TestAppModelSeparateDetailAndFilterBar(t *testing.T) {
	t1 := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 30, 10, 1, 0, 0, time.UTC)
	entries := []domain.LogEntry{
		{
			ID: 1, Source: "app.jsonl", LineNumber: 1, Timestamp: &t1,
			Level: domain.LevelInfo, Format: domain.FormatJSON, Message: "startup complete",
			Fields: map[string]any{"service": "auth", "status": "200"},
			Raw:    `{"level":"INFO","service":"auth","msg":"startup complete"}`,
		},
		{
			ID: 2, Source: "app.jsonl", LineNumber: 2, Timestamp: &t2,
			Level: domain.LevelError, Format: domain.FormatJSON, Message: "gateway timeout",
			Fields: map[string]any{"service": "billing", "status": "504"},
			Raw:    `{"level":"ERROR","service":"billing","msg":"gateway timeout"}`,
		},
	}

	m := NewAppModel(Config{
		Entries:  entries,
		Sources:  []string{"app.jsonl"},
		FilterUC: usecase.NewFilterUseCase(),
		FreqUC:   usecase.NewFrequencyUseCase(),
		ExportUC: usecase.NewExportUseCase(exporter.NewDefaultRegistry()),
	})

	// Resize.
	next, _ := m.Update(tea.WindowSizeMsg{Width: 130, Height: 36})
	m = next.(AppModel)

	// 1 & 2. Initial viewLogs: AltScreen, MouseModeCellMotion, NO split LOG DETAIL.
	v := m.View()
	if !v.AltScreen {
		t.Fatal("expected AltScreen = true on View")
	}
	if v.MouseMode != tea.MouseModeCellMotion {
		t.Fatalf("expected MouseModeCellMotion, got %v", v.MouseMode)
	}
	if strings.Contains(v.Content, "LOG DETAIL") {
		t.Fatal("expected LOG DETAIL NOT to appear alongside the log list")
	}
	if !strings.Contains(v.Content, "Reset (c)") {
		t.Fatal("expected Reset (c) button in Filter Bar")
	}

	// 3. Pressing enter transitions to dedicated viewDetail.
	next, _ = m.Update(keyMsg("enter"))
	m = next.(AppModel)
	if m.view != viewDetail {
		t.Fatalf("expected viewDetail after enter, got %v", m.view)
	}
	dv := m.View().Content
	if !strings.Contains(dv, "LOG DETAIL") || !strings.Contains(dv, "startup complete") {
		t.Fatalf("expected LOG DETAIL content for entry 1, got:\n%s", dv)
	}
	if strings.Contains(dv, "SOURCE:LINE") {
		t.Fatal("expected list table header SOURCE:LINE NOT to appear inside viewDetail")
	}

	// 4. n advances to entry #2, p returns to #1, esc returns to viewLogs, backspace also returns.
	next, _ = m.Update(keyMsg("n"))
	m = next.(AppModel)
	if !strings.Contains(m.View().Content, "gateway timeout") {
		t.Fatal("expected entry 2 (gateway timeout) after pressing n in viewDetail")
	}
	next, _ = m.Update(keyMsg("p"))
	m = next.(AppModel)
	if !strings.Contains(m.View().Content, "startup complete") {
		t.Fatal("expected entry 1 (startup complete) after pressing p in viewDetail")
	}
	next, _ = m.Update(keyMsg("esc"))
	m = next.(AppModel)
	if m.view != viewLogs {
		t.Fatalf("expected viewLogs after esc, got %v", m.view)
	}

	next, _ = m.Update(keyMsg("enter"))
	m = next.(AppModel)
	if m.view != viewDetail {
		t.Fatal("expected viewDetail on second enter")
	}
	next, _ = m.Update(keyMsg("backspace"))
	m = next.(AppModel)
	if m.view != viewLogs {
		t.Fatalf("expected viewLogs after backspace, got %v", m.view)
	}

	// 5. Apply 2 filters ('5' for ERROR + '/' for 'gateway').
	next, _ = m.Update(keyMsg("5"))
	m = next.(AppModel)
	next, _ = m.Update(keyMsg("/"))
	m = next.(AppModel)
	m = typeText(m, "gateway")
	next, _ = m.Update(keyMsg("enter"))
	m = next.(AppModel)
	if len(m.query.ActiveChips()) != 2 || len(m.filtered) != 1 {
		t.Fatalf("expected 2 chips and 1 match, got %d chips / %d matches", len(m.query.ActiveChips()), len(m.filtered))
	}
	fv := m.View().Content
	if !strings.Contains(fv, "text:gateway ×") || !strings.Contains(fv, "level:ERROR ×") || !strings.Contains(fv, "Reset (c)") {
		t.Fatalf("expected removable chips and Reset button in filter bar, got:\n%s", fv)
	}

	// 6. Focus filter bar with 'f', delete first chip ('text:gateway') with 'x', navigate to Reset and press enter.
	next, _ = m.Update(keyMsg("f"))
	m = next.(AppModel)
	if !m.filterBarFocused || m.filterBarCursor != 0 {
		t.Fatalf("expected focused filter bar at cursor 0, got focused=%v cursor=%d", m.filterBarFocused, m.filterBarCursor)
	}
	next, _ = m.Update(keyMsg("x"))
	m = next.(AppModel)
	if len(m.query.ActiveChips()) != 1 || m.query.ActiveChips()[0].ID != "level:ERROR" {
		t.Fatalf("expected only level:ERROR remaining, got %+v", m.query.ActiveChips())
	}
	next, _ = m.Update(keyMsg("right")) // move to Reset button (index 1 == len(chips))
	m = next.(AppModel)
	next, _ = m.Update(keyMsg("enter"))
	m = next.(AppModel)
	if len(m.query.ActiveChips()) != 0 || len(m.filtered) != 2 || m.filterBarFocused {
		t.Fatalf("expected all filters reset and bar unfocused, got chips=%d filtered=%d focused=%v",
			len(m.query.ActiveChips()), len(m.filtered), m.filterBarFocused)
	}

	// 7. Mouse clicks on filter bar (Y=2): delete exact chip, then click Reset.
	next, _ = m.Update(keyMsg("5"))
	m = next.(AppModel)
	next, _ = m.Update(keyMsg("/"))
	m = next.(AppModel)
	m = typeText(m, "gateway")
	next, _ = m.Update(keyMsg("enter"))
	m = next.(AppModel)

	_, filterHBs := m.buildFilterBar(m.width)
	var levelHB, resetHB filterHitbox
	for _, hb := range filterHBs {
		if hb.chipID == "level:ERROR" {
			levelHB = hb
		}
		if hb.isReset {
			resetHB = hb
		}
	}
	if levelHB.endX <= levelHB.startX || resetHB.endX <= resetHB.startX {
		t.Fatalf("invalid filter hitboxes: %+v", filterHBs)
	}
	// Click level:ERROR chip.
	next, _ = m.Update(tea.MouseClickMsg{X: levelHB.startX, Y: 2, Button: tea.MouseLeft})
	m = next.(AppModel)
	if len(m.query.ActiveChips()) != 1 || m.query.ActiveChips()[0].ID != "search" {
		t.Fatalf("after clicking level chip, expected only search remaining, got %+v", m.query.ActiveChips())
	}
	// Recompute hitboxes and click Reset button.
	_, filterHBs = m.buildFilterBar(m.width)
	resetHB = filterHitbox{}
	for _, hb := range filterHBs {
		if hb.isReset {
			resetHB = hb
		}
	}
	next, _ = m.Update(tea.MouseClickMsg{X: resetHB.startX, Y: 2, Button: tea.MouseLeft})
	m = next.(AppModel)
	if len(m.query.ActiveChips()) != 0 || len(m.filtered) != 2 {
		t.Fatalf("after clicking Reset, expected 0 chips and 2 entries, got %d / %d", len(m.query.ActiveChips()), len(m.filtered))
	}

	// 8. Mouse clicks on tabs bar (Y=1): switch to Frequency and back from viewDetail to viewLogs.
	_, tabHBs := m.buildTabsBar(m.width)
	var freqHB tabHitbox
	for _, hb := range tabHBs {
		if hb.target == viewFrequency {
			freqHB = hb
		}
	}
	next, _ = m.Update(tea.MouseClickMsg{X: freqHB.startX, Y: 1, Button: tea.MouseLeft})
	m = next.(AppModel)
	if m.view != viewFrequency {
		t.Fatalf("expected viewFrequency after clicking tab, got %v", m.view)
	}

	// Drill down in Frequency tab back to Logs.
	if !strings.Contains(m.View().Content, "FIELDS") {
		t.Fatal("expected frequency FIELDS view")
	}
	next, _ = m.Update(keyMsg("enter")) // focus right pane
	m = next.(AppModel)
	next, _ = m.Update(keyMsg("enter")) // apply selected level filter
	m = next.(AppModel)
	if m.view != viewLogs || len(m.filtered) != 1 {
		t.Fatalf("after frequency drill-down, view=%v filtered=%d", m.view, len(m.filtered))
	}

	// Open detail view and click Back to Logs tab.
	next, _ = m.Update(keyMsg("enter"))
	m = next.(AppModel)
	if m.view != viewDetail {
		t.Fatal("expected viewDetail before clicking back tab")
	}
	_, tabHBs = m.buildTabsBar(m.width)
	var backHB tabHitbox
	for _, hb := range tabHBs {
		if hb.target == viewLogs {
			backHB = hb
		}
	}
	next, _ = m.Update(tea.MouseClickMsg{X: backHB.startX, Y: 1, Button: tea.MouseLeft})
	m = next.(AppModel)
	if m.view != viewLogs {
		t.Fatalf("expected viewLogs after clicking Back tab, got %v", m.view)
	}

	// 9. Export modal 'e'.
	outFile := filepath.Join(t.TempDir(), "tui-export.json")
	next, _ = m.Update(keyMsg("e"))
	m = next.(AppModel)
	next, _ = m.Update(keyMsg("tab")) // format
	m = next.(AppModel)
	next, _ = m.Update(keyMsg("tab")) // filename
	m = next.(AppModel)
	m.exportInput.SetValue(outFile)
	m.exportCustomName = true
	next, _ = m.Update(keyMsg("enter"))
	m = next.(AppModel)
	data, err := os.ReadFile(outFile)
	if err != nil || len(data) == 0 {
		t.Fatalf("expected exported file %s, err=%v", outFile, err)
	}
}
