package parser

import (
	"strconv"
	"strings"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

// LogfmtParser parses key=value structured log lines (e.g. Go slog logfmt).
type LogfmtParser struct{}

// NewLogfmtParser creates a LogfmtParser.
func NewLogfmtParser() *LogfmtParser {
	return &LogfmtParser{}
}

// Name returns FormatLogfmt.
func (p *LogfmtParser) Name() domain.Format {
	return domain.FormatLogfmt
}

// Parse parses a logfmt line with optional leading timestamp.
// It requires at least two valid key=value pairs and no stray prose tokens.
func (p *LogfmtParser) Parse(line string) (*domain.LogEntry, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return nil, false
	}

	ts, rawTS, rest := ExtractLeadingTimestamp(trimmed)
	body := trimmed
	if ts != nil {
		body = rest
	}

	pairs, ok := scanLogfmtPairs(body)
	if !ok || len(pairs) < 2 {
		return nil, false
	}

	fields := make(map[string]any, len(pairs))
	for _, kv := range pairs {
		fields[kv.key] = kv.val
	}

	entry := &domain.LogEntry{
		Format:    domain.FormatLogfmt,
		Timestamp: ts,
		RawTime:   rawTS,
		Level:     domain.LevelUnknown,
		Fields:    fields,
		Raw:       line,
	}

	if entry.Timestamp == nil {
		if tsStr, found := firstStringField(fields, "time", "ts", "timestamp", "@timestamp"); found {
			entry.RawTime = tsStr
			if parsed, ok := ParseTimestamp(tsStr); ok {
				entry.Timestamp = parsed
			}
		}
	}

	if lvlStr, found := firstStringField(fields, "level", "lvl", "severity"); found {
		entry.Level = domain.ParseLevel(lvlStr)
	}

	if msg, found := firstStringField(fields, "msg", "message"); found {
		entry.Message = msg
	} else {
		entry.Message = body
	}

	return entry, true
}

type kvPair struct {
	key string
	val string
}

func scanLogfmtPairs(s string) ([]kvPair, bool) {
	var pairs []kvPair
	n := len(s)
	i := 0

	for i < n {
		for i < n && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
		if i >= n {
			break
		}

		// Read key.
		keyStart := i
		for i < n && s[i] != '=' && s[i] != ' ' && s[i] != '\t' {
			i++
		}
		if i >= n || s[i] != '=' {
			return nil, false
		}
		key := s[keyStart:i]
		if !isValidLogfmtKey(key) {
			return nil, false
		}
		i++ // skip '='

		// Read value.
		var val string
		if i < n && s[i] == '"' {
			start := i
			i++
			escaped := false
			closed := false
			for i < n {
				ch := s[i]
				if escaped {
					escaped = false
					i++
					continue
				}
				if ch == '\\' {
					escaped = true
					i++
					continue
				}
				if ch == '"' {
					i++
					closed = true
					break
				}
				i++
			}
			if !closed {
				return nil, false
			}
			unquoted, err := strconv.Unquote(s[start:i])
			if err != nil {
				val = s[start+1 : i-1]
			} else {
				val = unquoted
			}
		} else if i < n && s[i] == '\'' {
			start := i + 1
			i++
			closed := false
			for i < n {
				if s[i] == '\'' {
					val = s[start:i]
					i++
					closed = true
					break
				}
				i++
			}
			if !closed {
				return nil, false
			}
		} else {
			start := i
			for i < n && s[i] != ' ' && s[i] != '\t' {
				i++
			}
			val = s[start:i]
		}

		// Ensure token ends cleanly on whitespace or end of line.
		if i < n && s[i] != ' ' && s[i] != '\t' {
			return nil, false
		}

		pairs = append(pairs, kvPair{key: key, val: val})
	}

	return pairs, len(pairs) > 0
}

func isValidLogfmtKey(k string) bool {
	if k == "" {
		return false
	}
	for i := 0; i < len(k); i++ {
		ch := k[i]
		isLetter := (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
		isDigit := ch >= '0' && ch <= '9'
		if i == 0 {
			if !isLetter && ch != '_' && ch != '@' {
				return false
			}
			continue
		}
		if !isLetter && !isDigit && ch != '_' && ch != '-' && ch != '.' && ch != '/' && ch != '@' {
			return false
		}
	}
	return true
}
