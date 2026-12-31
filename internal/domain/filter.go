package domain

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// KVOperator specifies the comparison operator for a key-value filter.
type KVOperator string

const (
	OpEquals    KVOperator = "="
	OpNotEquals KVOperator = "!="
	OpContains  KVOperator = "~="
	OpRegex     KVOperator = "=~"
	OpGT        KVOperator = ">"
	OpGTE       KVOperator = ">="
	OpLT        KVOperator = "<"
	OpLTE       KVOperator = "<="
	OpExists    KVOperator = "exists"
)

// KeyValueFilter represents a predicate on a structured log field.
type KeyValueFilter struct {
	Key   string
	Op    KVOperator
	Value string
}

// String renders the filter in canonical expression syntax.
func (kv KeyValueFilter) String() string {
	if kv.Op == OpExists {
		return kv.Key + ":*"
	}
	val := kv.Value
	if strings.ContainsAny(val, " \t\"") {
		val = strconv.Quote(val)
	}
	return kv.Key + string(kv.Op) + val
}

// ParseKeyValueFilter parses expressions like key=val, status>=500, msg~=timeout,
// path=~^/api, key:*, or exists:key.
func ParseKeyValueFilter(expr string) (KeyValueFilter, error) {
	s := strings.TrimSpace(expr)
	if s == "" {
		return KeyValueFilter{}, errors.New("empty key-value filter expression")
	}

	if strings.HasPrefix(strings.ToLower(s), "exists:") {
		key := strings.TrimSpace(s[len("exists:"):])
		if key == "" {
			return KeyValueFilter{}, fmt.Errorf("missing key in %q", expr)
		}
		return KeyValueFilter{Key: key, Op: OpExists}, nil
	}

	if strings.HasSuffix(s, ":*") {
		key := strings.TrimSpace(strings.TrimSuffix(s, ":*"))
		if key == "" {
			return KeyValueFilter{}, fmt.Errorf("missing key in %q", expr)
		}
		return KeyValueFilter{Key: key, Op: OpExists}, nil
	}

	// Check multi-character operators before single-character operators.
	ops := []KVOperator{OpNotEquals, OpContains, OpRegex, OpGTE, OpLTE, OpEquals, OpGT, OpLT}
	bestIdx := -1
	var bestOp KVOperator
	for _, op := range ops {
		idx := findOperatorOutsideQuotes(s, string(op))
		if idx <= 0 {
			continue
		}
		if bestIdx == -1 || idx < bestIdx || (idx == bestIdx && len(op) > len(bestOp)) {
			bestIdx = idx
			bestOp = op
		}
	}

	if bestIdx <= 0 {
		return KeyValueFilter{}, fmt.Errorf("invalid key-value filter %q (expected key<op>value or key:*)", expr)
	}

	key := strings.TrimSpace(s[:bestIdx])
	rawVal := strings.TrimSpace(s[bestIdx+len(bestOp):])
	if key == "" {
		return KeyValueFilter{}, fmt.Errorf("missing key in %q", expr)
	}
	if rawVal == "" {
		return KeyValueFilter{}, fmt.Errorf("missing value in %q", expr)
	}

	val := unquoteValue(rawVal)
	return KeyValueFilter{
		Key:   key,
		Op:    bestOp,
		Value: val,
	}, nil
}

// FilterChip is a discrete display item representing one active filter criterion.
type FilterChip struct {
	ID    string
	Kind  string
	Label string
}

// FilterQuery describes all active criteria for filtering log entries.
type FilterQuery struct {
	Search        string
	Regex         string
	CaseSensitive bool
	InvertMatch   bool
	Levels        []Level
	MinLevel      Level
	KeyValues     []KeyValueFilter
	Formats       []Format
	Sources       []string
	Since         *time.Time
	Until         *time.Time
}

// IsEmpty reports whether no filter criteria are active.
func (q FilterQuery) IsEmpty() bool {
	return q.Search == "" &&
		q.Regex == "" &&
		!q.CaseSensitive &&
		!q.InvertMatch &&
		len(q.Levels) == 0 &&
		(q.MinLevel == "" || q.MinLevel == LevelUnknown) &&
		len(q.KeyValues) == 0 &&
		len(q.Formats) == 0 &&
		len(q.Sources) == 0 &&
		q.Since == nil &&
		q.Until == nil
}

// HasMatchCriteria reports whether any matching criterion (other than flags) is set.
func (q FilterQuery) HasMatchCriteria() bool {
	return q.Search != "" ||
		q.Regex != "" ||
		len(q.Levels) > 0 ||
		(q.MinLevel != "" && q.MinLevel != LevelUnknown) ||
		len(q.KeyValues) > 0 ||
		len(q.Formats) > 0 ||
		len(q.Sources) > 0 ||
		q.Since != nil ||
		q.Until != nil
}

// Clone returns a deep copy of the query.
func (q FilterQuery) Clone() FilterQuery {
	c := q
	if q.Levels != nil {
		c.Levels = slices.Clone(q.Levels)
	}
	if q.KeyValues != nil {
		c.KeyValues = slices.Clone(q.KeyValues)
	}
	if q.Formats != nil {
		c.Formats = slices.Clone(q.Formats)
	}
	if q.Sources != nil {
		c.Sources = slices.Clone(q.Sources)
	}
	if q.Since != nil {
		t := *q.Since
		c.Since = &t
	}
	if q.Until != nil {
		t := *q.Until
		c.Until = &t
	}
	return c
}

// Reset clears all filter fields.
func (q *FilterQuery) Reset() {
	*q = FilterQuery{}
}

// HasLevel reports whether l is explicitly present in Levels.
func (q FilterQuery) HasLevel(l Level) bool {
	return slices.Contains(q.Levels, l)
}

// ToggleLevel adds l if absent or removes it if present.
func (q *FilterQuery) ToggleLevel(l Level) {
	if l == "" || l == LevelUnknown {
		return
	}
	if idx := slices.Index(q.Levels, l); idx >= 0 {
		q.Levels = slices.Delete(q.Levels, idx, idx+1)
		return
	}
	q.Levels = append(q.Levels, l)
}

// SetLevels replaces Levels with unique valid entries.
func (q *FilterQuery) SetLevels(levels []Level) {
	q.Levels = nil
	for _, l := range levels {
		if l == "" || l == LevelUnknown || q.HasLevel(l) {
			continue
		}
		q.Levels = append(q.Levels, l)
	}
}

// HasFormat reports whether f is present in Formats.
func (q FilterQuery) HasFormat(f Format) bool {
	return slices.Contains(q.Formats, f)
}

// ToggleFormat adds f if absent or removes it if present.
func (q *FilterQuery) ToggleFormat(f Format) {
	if f == "" {
		return
	}
	if idx := slices.Index(q.Formats, f); idx >= 0 {
		q.Formats = slices.Delete(q.Formats, idx, idx+1)
		return
	}
	q.Formats = append(q.Formats, f)
}

// AddKeyValue replaces any existing filter with identical key and operator, or appends.
func (q *FilterQuery) AddKeyValue(kv KeyValueFilter) {
	for i := range q.KeyValues {
		if strings.EqualFold(q.KeyValues[i].Key, kv.Key) && q.KeyValues[i].Op == kv.Op {
			q.KeyValues[i] = kv
			return
		}
	}
	q.KeyValues = append(q.KeyValues, kv)
}

// RemoveKeyValue removes the key-value filter at index if in bounds.
func (q *FilterQuery) RemoveKeyValue(index int) {
	if index < 0 || index >= len(q.KeyValues) {
		return
	}
	q.KeyValues = slices.Delete(q.KeyValues, index, index+1)
}

// AddSource adds a source substring filter if not already present.
func (q *FilterQuery) AddSource(src string) {
	trimmed := strings.TrimSpace(src)
	if trimmed == "" {
		return
	}
	for _, existing := range q.Sources {
		if strings.EqualFold(existing, trimmed) {
			return
		}
	}
	q.Sources = append(q.Sources, trimmed)
}

// ActiveChips returns a slice of removable filter chips describing the query state.
func (q FilterQuery) ActiveChips() []FilterChip {
	var chips []FilterChip
	if q.Search != "" {
		chips = append(chips, FilterChip{ID: "search", Kind: "search", Label: "text:" + q.Search})
	}
	if q.Regex != "" {
		chips = append(chips, FilterChip{ID: "regex", Kind: "regex", Label: "/" + q.Regex + "/"})
	}
	if q.CaseSensitive {
		chips = append(chips, FilterChip{ID: "case", Kind: "flag", Label: "case:sensitive"})
	}
	if q.InvertMatch {
		chips = append(chips, FilterChip{ID: "invert", Kind: "flag", Label: "invert:true"})
	}
	if q.MinLevel != "" && q.MinLevel != LevelUnknown {
		chips = append(chips, FilterChip{ID: "min_level", Kind: "level", Label: "level>=" + q.MinLevel.String()})
	}
	for _, l := range q.Levels {
		chips = append(chips, FilterChip{
			ID:    "level:" + l.String(),
			Kind:  "level",
			Label: "level:" + l.String(),
		})
	}
	for i, kv := range q.KeyValues {
		chips = append(chips, FilterChip{
			ID:    fmt.Sprintf("kv:%d", i),
			Kind:  "kv",
			Label: kv.String(),
		})
	}
	for _, f := range q.Formats {
		chips = append(chips, FilterChip{
			ID:    "format:" + string(f),
			Kind:  "format",
			Label: "format:" + string(f),
		})
	}
	for i, s := range q.Sources {
		chips = append(chips, FilterChip{
			ID:    fmt.Sprintf("source:%d", i),
			Kind:  "source",
			Label: "source:" + s,
		})
	}
	if q.Since != nil {
		chips = append(chips, FilterChip{
			ID:    "since",
			Kind:  "time",
			Label: "since:" + q.Since.Format(time.RFC3339),
		})
	}
	if q.Until != nil {
		chips = append(chips, FilterChip{
			ID:    "until",
			Kind:  "time",
			Label: "until:" + q.Until.Format(time.RFC3339),
		})
	}
	return chips
}

// RemoveChip removes the filter identified by chip ID.
func (q *FilterQuery) RemoveChip(id string) {
	switch {
	case id == "search":
		q.Search = ""
	case id == "regex":
		q.Regex = ""
	case id == "case":
		q.CaseSensitive = false
	case id == "invert":
		q.InvertMatch = false
	case id == "min_level":
		q.MinLevel = ""
	case id == "since":
		q.Since = nil
	case id == "until":
		q.Until = nil
	case strings.HasPrefix(id, "level:"):
		lvl := ParseLevel(strings.TrimPrefix(id, "level:"))
		if idx := slices.Index(q.Levels, lvl); idx >= 0 {
			q.Levels = slices.Delete(q.Levels, idx, idx+1)
		}
	case strings.HasPrefix(id, "kv:"):
		idx, err := strconv.Atoi(strings.TrimPrefix(id, "kv:"))
		if err == nil {
			q.RemoveKeyValue(idx)
		}
	case strings.HasPrefix(id, "format:"):
		f, ok := ParseFormat(strings.TrimPrefix(id, "format:"))
		if ok {
			if idx := slices.Index(q.Formats, f); idx >= 0 {
				q.Formats = slices.Delete(q.Formats, idx, idx+1)
			}
		}
	case strings.HasPrefix(id, "source:"):
		idx, err := strconv.Atoi(strings.TrimPrefix(id, "source:"))
		if err == nil && idx >= 0 && idx < len(q.Sources) {
			q.Sources = slices.Delete(q.Sources, idx, idx+1)
		}
	}
}

// ParseQueryString parses a unified DSL query string into a FilterQuery.
// Supported tokens:
//   - level:error,warn | lvl:info | minlevel:warn | level>=warn
//   - format:json,logfmt | fmt:json
//   - source:auth | file:app.log
//   - /regex/ or /regex/i (i forces case-insensitive)
//   - key=val, key!=val, key~=sub, key=~re, key>=500, key>100, key<=200, key<10, key:*, exists:key
//   - bare or quoted terms joined into Search
func ParseQueryString(raw string) (FilterQuery, error) {
	tokens, err := tokenizeQuery(raw)
	if err != nil {
		return FilterQuery{}, err
	}

	var q FilterQuery
	var searchTerms []string

	for _, tok := range tokens {
		if tok == "" {
			continue
		}

		// Regex literal: /pattern/ or /pattern/i
		if strings.HasPrefix(tok, "/") && len(tok) > 1 {
			if strings.HasSuffix(tok, "/i") && len(tok) > 2 {
				q.Regex = tok[1 : len(tok)-2]
				q.CaseSensitive = false
				continue
			}
			if strings.HasSuffix(tok, "/") {
				q.Regex = tok[1 : len(tok)-1]
				continue
			}
		}

		lower := strings.ToLower(tok)

		switch {
		case strings.HasPrefix(lower, "level:"), strings.HasPrefix(lower, "lvl:"):
			val := tok[strings.IndexByte(tok, ':')+1:]
			for _, part := range strings.Split(val, ",") {
				p := strings.TrimSpace(part)
				if p == "" {
					continue
				}
				l := ParseLevel(p)
				if l == LevelUnknown {
					return FilterQuery{}, fmt.Errorf("unknown log level %q", p)
				}
				if !q.HasLevel(l) {
					q.Levels = append(q.Levels, l)
				}
			}
		case strings.HasPrefix(lower, "minlevel:"), strings.HasPrefix(lower, "level>="):
			var val string
			if strings.HasPrefix(lower, "minlevel:") {
				val = tok[len("minlevel:"):]
			} else {
				val = tok[len("level>="):]
			}
			l := ParseLevel(val)
			if l == LevelUnknown {
				return FilterQuery{}, fmt.Errorf("unknown min level %q", val)
			}
			q.MinLevel = l
		case strings.HasPrefix(lower, "format:"), strings.HasPrefix(lower, "fmt:"):
			val := tok[strings.IndexByte(tok, ':')+1:]
			for _, part := range strings.Split(val, ",") {
				p := strings.TrimSpace(part)
				if p == "" {
					continue
				}
				f, ok := ParseFormat(p)
				if !ok {
					return FilterQuery{}, fmt.Errorf("unknown log format %q", p)
				}
				if !q.HasFormat(f) {
					q.Formats = append(q.Formats, f)
				}
			}
		case strings.HasPrefix(lower, "source:"), strings.HasPrefix(lower, "file:"):
			val := tok[strings.IndexByte(tok, ':')+1:]
			if val == "" {
				return FilterQuery{}, fmt.Errorf("missing value in %q", tok)
			}
			q.AddSource(val)
		case strings.HasPrefix(lower, "exists:"), strings.HasSuffix(tok, ":*"):
			kv, err := ParseKeyValueFilter(tok)
			if err != nil {
				return FilterQuery{}, err
			}
			q.AddKeyValue(kv)
		case looksLikeKVToken(tok):
			kv, err := ParseKeyValueFilter(tok)
			if err != nil {
				return FilterQuery{}, err
			}
			q.AddKeyValue(kv)
		default:
			searchTerms = append(searchTerms, unquoteValue(tok))
		}
	}

	if len(searchTerms) > 0 {
		q.Search = strings.Join(searchTerms, " ")
	}
	return q, nil
}

func looksLikeKVToken(tok string) bool {
	if strings.HasPrefix(tok, "\"") || strings.HasPrefix(tok, "'") {
		return false
	}
	for _, op := range []string{"!=", "~=", "=~", ">=", "<=", "=", ">", "<"} {
		if idx := findOperatorOutsideQuotes(tok, op); idx > 0 {
			return true
		}
	}
	return false
}

func findOperatorOutsideQuotes(s, op string) int {
	inQuote := byte(0)
	escaped := false
	for i := 0; i <= len(s)-len(op); i++ {
		ch := s[i]
		if escaped {
			escaped = false
			continue
		}
		if ch == '\\' && inQuote == '"' {
			escaped = true
			continue
		}
		if inQuote != 0 {
			if ch == inQuote {
				inQuote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			inQuote = ch
			continue
		}
		if strings.HasPrefix(s[i:], op) {
			return i
		}
	}
	return -1
}

func unquoteValue(s string) string {
	if len(s) >= 2 {
		if s[0] == '"' && s[len(s)-1] == '"' {
			if unquoted, err := strconv.Unquote(s); err == nil {
				return unquoted
			}
			return s[1 : len(s)-1]
		}
		if s[0] == '\'' && s[len(s)-1] == '\'' {
			return s[1 : len(s)-1]
		}
	}
	return s
}

func tokenizeQuery(input string) ([]string, error) {
	var tokens []string
	var cur strings.Builder
	inQuote := byte(0)
	escaped := false
	hasToken := false

	for i := 0; i < len(input); i++ {
		ch := input[i]
		if escaped {
			cur.WriteByte(ch)
			escaped = false
			hasToken = true
			continue
		}
		if ch == '\\' && inQuote == '"' {
			cur.WriteByte(ch)
			escaped = true
			hasToken = true
			continue
		}
		if inQuote != 0 {
			cur.WriteByte(ch)
			if ch == inQuote {
				inQuote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			inQuote = ch
			cur.WriteByte(ch)
			hasToken = true
			continue
		}
		if ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' {
			if hasToken {
				tokens = append(tokens, cur.String())
				cur.Reset()
				hasToken = false
			}
			continue
		}
		cur.WriteByte(ch)
		hasToken = true
	}

	if inQuote != 0 {
		return nil, errors.New("unterminated quote in query string")
	}
	if hasToken {
		tokens = append(tokens, cur.String())
	}
	return tokens, nil
}
