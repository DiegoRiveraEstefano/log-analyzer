package parser

import (
	"strings"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

// PlainParser is a fallback parser for unstructured and semi-structured log lines.
type PlainParser struct{}

// NewPlainParser creates a PlainParser.
func NewPlainParser() *PlainParser {
	return &PlainParser{}
}

// Name returns FormatPlain.
func (p *PlainParser) Name() domain.Format {
	return domain.FormatPlain
}

// Parse always succeeds, opportunistically extracting timestamp, level, and inline key=value pairs.
func (p *PlainParser) Parse(line string) (*domain.LogEntry, bool) {
	trimmed := strings.TrimSpace(line)
	ts, rawTS, rest := ExtractLeadingTimestamp(trimmed)

	level := domain.LevelUnknown
	msg := rest
	if m := leadingLvlRx.FindStringSubmatchIndex(rest); m != nil {
		var tok string
		if m[2] >= 0 && m[3] >= 0 {
			tok = rest[m[2]:m[3]]
		} else if m[4] >= 0 && m[5] >= 0 {
			tok = rest[m[4]:m[5]]
		}
		if parsed := domain.ParseLevel(tok); parsed != domain.LevelUnknown {
			level = parsed
			msg = strings.TrimSpace(rest[m[1]:])
		}
	}

	if msg == "" {
		msg = trimmed
	}

	fields := extractInlineKV(msg)
	if fields == nil {
		fields = map[string]any{}
	}

	return &domain.LogEntry{
		Format:    domain.FormatPlain,
		Timestamp: ts,
		RawTime:   rawTS,
		Level:     level,
		Message:   msg,
		Fields:    fields,
		Raw:       line,
	}, true
}
