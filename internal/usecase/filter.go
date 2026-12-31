package usecase

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

// FilterUseCase compiles and evaluates FilterQuery predicates over log entries.
type FilterUseCase struct{}

// NewFilterUseCase constructs a FilterUseCase.
func NewFilterUseCase() *FilterUseCase {
	return &FilterUseCase{}
}

type compiledKV struct {
	filter domain.KeyValueFilter
	regex  *regexp.Regexp
	numVal float64
	hasNum bool
}

// CompiledFilter holds pre-compiled regexes and normalized criteria for fast evaluation.
type CompiledFilter struct {
	query     domain.FilterQuery
	search    string
	regex     *regexp.Regexp
	sources   []string
	keyValues []compiledKV
}

// Compile validates and pre-compiles a FilterQuery.
func (uc *FilterUseCase) Compile(q domain.FilterQuery) (*CompiledFilter, error) {
	cf := &CompiledFilter{
		query:  q.Clone(),
		search: q.Search,
	}
	if !q.CaseSensitive && cf.search != "" {
		cf.search = strings.ToLower(cf.search)
	}

	if q.Regex != "" {
		pattern := q.Regex
		if !q.CaseSensitive && !strings.HasPrefix(pattern, "(?i)") {
			pattern = "(?i)" + pattern
		}
		rx, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("invalid regex %q: %w", q.Regex, err)
		}
		cf.regex = rx
	}

	if len(q.Sources) > 0 {
		cf.sources = make([]string, len(q.Sources))
		for i, s := range q.Sources {
			cf.sources[i] = strings.ToLower(s)
		}
	}

	if len(q.KeyValues) > 0 {
		cf.keyValues = make([]compiledKV, len(q.KeyValues))
		for i, kv := range q.KeyValues {
			ckv := compiledKV{filter: kv}
			if kv.Op == domain.OpRegex {
				pattern := kv.Value
				if !q.CaseSensitive && !strings.HasPrefix(pattern, "(?i)") {
					pattern = "(?i)" + pattern
				}
				rx, err := regexp.Compile(pattern)
				if err != nil {
					return nil, fmt.Errorf("invalid regex in filter %q: %w", kv.String(), err)
				}
				ckv.regex = rx
			}
			if kv.Op == domain.OpGT || kv.Op == domain.OpGTE || kv.Op == domain.OpLT || kv.Op == domain.OpLTE {
				if f, err := strconv.ParseFloat(kv.Value, 64); err == nil {
					ckv.numVal = f
					ckv.hasNum = true
				}
			}
			cf.keyValues[i] = ckv
		}
	}

	return cf, nil
}

// Match reports whether entry satisfies the compiled filter query.
func (cf *CompiledFilter) Match(entry domain.LogEntry) bool {
	if !cf.query.HasMatchCriteria() {
		return true
	}

	matched := cf.matchCriteria(entry)
	if cf.query.InvertMatch {
		return !matched
	}
	return matched
}

func (cf *CompiledFilter) matchCriteria(entry domain.LogEntry) bool {
	if len(cf.query.Levels) > 0 && !slices.Contains(cf.query.Levels, entry.Level) {
		return false
	}

	if cf.query.MinLevel != "" && cf.query.MinLevel != domain.LevelUnknown {
		if entry.Level.Severity() < cf.query.MinLevel.Severity() {
			return false
		}
	}

	if len(cf.query.Formats) > 0 && !slices.Contains(cf.query.Formats, entry.Format) {
		return false
	}

	if len(cf.sources) > 0 {
		srcLower := strings.ToLower(entry.Source)
		found := false
		for _, want := range cf.sources {
			if strings.Contains(srcLower, want) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	if cf.query.Since != nil {
		if entry.Timestamp == nil || entry.Timestamp.Before(*cf.query.Since) {
			return false
		}
	}

	if cf.query.Until != nil {
		if entry.Timestamp == nil || entry.Timestamp.After(*cf.query.Until) {
			return false
		}
	}

	for _, ckv := range cf.keyValues {
		if !matchKeyValue(entry, ckv, cf.query.CaseSensitive) {
			return false
		}
	}

	if cf.search != "" {
		if !matchSearch(entry, cf.search, cf.query.CaseSensitive) {
			return false
		}
	}

	if cf.regex != nil && !cf.regex.MatchString(entry.Raw) {
		return false
	}

	return true
}

// Apply compiles q and returns all matching entries in original order.
func (uc *FilterUseCase) Apply(entries []domain.LogEntry, q domain.FilterQuery) ([]domain.LogEntry, error) {
	if !q.HasMatchCriteria() {
		out := make([]domain.LogEntry, len(entries))
		copy(out, entries)
		return out, nil
	}

	compiled, err := uc.Compile(q)
	if err != nil {
		return nil, err
	}

	out := make([]domain.LogEntry, 0, len(entries))
	for _, entry := range entries {
		if compiled.Match(entry) {
			out = append(out, entry)
		}
	}
	return out, nil
}

func matchSearch(entry domain.LogEntry, needle string, caseSensitive bool) bool {
	if caseSensitive {
		if strings.Contains(entry.Raw, needle) || strings.Contains(entry.Message, needle) {
			return true
		}
		for k, v := range entry.FlattenedFields() {
			if strings.Contains(k, needle) || strings.Contains(v, needle) {
				return true
			}
		}
		return false
	}

	if strings.Contains(strings.ToLower(entry.Raw), needle) ||
		strings.Contains(strings.ToLower(entry.Message), needle) {
		return true
	}
	for k, v := range entry.FlattenedFields() {
		if strings.Contains(strings.ToLower(k), needle) || strings.Contains(strings.ToLower(v), needle) {
			return true
		}
	}
	return false
}

func matchKeyValue(entry domain.LogEntry, ckv compiledKV, caseSensitive bool) bool {
	val, exists := entry.FieldString(ckv.filter.Key)
	if ckv.filter.Op == domain.OpExists {
		return exists
	}
	if !exists {
		return ckv.filter.Op == domain.OpNotEquals
	}

	target := ckv.filter.Value
	left := val
	right := target
	if !caseSensitive {
		left = strings.ToLower(val)
		right = strings.ToLower(target)
	}

	switch ckv.filter.Op {
	case domain.OpEquals:
		return left == right
	case domain.OpNotEquals:
		return left != right
	case domain.OpContains:
		return strings.Contains(left, right)
	case domain.OpRegex:
		return ckv.regex != nil && ckv.regex.MatchString(val)
	case domain.OpGT, domain.OpGTE, domain.OpLT, domain.OpLTE:
		if ckv.hasNum {
			if numLeft, err := strconv.ParseFloat(val, 64); err == nil {
				return compareFloat(numLeft, ckv.numVal, ckv.filter.Op)
			}
		}
		return compareString(left, right, ckv.filter.Op)
	default:
		return false
	}
}

func compareFloat(a, b float64, op domain.KVOperator) bool {
	switch op {
	case domain.OpGT:
		return a > b
	case domain.OpGTE:
		return a >= b
	case domain.OpLT:
		return a < b
	case domain.OpLTE:
		return a <= b
	default:
		return false
	}
}

func compareString(a, b string, op domain.KVOperator) bool {
	switch op {
	case domain.OpGT:
		return a > b
	case domain.OpGTE:
		return a >= b
	case domain.OpLT:
		return a < b
	case domain.OpLTE:
		return a <= b
	default:
		return false
	}
}
