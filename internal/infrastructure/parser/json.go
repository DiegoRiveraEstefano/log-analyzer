package parser

import (
	"encoding/json"
	"io"
	"sort"
	"strings"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

// JSONParser parses single-line JSON log objects.
type JSONParser struct{}

// NewJSONParser creates a JSONParser.
func NewJSONParser() *JSONParser {
	return &JSONParser{}
}

// Name returns FormatJSON.
func (p *JSONParser) Name() domain.Format {
	return domain.FormatJSON
}

// Parse parses a JSON object log line, preserving exact numbers via json.Decoder.UseNumber.
func (p *JSONParser) Parse(line string) (*domain.LogEntry, bool) {
	trimmed := strings.TrimSpace(line)
	if len(trimmed) < 2 || trimmed[0] != '{' || trimmed[len(trimmed)-1] != '}' {
		return nil, false
	}

	dec := json.NewDecoder(strings.NewReader(trimmed))
	dec.UseNumber()

	var obj map[string]any
	if err := dec.Decode(&obj); err != nil || obj == nil {
		return nil, false
	}

	// Ensure no trailing non-whitespace tokens remain.
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, false
	}

	flat := make(map[string]any, len(obj))
	flattenAny("", obj, flat)

	entry := &domain.LogEntry{
		Format: domain.FormatJSON,
		Level:  domain.LevelUnknown,
		Fields: flat,
		Raw:    line,
	}

	if rawTS, ok := firstStringField(flat, "timestamp", "time", "ts", "@timestamp", "datetime", "date", "t"); ok {
		entry.RawTime = rawTS
		if ts, parsed := ParseTimestamp(rawTS); parsed {
			entry.Timestamp = ts
		}
	}

	if rawLevel, ok := firstStringField(flat, "level", "lvl", "severity", "loglevel", "log.level"); ok {
		entry.Level = domain.ParseLevel(rawLevel)
	}

	if msg, ok := firstStringField(flat, "msg", "message", "text", "body", "error", "err"); ok {
		entry.Message = msg
	} else {
		entry.Message = trimmed
	}

	return entry, true
}

func flattenAny(prefix string, m map[string]any, out map[string]any) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		full := k
		if prefix != "" {
			full = prefix + "." + k
		}
		v := m[k]
		if nested, ok := v.(map[string]any); ok && len(nested) > 0 {
			flattenAny(full, nested, out)
			continue
		}
		out[full] = v
	}
}

func firstStringField(fields map[string]any, keys ...string) (string, bool) {
	for _, key := range keys {
		if val, ok := fields[key]; ok {
			s := strings.TrimSpace(domain.FormatValue(val))
			if s != "" && s != "null" {
				return s, true
			}
		}
		lower := strings.ToLower(key)
		for k, val := range fields {
			if strings.ToLower(k) == lower {
				s := strings.TrimSpace(domain.FormatValue(val))
				if s != "" && s != "null" {
					return s, true
				}
			}
		}
	}
	return "", false
}
