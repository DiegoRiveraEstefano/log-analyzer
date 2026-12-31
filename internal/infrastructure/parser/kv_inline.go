package parser

import (
	"regexp"
	"strings"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

var (
	inlineKVRegex = regexp.MustCompile(`(?:^|[\s\[,;])([A-Za-z_][A-Za-z0-9_.\-]*)=("(?:\\.|[^"\\])*"|'[^']*'|[^\s\],;]+)`)
	leadingLvlRx  = regexp.MustCompile(`^(?:\[([A-Za-z]+)\]|([A-Za-z]+):?)(?:\s+|$)`)
)

func extractInlineKV(text string) map[string]any {
	matches := inlineKVRegex.FindAllStringSubmatch(text, -1)
	if len(matches) == 0 {
		return nil
	}
	out := make(map[string]any, len(matches))
	for _, m := range matches {
		key := m[1]
		rawVal := m[2]
		if len(rawVal) >= 2 && rawVal[0] == '"' && rawVal[len(rawVal)-1] == '"' {
			val := strings.ReplaceAll(rawVal[1:len(rawVal)-1], `\"`, `"`)
			val = strings.ReplaceAll(val, `\\`, `\`)
			out[key] = val
		} else if len(rawVal) >= 2 && rawVal[0] == '\'' && rawVal[len(rawVal)-1] == '\'' {
			out[key] = rawVal[1 : len(rawVal)-1]
		} else {
			out[key] = rawVal
		}
	}
	return out
}

func detectInlineLevel(text string) domain.Level {
	m := leadingLvlRx.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return domain.LevelUnknown
	}
	tok := m[1]
	if tok == "" {
		tok = m[2]
	}
	return domain.ParseLevel(tok)
}
