package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/usecase"
)

type viewMode int

const (
	viewLogs viewMode = iota
	viewDetail
	viewFrequency
)

type tabHitbox struct {
	startX int
	endX   int
	target viewMode
}

type filterHitbox struct {
	startX  int
	endX    int
	chipID  string
	isReset bool
}

// AppModel is the Bubble Tea v2 model for the interactive log-analyzer TUI.
type AppModel struct {
	allEntries []domain.LogEntry
	filtered   []domain.LogEntry
	sources    []string
	warnings   []domain.LoadWarning
	query      domain.FilterQuery
	report     domain.FrequencyReport
	freqItems  []freqFieldItem

	filterUC *usecase.FilterUseCase
	freqUC   *usecase.FrequencyUseCase
	exportUC *usecase.ExportUseCase

	table       table.Model
	detailVP    viewport.Model
	input       textinput.Model
	exportInput textinput.Model
	keys        KeyMap
	th          theme
	width       int
	height      int
	ready       bool
	view        viewMode
	lastRowIdx  int

	filterBarFocused bool
	filterBarCursor  int

	freqFieldCursor int
	freqValueCursor int
	freqRightFocus  bool

	modal            modalKind
	modalErr         string
	lastQueryDSL     string
	exportTarget     exportTarget
	exportFormatIdx  int
	exportFocus      int
	exportCustomName bool

	statusMsg string
	statusErr bool
}

// NewAppModel constructs an initialized AppModel from Config.
func NewAppModel(cfg Config) AppModel {
	filterUC := cfg.FilterUC
	if filterUC == nil {
		filterUC = usecase.NewFilterUseCase()
	}
	freqUC := cfg.FreqUC
	if freqUC == nil {
		freqUC = usecase.NewFrequencyUseCase()
	}

	th := newTheme()
	cols := buildColumns(100)
	t := table.New(
		table.WithColumns(cols),
		table.WithFocused(true),
		table.WithHeight(12),
	)
	t.KeyMap.GotoTop = key.NewBinding(key.WithKeys("home"), key.WithHelp("home", "top"))
	t.KeyMap.GotoBottom = key.NewBinding(key.WithKeys("end", "G"), key.WithHelp("end/G", "bottom"))
	t.KeyMap.PageUp = key.NewBinding(key.WithKeys("pgup"), key.WithHelp("pgup", "page up"))
	t.KeyMap.PageDown = key.NewBinding(key.WithKeys("pgdown"), key.WithHelp("pgdn", "page down"))
	t.KeyMap.HalfPageUp = key.NewBinding(key.WithKeys("ctrl+u"), key.WithHelp("ctrl+u", "½ page up"))
	t.KeyMap.HalfPageDown = key.NewBinding(key.WithKeys("ctrl+d"), key.WithHelp("ctrl+d", "½ page down"))

	ts := table.DefaultStyles()
	ts.Header = ts.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#475569")).
		BorderBottom(true).
		Bold(true).
		Foreground(lipgloss.Color("#A78BFA"))
	ts.Selected = ts.Selected.
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#312E81")).
		Bold(true)
	t.SetStyles(ts)

	vp := viewport.New(viewport.WithWidth(40), viewport.WithHeight(10))
	vp.SoftWrap = true

	ti := textinput.New()
	ti.CharLimit = 512
	ti.SetWidth(48)

	eti := textinput.New()
	eti.CharLimit = 256
	eti.SetWidth(40)

	m := AppModel{
		allEntries:  cfg.Entries,
		sources:     cfg.Sources,
		warnings:    cfg.Warnings,
		query:       cfg.InitialQuery.Clone(),
		filterUC:    filterUC,
		freqUC:      freqUC,
		exportUC:    cfg.ExportUC,
		table:       t,
		detailVP:    vp,
		input:       ti,
		exportInput: eti,
		keys:        defaultKeyMap(),
		th:          th,
		width:       120,
		height:      34,
		view:        viewLogs,
		lastRowIdx:  -1,
	}

	if err := m.applyFilters(); err != nil {
		m.setStatus(err.Error(), true)
	} else if len(cfg.Warnings) > 0 {
		m.setStatus(fmt.Sprintf("Loaded %d entries (%d warning(s))", len(cfg.Entries), len(cfg.Warnings)), false)
	}
	m.resizeLayout()
	return m
}

// Init satisfies tea.Model.
func (m AppModel) Init() tea.Cmd {
	return nil
}

// Update handles Bubble Tea v2 messages.
func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		m.width = max(1, ws.Width)
		m.height = max(1, ws.Height)
		m.ready = true
		m.resizeLayout()
		m.syncDetailViewport(false)
		return m, nil
	}

	if m.modal != modalNone {
		cmd := m.updateModal(msg)
		return m, cmd
	}

	if mc, ok := msg.(tea.MouseClickMsg); ok && mc.Button == tea.MouseLeft {
		m.handleMouseClick(mc.X, mc.Y)
		return m, nil
	}

	if kp, ok := msg.(tea.KeyPressMsg); ok {
		if m.filterBarFocused {
			if cmd, handled := m.handleFilterBarKey(kp); handled {
				return m, cmd
			}
		}
		if cmd, handled := m.handleGlobalKey(kp); handled {
			return m, cmd
		}
		switch m.view {
		case viewFrequency:
			m.handleFrequencyKey(kp)
			return m, nil
		case viewDetail:
			if m.handleDetailKey(kp) {
				return m, nil
			}
		case viewLogs:
			if m.handleLogsKey(kp) {
				return m, nil
			}
		}
	}

	var cmd tea.Cmd
	switch m.view {
	case viewLogs:
		m.table, cmd = m.table.Update(msg)
		m.syncDetailViewport(false)
	case viewDetail:
		m.detailVP, cmd = m.detailVP.Update(msg)
	}
	return m, cmd
}

func (m *AppModel) handleMouseClick(x, y int) {
	w := max(40, m.width)
	switch y {
	case 1:
		_, hitboxes := m.buildTabsBar(w)
		for _, hb := range hitboxes {
			if x >= hb.startX && x < hb.endX {
				m.view = hb.target
				m.filterBarFocused = false
				m.resizeLayout()
				if m.view == viewDetail {
					m.syncDetailViewport(true)
				}
				return
			}
		}
	case 2:
		_, hitboxes := m.buildFilterBar(w)
		for _, hb := range hitboxes {
			if x >= hb.startX && x < hb.endX {
				if hb.isReset {
					if len(m.query.ActiveChips()) > 0 {
						m.resetAllFilters()
					}
					return
				}
				if hb.chipID != "" {
					m.removeFilterChip(hb.chipID)
					return
				}
			}
		}
	}
}

func (m *AppModel) handleFilterBarKey(kp tea.KeyPressMsg) (tea.Cmd, bool) {
	chips := m.query.ActiveChips()
	switch kp.String() {
	case "ctrl+c", "q":
		return tea.Quit, true
	case "esc", "f", "down", "j":
		m.filterBarFocused = false
		return nil, true
	case "left", "h":
		if m.filterBarCursor > 0 {
			m.filterBarCursor--
		}
		return nil, true
	case "right", "l":
		if m.filterBarCursor < len(chips) {
			m.filterBarCursor++
		}
		return nil, true
	case "c":
		m.resetAllFilters()
		return nil, true
	case "enter", "space", " ", "x", "delete", "backspace":
		if len(chips) == 0 {
			m.filterBarFocused = false
			return nil, true
		}
		if m.filterBarCursor >= len(chips) {
			m.resetAllFilters()
			return nil, true
		}
		m.removeFilterChip(chips[m.filterBarCursor].ID)
		return nil, true
	}
	return nil, true
}

func (m *AppModel) handleGlobalKey(kp tea.KeyPressMsg) (tea.Cmd, bool) {
	switch {
	case key.Matches(kp, m.keys.Quit):
		return tea.Quit, true
	case key.Matches(kp, m.keys.Help):
		m.modal = modalHelp
		m.modalErr = ""
		return nil, true
	case key.Matches(kp, m.keys.Tab):
		m.filterBarFocused = false
		if m.view == viewFrequency {
			m.view = viewLogs
		} else {
			m.view = viewFrequency
		}
		m.resizeLayout()
		return nil, true
	case key.Matches(kp, m.keys.Search):
		m.filterBarFocused = false
		return m.openInputModal(modalSearch), true
	case key.Matches(kp, m.keys.Grep):
		m.filterBarFocused = false
		return m.openInputModal(modalGrep), true
	case key.Matches(kp, m.keys.AddKV):
		m.filterBarFocused = false
		return m.openInputModal(modalKV), true
	case key.Matches(kp, m.keys.Query):
		m.filterBarFocused = false
		return m.openInputModal(modalQuery), true
	case key.Matches(kp, m.keys.Filters):
		chips := m.query.ActiveChips()
		if len(chips) == 0 {
			m.filterBarFocused = false
			m.setStatus("No active filters to manage", false)
			return nil, true
		}
		m.filterBarFocused = !m.filterBarFocused
		if m.filterBarFocused && m.filterBarCursor > len(chips) {
			m.filterBarCursor = len(chips)
		}
		return nil, true
	case key.Matches(kp, m.keys.Export):
		m.filterBarFocused = false
		return m.openExportModal(), true
	case key.Matches(kp, m.keys.Clear):
		m.resetAllFilters()
		return nil, true
	case key.Matches(kp, m.keys.Case):
		m.query.CaseSensitive = !m.query.CaseSensitive
		_ = m.applyFilters()
		if m.query.CaseSensitive {
			m.setStatus("Case-sensitive matching ON", false)
		} else {
			m.setStatus("Case-sensitive matching OFF", false)
		}
		return nil, true
	case key.Matches(kp, m.keys.Invert):
		m.query.InvertMatch = !m.query.InvertMatch
		_ = m.applyFilters()
		if m.query.InvertMatch {
			m.setStatus("Invert match ON (grep -v)", false)
		} else {
			m.setStatus("Invert match OFF", false)
		}
		return nil, true
	}

	switch kp.String() {
	case "1":
		m.toggleLevelShortcut(domain.LevelTrace)
		return nil, true
	case "2":
		m.toggleLevelShortcut(domain.LevelDebug)
		return nil, true
	case "3":
		m.toggleLevelShortcut(domain.LevelInfo)
		return nil, true
	case "4":
		m.toggleLevelShortcut(domain.LevelWarn)
		return nil, true
	case "5":
		m.toggleLevelShortcut(domain.LevelError)
		return nil, true
	case "6":
		m.toggleLevelShortcut(domain.LevelFatal)
		return nil, true
	case "0":
		m.query.Levels = nil
		m.query.MinLevel = ""
		_ = m.applyFilters()
		m.clampFilterBarState()
		m.setStatus("Cleared level filters", false)
		return nil, true
	}

	return nil, false
}

func (m *AppModel) toggleLevelShortcut(l domain.Level) {
	m.query.ToggleLevel(l)
	_ = m.applyFilters()
	m.clampFilterBarState()
	if m.query.HasLevel(l) {
		m.setStatus(fmt.Sprintf("Enabled level %s (%d matches)", l, len(m.filtered)), false)
	} else {
		m.setStatus(fmt.Sprintf("Disabled level %s (%d matches)", l, len(m.filtered)), false)
	}
}

func (m *AppModel) resetAllFilters() {
	m.query.Reset()
	m.lastQueryDSL = ""
	m.filterBarFocused = false
	m.filterBarCursor = 0
	_ = m.applyFilters()
	m.setStatus("Reset all filters", false)
}

func (m *AppModel) removeFilterChip(id string) {
	label := id
	for _, ch := range m.query.ActiveChips() {
		if ch.ID == id {
			label = ch.Label
			break
		}
	}
	m.query.RemoveChip(id)
	_ = m.applyFilters()
	m.clampFilterBarState()
	m.setStatus("Removed filter "+label, false)
}

func (m *AppModel) clampFilterBarState() {
	chips := m.query.ActiveChips()
	if len(chips) == 0 {
		m.filterBarFocused = false
		m.filterBarCursor = 0
		return
	}
	if m.filterBarCursor > len(chips) {
		m.filterBarCursor = len(chips)
	}
	if m.filterBarCursor < 0 {
		m.filterBarCursor = 0
	}
}

func (m *AppModel) handleLogsKey(kp tea.KeyPressMsg) bool {
	if key.Matches(kp, m.keys.Enter) {
		if len(m.filtered) == 0 {
			return true
		}
		m.view = viewDetail
		m.resizeLayout()
		m.syncDetailViewport(true)
		return true
	}
	return false
}

func (m *AppModel) handleDetailKey(kp tea.KeyPressMsg) bool {
	switch {
	case key.Matches(kp, m.keys.Back):
		m.view = viewLogs
		m.resizeLayout()
		return true
	case key.Matches(kp, m.keys.NextEntry):
		if len(m.filtered) == 0 {
			return true
		}
		idx := m.table.Cursor()
		if idx < len(m.filtered)-1 {
			m.table.SetCursor(idx + 1)
			m.syncDetailViewport(true)
		}
		return true
	case key.Matches(kp, m.keys.PrevEntry):
		if len(m.filtered) == 0 {
			return true
		}
		idx := m.table.Cursor()
		if idx > 0 {
			m.table.SetCursor(idx - 1)
			m.syncDetailViewport(true)
		}
		return true
	}
	return false
}

func (m *AppModel) handleFrequencyKey(kp tea.KeyPressMsg) {
	if len(m.freqItems) == 0 {
		return
	}
	switch {
	case key.Matches(kp, m.keys.Left):
		m.freqRightFocus = false
	case key.Matches(kp, m.keys.Right):
		m.freqRightFocus = true
	case key.Matches(kp, m.keys.Up):
		if m.freqRightFocus {
			if m.freqValueCursor > 0 {
				m.freqValueCursor--
			}
		} else if m.freqFieldCursor > 0 {
			m.freqFieldCursor--
			m.freqValueCursor = 0
		}
	case key.Matches(kp, m.keys.Down):
		if m.freqRightFocus {
			vals := m.freqItems[m.freqFieldCursor].Values
			if m.freqValueCursor < len(vals)-1 {
				m.freqValueCursor++
			}
		} else if m.freqFieldCursor < len(m.freqItems)-1 {
			m.freqFieldCursor++
			m.freqValueCursor = 0
		}
	case key.Matches(kp, m.keys.Enter):
		field := m.freqItems[m.freqFieldCursor]
		if !m.freqRightFocus {
			m.freqRightFocus = true
			return
		}
		if m.freqValueCursor < 0 || m.freqValueCursor >= len(field.Values) {
			return
		}
		val := field.Values[m.freqValueCursor].Value
		switch field.Key {
		case "_level":
			lvl := domain.ParseLevel(val)
			if lvl != domain.LevelUnknown {
				m.query.SetLevels([]domain.Level{lvl})
			}
		case "_format":
			if f, ok := domain.ParseFormat(val); ok {
				m.query.Formats = []domain.Format{f}
			}
		case "_source":
			m.query.AddSource(val)
		default:
			m.query.AddKeyValue(domain.KeyValueFilter{
				Key:   field.Key,
				Op:    domain.OpEquals,
				Value: val,
			})
		}
		m.view = viewLogs
		_ = m.applyFilters()
		m.clampFilterBarState()
		m.setStatus(fmt.Sprintf("Filtered by %s=%s (%d matches)", field.Key, val, len(m.filtered)), false)
	}
}

func (m *AppModel) applyFilters() error {
	filtered, err := m.filterUC.Apply(m.allEntries, m.query)
	if err != nil {
		return err
	}
	m.filtered = filtered
	m.report = m.freqUC.Analyze(m.allEntries, m.filtered, domain.FrequencyOptions{TopN: 25})
	m.freqItems = buildFreqFieldItems(m.report)

	if m.freqFieldCursor >= len(m.freqItems) {
		m.freqFieldCursor = max(0, len(m.freqItems)-1)
		m.freqValueCursor = 0
	}
	if len(m.freqItems) > 0 && m.freqValueCursor >= len(m.freqItems[m.freqFieldCursor].Values) {
		m.freqValueCursor = max(0, len(m.freqItems[m.freqFieldCursor].Values)-1)
	}

	if m.view == viewDetail && len(m.filtered) == 0 {
		m.view = viewLogs
	}

	m.rebuildTableRows()
	m.syncDetailViewport(true)
	return nil
}

func (m *AppModel) rebuildTableRows() {
	rows := make([]table.Row, len(m.filtered))
	for i, e := range m.filtered {
		ts := e.RawTime
		if e.Timestamp != nil {
			ts = e.Timestamp.Format("2006-01-02 15:04:05")
		}
		if ts == "" {
			ts = "-"
		}
		src := fmt.Sprintf("%s:%d", filepath.Base(e.Source), e.LineNumber)
		msg := strings.ReplaceAll(e.Message, "\n", " ")
		rows[i] = table.Row{
			fmt.Sprintf("%d", e.ID),
			truncate(ts, 19),
			e.Level.String(),
			string(e.Format),
			truncate(src, 18),
			msg,
		}
	}

	cur := m.table.Cursor()
	m.table.SetRows(rows)
	if len(rows) == 0 {
		m.table.SetCursor(0)
	} else if cur >= len(rows) {
		m.table.SetCursor(len(rows) - 1)
	} else if cur < 0 {
		m.table.SetCursor(0)
	}
	m.lastRowIdx = -1
}

func (m *AppModel) syncDetailViewport(force bool) {
	if len(m.filtered) == 0 {
		m.lastRowIdx = -1
		m.detailVP.SetContent("No matching log entries.")
		return
	}
	idx := m.table.Cursor()
	if idx < 0 || idx >= len(m.filtered) {
		idx = 0
	}
	if !force && idx == m.lastRowIdx {
		return
	}
	m.lastRowIdx = idx
	content := FormatEntryDetail(m.filtered[idx], m.detailVP.Width(), m.th)
	m.detailVP.SetContent(content)
	m.detailVP.GotoTop()
}

func (m *AppModel) resizeLayout() {
	w := max(40, m.width)
	h := max(14, m.height)

	// Fixed chrome: 1 header + 1 tabs + 1 filter bar + 2 status/footer = 5 lines.
	bodyH := max(6, h-5)
	inputW := max(24, min(68, w-18))
	m.input.SetWidth(inputW)
	m.exportInput.SetWidth(max(20, min(52, w-26)))

	innerW := max(20, w-4)
	m.table.SetColumns(buildColumns(innerW))
	m.table.SetWidth(innerW)
	m.table.SetHeight(max(3, bodyH-3))

	m.detailVP.SetWidth(innerW)
	m.detailVP.SetHeight(max(3, bodyH-4))
}

func buildColumns(totalWidth int) []table.Column {
	// Reserve room for cell padding (2 chars per column x 6 = 12).
	usable := max(58, totalWidth-12)
	idW := 5
	timeW := 19
	lvlW := 7
	fmtW := 6
	srcW := 18
	fixed := idW + timeW + lvlW + fmtW + srcW
	if usable < fixed+12 {
		timeW = 11
		srcW = 12
		fixed = idW + timeW + lvlW + fmtW + srcW
	}
	msgW := max(12, usable-fixed)
	return []table.Column{
		{Title: "ID", Width: idW},
		{Title: "TIME", Width: timeW},
		{Title: "LEVEL", Width: lvlW},
		{Title: "FORMAT", Width: fmtW},
		{Title: "SOURCE:LINE", Width: srcW},
		{Title: "MESSAGE", Width: msgW},
	}
}

func (m *AppModel) setStatus(msg string, isErr bool) {
	m.statusMsg = msg
	m.statusErr = isErr
}

// View renders the Bubble Tea v2 view with AltScreen and MouseModeCellMotion enabled.
func (m AppModel) View() tea.View {
	if m.modal != modalNone {
		v := tea.NewView(m.renderModalOverlay())
		v.AltScreen = true
		v.WindowTitle = "log-analyzer"
		v.MouseMode = tea.MouseModeCellMotion
		return v
	}

	w := max(40, m.width)
	h := max(14, m.height)
	bodyH := max(6, h-5)

	header := m.renderHeader(w)
	tabs, _ := m.buildTabsBar(w)
	filterBar, _ := m.buildFilterBar(w)

	var body string
	switch m.view {
	case viewFrequency:
		body = renderFrequencyView(
			m.freqItems,
			m.report,
			m.freqFieldCursor,
			m.freqValueCursor,
			m.freqRightFocus,
			w,
			bodyH,
			m.th,
		)
	case viewDetail:
		body = m.renderDetailBody(w, bodyH)
	default:
		body = m.renderLogsBody(w, bodyH)
	}

	status := m.renderStatusBar(w)
	content := lipgloss.JoinVertical(lipgloss.Left, header, tabs, filterBar, body, status)

	v := tea.NewView(content)
	v.AltScreen = true
	v.WindowTitle = "log-analyzer"
	v.MouseMode = tea.MouseModeCellMotion
	return v
}

func (m AppModel) renderHeader(width int) string {
	title := m.th.title.Render("log-analyzer")
	stats := fmt.Sprintf("  %d/%d entries  •  %d source(s)", len(m.filtered), len(m.allEntries), len(m.sources))
	if len(m.warnings) > 0 {
		stats += fmt.Sprintf("  •  %d warning(s)", len(m.warnings))
	}
	return m.th.header.Width(max(1, width)).Render(title + m.th.meta.Render(stats))
}

func (m AppModel) buildTabsBar(width int) (string, []tabHitbox) {
	var parts []string
	var hitboxes []tabHitbox
	curX := 1 // left padding

	addTab := func(rendered string, target viewMode, clickable bool) {
		w := lipgloss.Width(rendered)
		if clickable {
			hitboxes = append(hitboxes, tabHitbox{startX: curX, endX: curX + w, target: target})
		}
		parts = append(parts, rendered)
		curX += w + 1 // 1-space separator
	}

	if m.view == viewDetail {
		entryLabel := "Detail"
		if len(m.filtered) > 0 {
			idx := m.table.Cursor()
			if idx >= 0 && idx < len(m.filtered) {
				entryLabel = fmt.Sprintf("Detail #%d", m.filtered[idx].ID)
			}
		}
		addTab(m.th.tabInactive.Render("← Back to Logs (esc)"), viewLogs, true)
		addTab(m.th.tabActive.Render(entryLabel), viewDetail, false)
		addTab(m.th.tabInactive.Render("Frequency"), viewFrequency, true)
	} else {
		logsStyle := m.th.tabInactive
		freqStyle := m.th.tabInactive
		if m.view == viewLogs {
			logsStyle = m.th.tabActive
		} else {
			freqStyle = m.th.tabActive
		}
		addTab(logsStyle.Render("Logs"), viewLogs, true)
		addTab(freqStyle.Render("Frequency"), viewFrequency, true)
	}

	line := strings.Join(parts, " ")
	rendered := lipgloss.NewStyle().Width(max(1, width)).Padding(0, 1).Render(line)
	return rendered, hitboxes
}

func (m AppModel) buildFilterBar(width int) (string, []filterHitbox) {
	innerW := max(10, width-2)
	prefix := m.th.dimText.Render("Filters: ")
	prefixW := lipgloss.Width(prefix)

	chips := m.query.ActiveChips()
	resetLabel := "↺ Reset (c)"
	var resetStr string
	switch {
	case len(chips) == 0:
		resetStr = m.th.resetBtnDisabled.Render(resetLabel)
	case m.filterBarFocused && m.filterBarCursor == len(chips):
		resetStr = m.th.resetBtnFocused.Render(resetLabel)
	default:
		resetStr = m.th.resetBtn.Render(resetLabel)
	}
	resetW := lipgloss.Width(resetStr)

	curX := 1 // left padding
	var sb strings.Builder
	var hitboxes []filterHitbox

	sb.WriteString(prefix)
	curX += prefixW

	if len(chips) == 0 {
		emptyStr := m.th.chipEmpty.Render("none")
		sb.WriteString(emptyStr)
		curX += lipgloss.Width(emptyStr)
		sb.WriteString("  ")
		curX += 2
		hitboxes = append(hitboxes, filterHitbox{startX: curX, endX: curX + resetW, isReset: true})
		sb.WriteString(resetStr)
		return m.th.filterBar.Width(max(1, width)).Render(sb.String()), hitboxes
	}

	chipStrs := make([]string, len(chips))
	chipWidths := make([]int, len(chips))
	for i, c := range chips {
		label := truncate(c.Label, 24) + " ×"
		if m.filterBarFocused && m.filterBarCursor == i {
			chipStrs[i] = m.th.chipSelected.Render(label)
		} else {
			chipStrs[i] = m.th.chip.Render(label)
		}
		chipWidths[i] = lipgloss.Width(chipStrs[i])
	}

	// Reserve space for prefix, separator before reset button, reset button, and optional ellipsis markers.
	availForChips := max(4, innerW-prefixW-resetW-2)
	focusIdx := m.filterBarCursor
	if focusIdx >= len(chips) {
		focusIdx = len(chips) - 1
	}
	if focusIdx < 0 {
		focusIdx = 0
	}

	start, end := focusIdx, focusIdx+1
	used := chipWidths[focusIdx]
	for {
		expanded := false
		if end < len(chips) {
			extra := 1 + chipWidths[end]
			reserve := 0
			if start > 0 {
				reserve += 2
			}
			if end+1 < len(chips) {
				reserve += 2
			}
			if used+extra+reserve <= availForChips {
				used += extra
				end++
				expanded = true
			}
		}
		if start > 0 {
			extra := 1 + chipWidths[start-1]
			reserve := 0
			if start-1 > 0 {
				reserve += 2
			}
			if end < len(chips) {
				reserve += 2
			}
			if used+extra+reserve <= availForChips {
				used += extra
				start--
				expanded = true
			}
		}
		if !expanded {
			break
		}
	}

	if start > 0 {
		ell := m.th.dimText.Render("… ")
		sb.WriteString(ell)
		curX += lipgloss.Width(ell)
	}
	for i := start; i < end; i++ {
		if i > start {
			sb.WriteByte(' ')
			curX++
		}
		cw := chipWidths[i]
		hitboxes = append(hitboxes, filterHitbox{startX: curX, endX: curX + cw, chipID: chips[i].ID})
		sb.WriteString(chipStrs[i])
		curX += cw
	}
	if end < len(chips) {
		ell := m.th.dimText.Render(" …")
		sb.WriteString(ell)
		curX += lipgloss.Width(ell)
	}

	sb.WriteString("  ")
	curX += 2
	hitboxes = append(hitboxes, filterHitbox{startX: curX, endX: curX + resetW, isReset: true})
	sb.WriteString(resetStr)

	return m.th.filterBar.Width(max(1, width)).Render(sb.String()), hitboxes
}

func (m AppModel) renderLogsBody(width, bodyH int) string {
	style := m.th.paneFocused
	if m.filterBarFocused {
		style = m.th.pane
	}
	return style.Width(max(10, width)).Height(bodyH).Render(m.table.View())
}

func (m AppModel) renderDetailBody(width, bodyH int) string {
	idx := m.table.Cursor()
	if idx < 0 || idx >= len(m.filtered) {
		idx = 0
	}
	entryID := 0
	if len(m.filtered) > 0 {
		entryID = m.filtered[idx].ID
	}
	header := m.th.sectionTitle.Render("LOG DETAIL") + "  " +
		m.th.dimText.Render(fmt.Sprintf("•  Entry #%d (%d/%d)  •  [esc/bksp] Back  [p/←] Prev  [n/→] Next", entryID, idx+1, len(m.filtered)))
	content := header + "\n" + m.detailVP.View()

	style := m.th.paneFocused
	if m.filterBarFocused {
		style = m.th.pane
	}
	return style.Width(max(10, width)).Height(bodyH).Render(content)
}

func (m AppModel) renderStatusBar(width int) string {
	maxW := max(10, width-2)
	var line1 string
	switch {
	case m.statusMsg != "":
		msg := truncate(m.statusMsg, maxW)
		if m.statusErr {
			line1 = m.th.statusErr.Render(msg)
		} else {
			line1 = m.th.statusOK.Render(msg)
		}
	case m.filterBarFocused:
		line1 = m.th.keyHint.Render(truncate("Filter Bar active: ←/→ select chip or Reset • enter/x/bksp delete • c reset all • esc back", maxW))
	default:
		line1 = ""
	}

	var hints string
	switch m.view {
	case viewDetail:
		hints = "esc/bksp back  ↑/↓ scroll  p/← prev  n/→ next  f filters  c reset  tab freq  e export  ? help  q quit"
	case viewFrequency:
		hints = "←/→ pane  ↑/↓ select  enter filter  f filters  c reset  tab logs  e export  ? help  q quit"
	default:
		hints = "enter detail  / search  g grep  = key=val  : query  1-6 lvl  f filters  c reset  tab freq  e export  ? help  q quit"
	}
	line2 := m.th.dimText.Render(truncate(hints, maxW))
	return m.th.statusBar.Width(max(1, width)).Render(line1 + "\n" + line2)
}
