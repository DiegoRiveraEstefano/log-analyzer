package domain

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Level represents the normalized severity level of a log entry.
type Level string

const (
	LevelUnknown Level = "UNKNOWN"
	LevelTrace   Level = "TRACE"
	LevelDebug   Level = "DEBUG"
	LevelInfo    Level = "INFO"
	LevelWarn    Level = "WARN"
	LevelError   Level = "ERROR"
	LevelFatal   Level = "FATAL"
)

// ParseLevel normalizes a raw log level string and common aliases.
func ParseLevel(s string) Level {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "TRACE", "TRC":
		return LevelTrace
	case "DEBUG", "DBG":
		return LevelDebug
	case "INFO", "INF", "INFORMATION", "NOTICE":
		return LevelInfo
	case "WARN", "WRN", "WARNING":
		return LevelWarn
	case "ERROR", "ERR", "SEVERE":
		return LevelError
	case "FATAL", "FTL", "CRIT", "CRITICAL", "PANIC", "EMERG", "EMERGENCY", "ALERT":
		return LevelFatal
	default:
		return LevelUnknown
	}
}

// Severity returns a numeric rank used for ordering and minimum-level filtering.
func (l Level) Severity() int {
	switch l {
	case LevelTrace:
		return 1
	case LevelDebug:
		return 2
	case LevelInfo:
		return 3
	case LevelWarn:
		return 4
	case LevelError:
		return 5
	case LevelFatal:
		return 6
	default:
		return 0
	}
}

// String returns the canonical uppercase string representation of the level.
func (l Level) String() string {
	if l == "" {
		return string(LevelUnknown)
	}
	return string(l)
}

// AllLevels returns the ordered slice of known severity levels.
func AllLevels() []Level {
	return []Level{
		LevelTrace,
		LevelDebug,
		LevelInfo,
		LevelWarn,
		LevelError,
		LevelFatal,
	}
}

// Format identifies the detected log line syntax.
type Format string

const (
	FormatJSON   Format = "json"
	FormatLogfmt Format = "logfmt"
	FormatCLF    Format = "clf"
	FormatSyslog Format = "syslog"
	FormatPlain  Format = "plain"
)

// ParseFormat converts a string into a known Format value.
func ParseFormat(s string) (Format, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "json":
		return FormatJSON, true
	case "logfmt":
		return FormatLogfmt, true
	case "clf", "apache", "nginx", "combined":
		return FormatCLF, true
	case "syslog":
		return FormatSyslog, true
	case "plain", "text":
		return FormatPlain, true
	default:
		return "", false
	}
}

// String returns the format identifier.
func (f Format) String() string {
	return string(f)
}

// AllFormats returns all supported log formats.
func AllFormats() []Format {
	return []Format{
		FormatJSON,
		FormatLogfmt,
		FormatCLF,
		FormatSyslog,
		FormatPlain,
	}
}

// LogEntry is the normalized domain representation of a single log record.
type LogEntry struct {
	ID         int
	Source     string
	LineNumber int
	Timestamp  *time.Time
	RawTime    string
	Level      Level
	Message    string
	Format     Format
	Fields     map[string]any
	Raw        string
}

// FieldValue resolves a field by exact key, case-insensitive match, dotted path,
// or virtual metadata keys when not shadowed by an explicit field.
func (e LogEntry) FieldValue(key string) (any, bool) {
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return nil, false
	}

	if e.Fields != nil {
		if val, ok := e.Fields[trimmed]; ok {
			return val, true
		}
		if val, ok := lookupCaseInsensitive(e.Fields, trimmed); ok {
			return val, true
		}
		if strings.Contains(trimmed, ".") {
			if val, ok := lookupNested(e.Fields, strings.Split(trimmed, ".")); ok {
				return val, true
			}
		}
	}

	switch strings.ToLower(trimmed) {
	case "_level", "level":
		return e.Level.String(), true
	case "_format", "format":
		return string(e.Format), true
	case "_source", "source":
		return e.Source, true
	case "_msg", "message":
		return e.Message, true
	default:
		return nil, false
	}
}

// FieldString resolves a field and formats its value as a clean string.
func (e LogEntry) FieldString(key string) (string, bool) {
	val, ok := e.FieldValue(key)
	if !ok {
		return "", false
	}
	return FormatValue(val), true
}

// FlattenedFields recursively flattens Fields using dot notation into deterministic strings.
func (e LogEntry) FlattenedFields() map[string]string {
	out := make(map[string]string, len(e.Fields))
	if len(e.Fields) == 0 {
		return out
	}
	flattenMap("", e.Fields, out)
	return out
}

// SortedFieldKeys returns the sorted list of flattened field keys.
func (e LogEntry) SortedFieldKeys() []string {
	flat := e.FlattenedFields()
	keys := make([]string, 0, len(flat))
	for k := range flat {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// FormatValue converts any scalar or composite field value into a clean string.
func FormatValue(v any) string {
	if v == nil {
		return "null"
	}
	switch val := v.(type) {
	case string:
		return val
	case json.Number:
		return val.String()
	case bool:
		return strconv.FormatBool(val)
	case int:
		return strconv.Itoa(val)
	case int8, int16, int32, int64:
		return fmt.Sprintf("%d", val)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", val)
	case float32:
		return strconv.FormatFloat(float64(val), 'f', -1, 32)
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	case map[string]any, []any:
		b, err := json.Marshal(val)
		if err == nil {
			return string(b)
		}
		return fmt.Sprint(val)
	default:
		return fmt.Sprint(val)
	}
}

func lookupCaseInsensitive(m map[string]any, key string) (any, bool) {
	lower := strings.ToLower(key)
	for k, v := range m {
		if strings.ToLower(k) == lower {
			return v, true
		}
	}
	return nil, false
}

func lookupNested(m map[string]any, parts []string) (any, bool) {
	current := any(m)
	for _, part := range parts {
		mp, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		val, exists := mp[part]
		if !exists {
			val, exists = lookupCaseInsensitive(mp, part)
			if !exists {
				return nil, false
			}
		}
		current = val
	}
	return current, true
}

func flattenMap(prefix string, m map[string]any, out map[string]string) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		fullKey := k
		if prefix != "" {
			fullKey = prefix + "." + k
		}
		v := m[k]
		if nested, ok := v.(map[string]any); ok && len(nested) > 0 {
			flattenMap(fullKey, nested, out)
			continue
		}
		out[fullKey] = FormatValue(v)
	}
}
