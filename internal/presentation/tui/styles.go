package tui

import (
	"charm.land/bubbles/v2/table"
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

type theme struct {
	header           lipgloss.Style
	title            lipgloss.Style
	meta             lipgloss.Style
	tabActive        lipgloss.Style
	tabInactive      lipgloss.Style
	chip             lipgloss.Style
	chipSelected     lipgloss.Style
	chipEmpty        lipgloss.Style
	resetBtn         lipgloss.Style
	resetBtnFocused  lipgloss.Style
	resetBtnDisabled lipgloss.Style
	filterBar        lipgloss.Style
	pane             lipgloss.Style
	paneFocused      lipgloss.Style
	modal            lipgloss.Style
	modalTitle       lipgloss.Style
	sectionTitle     lipgloss.Style
	statusBar        lipgloss.Style
	statusOK         lipgloss.Style
	statusErr        lipgloss.Style
	selectedItem     lipgloss.Style
	normalItem       lipgloss.Style
	dimText          lipgloss.Style
	barFill          lipgloss.Style
	barLow           lipgloss.Style
	barMid           lipgloss.Style
	barHigh          lipgloss.Style
	barEmpty         lipgloss.Style
	keyHint          lipgloss.Style
	valueLabel       lipgloss.Style
}

func newTheme() theme {
	bgSurface := lipgloss.Color("#161616")
	bgModal := lipgloss.Color("#121212")
	bgSubtle := lipgloss.Color("#242424")
	bgSelect := lipgloss.Color("#263038")
	border := lipgloss.Color("#3A3A3A")
	borderFocus := lipgloss.Color("#6E8294")
	text := lipgloss.Color("#CCCCCC")
	textBright := lipgloss.Color("#ECECEC")
	muted := lipgloss.Color("#7A7A7A")
	accentSteel := lipgloss.Color("#7C9CB0")
	sage := lipgloss.Color("#6C9E72")
	amber := lipgloss.Color("#C9A252")
	crimson := lipgloss.Color("#C45B5B")
	crimsonBg := lipgloss.Color("#4A2020")
	crimsonBgFocus := lipgloss.Color("#823030")

	barLow := lipgloss.NewStyle().Foreground(sage)
	barMid := lipgloss.NewStyle().Foreground(amber)
	barHigh := lipgloss.NewStyle().Foreground(crimson)

	return theme{
		header: lipgloss.NewStyle().
			Background(bgSurface).
			Foreground(text).
			Padding(0, 1),
		title: lipgloss.NewStyle().
			Bold(true).
			Foreground(textBright),
		meta: lipgloss.NewStyle().
			Foreground(muted),
		tabActive: lipgloss.NewStyle().
			Bold(true).
			Foreground(textBright).
			Background(lipgloss.Color("#2B343D")).
			Padding(0, 1),
		tabInactive: lipgloss.NewStyle().
			Foreground(muted).
			Padding(0, 1),
		chip: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#D4D4D4")).
			Background(bgSubtle).
			Padding(0, 1),
		chipSelected: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(crimsonBgFocus).
			Padding(0, 1),
		chipEmpty: lipgloss.NewStyle().
			Foreground(muted).
			Italic(true),
		resetBtn: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#E6C0C0")).
			Background(crimsonBg).
			Padding(0, 1),
		resetBtnFocused: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(crimsonBgFocus).
			Padding(0, 1),
		resetBtnDisabled: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#555555")).
			Background(lipgloss.Color("#1B1B1B")).
			Padding(0, 1),
		filterBar: lipgloss.NewStyle().
			Padding(0, 1),
		pane: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(border).
			Padding(0, 1),
		paneFocused: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderFocus).
			Padding(0, 1),
		modal: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderFocus).
			Background(bgModal).
			Padding(1, 2),
		modalTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(textBright),
		sectionTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(textBright),
		statusBar: lipgloss.NewStyle().
			Foreground(muted).
			Padding(0, 1),
		statusOK: lipgloss.NewStyle().
			Bold(true).
			Foreground(sage),
		statusErr: lipgloss.NewStyle().
			Bold(true).
			Foreground(crimson),
		selectedItem: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#F0F0F0")).
			Background(bgSelect),
		normalItem: lipgloss.NewStyle().
			Foreground(text),
		dimText: lipgloss.NewStyle().
			Foreground(muted),
		barFill:  barLow,
		barLow:   barLow,
		barMid:   barMid,
		barHigh:  barHigh,
		barEmpty: lipgloss.NewStyle().Foreground(lipgloss.Color("#2C2C2C")),
		keyHint: lipgloss.NewStyle().
			Bold(true).
			Foreground(accentSteel),
		valueLabel: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#D8D8D8")),
	}
}

func (th theme) tableStyles() table.Styles {
	ts := table.DefaultStyles()
	ts.Header = ts.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("#3A3A3A")).
		BorderBottom(true).
		Bold(true).
		Foreground(lipgloss.Color("#DCDCDC"))
	ts.Cell = ts.Cell.
		Foreground(lipgloss.Color("#CCCCCC"))
	ts.Selected = ts.Selected.
		Foreground(lipgloss.Color("#F0F0F0")).
		Background(lipgloss.Color("#263038")).
		Bold(true)
	return ts
}

func (th theme) applyTextInputStyles(ti *textinput.Model) {
	s := ti.Styles()
	s.Focused.Prompt = lipgloss.NewStyle().Foreground(lipgloss.Color("#7C9CB0")).Bold(true)
	s.Focused.Text = lipgloss.NewStyle().Foreground(lipgloss.Color("#ECECEC"))
	s.Focused.Placeholder = lipgloss.NewStyle().Foreground(lipgloss.Color("#5E5E5E"))
	s.Blurred.Prompt = lipgloss.NewStyle().Foreground(lipgloss.Color("#555555"))
	s.Blurred.Text = lipgloss.NewStyle().Foreground(lipgloss.Color("#888888"))
	s.Blurred.Placeholder = lipgloss.NewStyle().Foreground(lipgloss.Color("#5E5E5E"))
	ti.SetStyles(s)
}

func levelStyle(l domain.Level) lipgloss.Style {
	switch l {
	case domain.LevelTrace:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#6E6E6E"))
	case domain.LevelDebug:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#6D93A8"))
	case domain.LevelInfo:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#6C9E72"))
	case domain.LevelWarn:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#C9A252")).Bold(true)
	case domain.LevelError:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#C45B5B")).Bold(true)
	case domain.LevelFatal:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#F2F2F2")).Background(lipgloss.Color("#7A2626")).Bold(true)
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#9A9A9A"))
	}
}

func levelBadge(l domain.Level) string {
	return levelStyle(l).Render(l.String())
}
