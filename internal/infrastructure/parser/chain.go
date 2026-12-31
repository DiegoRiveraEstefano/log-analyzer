package parser

import "github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"

// CompositeParser tries a sequence of parsers and returns the first successful match.
type CompositeParser struct {
	parsers []domain.LogParser
}

// NewCompositeParser returns the default chain: JSON, CLF, Syslog, Logfmt, Plain.
func NewCompositeParser() *CompositeParser {
	return &CompositeParser{
		parsers: []domain.LogParser{
			NewJSONParser(),
			NewCLFParser(),
			NewSyslogParser(),
			NewLogfmtParser(),
			NewPlainParser(),
		},
	}
}

// Name returns FormatPlain as the fallback chain identifier.
func (c *CompositeParser) Name() domain.Format {
	return domain.FormatPlain
}

// Parse runs each parser in order and returns the first match.
func (c *CompositeParser) Parse(line string) (*domain.LogEntry, bool) {
	for _, p := range c.parsers {
		if entry, ok := p.Parse(line); ok {
			return entry, true
		}
	}
	return &domain.LogEntry{
		Format:  domain.FormatPlain,
		Level:   domain.LevelUnknown,
		Message: line,
		Fields:  map[string]any{},
		Raw:     line,
	}, true
}
