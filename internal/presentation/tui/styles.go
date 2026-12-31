package tui

import (
	"charm.land/lipgloss/v2"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

type theme struct {
	header        lipgloss.Style
	title         lipgloss.Style
	meta          lipgloss.Style
	tabActive     lipgloss.Style
	tabInactive   lipgloss.Style
	chip             lipgloss.Style
	chipSelected     lipgloss.Style
	chipEmpty        lipgloss.Style
	resetBtn         lipgloss.Style
	resetBtnFocused  lipgloss.Style
	resetBtnDisabled lipgloss.Style
	filterBar        lipgloss.Style
	pane          lipgloss.Style
	paneFocused   lipgloss.Style
	modal         lipgloss.Style
	modalTitle    lipgloss.Style
	sectionTitle  lipgloss.Style
	statusBar     lipgloss.Style
	statusOK      lipgloss.Style
	statusErr     lipgloss.Style
	selectedItem  lipgloss.Style
	normalItem    lipgloss.Style
	dimText       lipgloss.Style
	barFill       lipgloss.Style
	barEmpty      lipgloss.Style
	keyHint       lipgloss.Style
	valueLabel    lipgloss.Style
}

func newTheme() theme {
	accent := lipgloss.Color("#7C3AED")
	accentSoft := lipgloss.Color("#A78BFA")
	border := lipgloss.Color("#475569")
	borderFocus := lipgloss.Color("#8B5CF6")
	surface := lipgloss.Color("#1E293B")
	text := lipgloss.Color("#F1F5F9")
	muted := lipgloss.Color("#94A3B8")
	green := lipgloss.Color("#22C55E")
	red := lipgloss.Color("#EF4444")

	return theme{
		header: lipgloss.NewStyle().
			Background(surface).
			Foreground(text).
			Padding(0, 1),
		title: lipgloss.NewStyle().
			Bold(true).
			Foreground(accentSoft),
		meta: lipgloss.NewStyle().
			Foreground(muted),
		tabActive: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(accent).
			Padding(0, 1),
		tabInactive: lipgloss.NewStyle().
			Foreground(muted).
			Padding(0, 1),
		chip: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#334155")).
			Padding(0, 1),
		chipSelected: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#991B1B")).
			Padding(0, 1),
		chipEmpty: lipgloss.NewStyle().
			Foreground(muted).
			Italic(true),
		resetBtn: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FEE2E2")).
			Background(lipgloss.Color("#7F1D1D")).
			Padding(0, 1),
		resetBtnFocused: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#DC2626")).
			Padding(0, 1),
		resetBtnDisabled: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#64748B")).
			Background(lipgloss.Color("#1E293B")).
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
			Background(lipgloss.Color("#0F172A")).
			Padding(1, 2),
		modalTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(accentSoft),
		sectionTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(accentSoft),
		statusBar: lipgloss.NewStyle().
			Foreground(muted).
			Padding(0, 1),
		statusOK: lipgloss.NewStyle().
			Bold(true).
			Foreground(green),
		statusErr: lipgloss.NewStyle().
			Bold(true).
			Foreground(red),
		selectedItem: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFFFFF")).
			Background(lipgloss.Color("#312E81")),
		normalItem: lipgloss.NewStyle().
			Foreground(text),
		dimText: lipgloss.NewStyle().
			Foreground(muted),
		barFill: lipgloss.NewStyle().
			Foreground(accentSoft),
		barEmpty: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#334155")),
		keyHint: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#38BDF8")),
		valueLabel: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E2E8F0")),
	}
}

func levelStyle(l domain.Level) lipgloss.Style {
	switch l {
	case domain.LevelTrace:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	case domain.LevelDebug:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#22D3EE"))
	case domain.LevelInfo:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#22C55E"))
	case domain.LevelWarn:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#FACC15")).Bold(true)
	case domain.LevelError:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#F87171")).Bold(true)
	case domain.LevelFatal:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#DC2626")).Bold(true)
	default:
		return lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1"))
	}
}

func levelBadge(l domain.Level) string {
	return levelStyle(l).Render(l.String())
}
