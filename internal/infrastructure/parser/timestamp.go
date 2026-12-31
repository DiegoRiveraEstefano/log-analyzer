package parser

import (
	"strconv"
	"strings"
	"time"
)

var timestampLayouts = []string{
	time.RFC3339Nano,
	time.RFC3339,
	"2006-01-02T15:04:05.999999999Z0700",
	"2006-01-02T15:04:05.999999999",
	"2006-01-02 15:04:05.999999999 -0700 MST",
	"2006-01-02 15:04:05.999999999 -0700",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02 15:04:05,999",
	"2006-01-02 15:04:05",
	"2006/01/02 15:04:05.999999",
	"2006/01/02 15:04:05",
	"02/Jan/2006:15:04:05 -0700",
	"Jan _2 15:04:05",
	"Jan 2 15:04:05",
}

// ParseTimestamp attempts to parse a timestamp from standard log formats or Unix epochs.
func ParseTimestamp(raw string) (*time.Time, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, false
	}

	if ts, ok := parseUnixTimestamp(s); ok {
		return ts, true
	}

	for _, layout := range timestampLayouts {
		t, err := time.Parse(layout, s)
		if err == nil {
			if t.Year() == 0 {
				t = t.AddDate(time.Now().Year(), 0, 0)
			}
			utc := t
			return &utc, true
		}
	}

	return nil, false
}

func parseUnixTimestamp(s string) (*time.Time, bool) {
	if i, err := strconv.ParseInt(s, 10, 64); err == nil {
		return unixIntToTime(i)
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil && f >= 1e9 && f < 1e11 {
		sec := int64(f)
		nsec := int64((f - float64(sec)) * 1e9)
		t := time.Unix(sec, nsec).UTC()
		return &t, true
	}
	return nil, false
}

func unixIntToTime(v int64) (*time.Time, bool) {
	switch {
	case v >= 1_000_000_000 && v < 100_000_000_000:
		t := time.Unix(v, 0).UTC()
		return &t, true
	case v >= 1_000_000_000_000 && v < 100_000_000_000_000:
		t := time.UnixMilli(v).UTC()
		return &t, true
	case v >= 1_000_000_000_000_000 && v < 100_000_000_000_000_000:
		t := time.UnixMicro(v).UTC()
		return &t, true
	case v >= 1_000_000_000_000_000_000:
		t := time.Unix(0, v).UTC()
		return &t, true
	default:
		return nil, false
	}
}

// ExtractLeadingTimestamp tries to pull a timestamp prefix from an unstructured line.
func ExtractLeadingTimestamp(line string) (*time.Time, string, string) {
	s := strings.TrimLeft(line, " \t")
	if s == "" {
		return nil, "", line
	}

	// Bracketed timestamp: [2026-01-02 15:04:05] rest
	if strings.HasPrefix(s, "[") {
		if end := strings.IndexByte(s, ']'); end > 1 && end <= 45 {
			candidate := s[1:end]
			if ts, ok := ParseTimestamp(candidate); ok {
				return ts, candidate, strings.TrimSpace(s[end+1:])
			}
		}
	}

	// First token (e.g. RFC3339) or first two/three tokens (e.g. "2026-01-02 15:04:05").
	fields := strings.Fields(s)
	for _, n := range []int{3, 2, 1} {
		if len(fields) < n {
			continue
		}
		candidate := strings.Join(fields[:n], " ")
		if ts, ok := ParseTimestamp(candidate); ok {
			rest := strings.TrimSpace(strings.TrimPrefix(s, candidate))
			// Handle multiple spaces between tokens (e.g. "Jan  2 15:04:05").
			if rest == s {
				idx := findTokenEnd(s, n)
				rest = strings.TrimSpace(s[idx:])
			}
			return ts, candidate, rest
		}
	}

	return nil, "", s
}

func findTokenEnd(s string, n int) int {
	inSpace := true
	count := 0
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' || s[i] == '\t' {
			if !inSpace && count == n {
				return i
			}
			inSpace = true
			continue
		}
		if inSpace {
			count++
			inSpace = false
		}
	}
	return len(s)
}
