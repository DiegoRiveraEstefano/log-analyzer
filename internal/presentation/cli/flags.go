package cli

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
	"github.com/DiegoRiveraEstefano/log-analyzer/internal/usecase"
	"github.com/spf13/cobra"
)

// FilterFlags holds CLI flags shared across commands that load and filter logs.
type FilterFlags struct {
	Search        string
	Grep          string
	Query         string
	Levels        string
	MinLevel      string
	KVs           []string
	FormatFilter  string
	Sources       []string
	Since         string
	Until         string
	CaseSensitive bool
	InvertMatch   bool
	Glob          string
	NoRecursive   bool
}

// Bind registers all shared load/filter flags on cmd.
func (f *FilterFlags) Bind(cmd *cobra.Command) {
	fs := cmd.Flags()
	fs.StringVarP(&f.Search, "search", "s", "", "Plain text search query")
	fs.StringVarP(&f.Grep, "grep", "g", "", "Greppable regular expression pattern")
	fs.StringVarP(&f.Query, "query", "q", "", "Unified query DSL (e.g. 'level:error,warn status>=500 /timeout/')")
	fs.StringVarP(&f.Levels, "level", "l", "", "Comma-separated log levels (e.g. ERROR,WARN)")
	fs.StringVar(&f.MinLevel, "min-level", "", "Minimum severity level (TRACE,DEBUG,INFO,WARN,ERROR,FATAL)")
	fs.StringSliceVarP(&f.KVs, "kv", "k", nil, "Key-value filter (repeatable, e.g. -k service=auth -k status>=500)")
	fs.StringVar(&f.FormatFilter, "format-filter", "", "Comma-separated log formats (json,logfmt,clf,syslog,plain)")
	fs.StringSliceVar(&f.Sources, "source", nil, "Filter by source path substring (repeatable)")
	fs.StringVar(&f.Since, "since", "", "Include entries at or after timestamp (RFC3339 or YYYY-MM-DD HH:MM:SS)")
	fs.StringVar(&f.Until, "until", "", "Include entries at or before timestamp (RFC3339 or YYYY-MM-DD HH:MM:SS)")
	fs.BoolVarP(&f.CaseSensitive, "case-sensitive", "C", false, "Make text and regex matching case-sensitive")
	fs.BoolVarP(&f.InvertMatch, "invert-match", "v", false, "Invert match (select non-matching entries, like grep -v)")
	fs.StringVar(&f.Glob, "glob", "", "Filename glob pattern when scanning directories (e.g. '*.log')")
	fs.BoolVar(&f.NoRecursive, "no-recursive", false, "Disable recursive directory scanning")
}

// ToLoadOptions converts loader-related flags into domain.LoadOptions.
func (f *FilterFlags) ToLoadOptions() domain.LoadOptions {
	return domain.LoadOptions{
		Recursive: !f.NoRecursive,
		Glob:      f.Glob,
	}
}

// ToFilterQuery parses the unified DSL query first and merges explicit flags on top.
func (f *FilterFlags) ToFilterQuery() (domain.FilterQuery, error) {
	var q domain.FilterQuery
	if strings.TrimSpace(f.Query) != "" {
		parsed, err := domain.ParseQueryString(f.Query)
		if err != nil {
			return domain.FilterQuery{}, fmt.Errorf("parse --query: %w", err)
		}
		q = parsed
	}

	if f.Search != "" {
		q.Search = f.Search
	}
	if f.Grep != "" {
		q.Regex = f.Grep
	}
	if f.CaseSensitive {
		q.CaseSensitive = true
	}
	if f.InvertMatch {
		q.InvertMatch = true
	}

	if strings.TrimSpace(f.Levels) != "" {
		var levels []domain.Level
		for _, part := range strings.Split(f.Levels, ",") {
			p := strings.TrimSpace(part)
			if p == "" {
				continue
			}
			l := domain.ParseLevel(p)
			if l == domain.LevelUnknown {
				return domain.FilterQuery{}, fmt.Errorf("unknown log level %q", p)
			}
			levels = append(levels, l)
		}
		q.SetLevels(levels)
	}

	if strings.TrimSpace(f.MinLevel) != "" {
		l := domain.ParseLevel(f.MinLevel)
		if l == domain.LevelUnknown {
			return domain.FilterQuery{}, fmt.Errorf("unknown min-level %q", f.MinLevel)
		}
		q.MinLevel = l
	}

	for _, expr := range f.KVs {
		kv, err := domain.ParseKeyValueFilter(expr)
		if err != nil {
			return domain.FilterQuery{}, fmt.Errorf("parse --kv %q: %w", expr, err)
		}
		q.AddKeyValue(kv)
	}

	if strings.TrimSpace(f.FormatFilter) != "" {
		for _, part := range strings.Split(f.FormatFilter, ",") {
			p := strings.TrimSpace(part)
			if p == "" {
				continue
			}
			fmtVal, ok := domain.ParseFormat(p)
			if !ok {
				return domain.FilterQuery{}, fmt.Errorf("unknown log format %q", p)
			}
			if !q.HasFormat(fmtVal) {
				q.Formats = append(q.Formats, fmtVal)
			}
		}
	}

	for _, src := range f.Sources {
		q.AddSource(src)
	}

	if strings.TrimSpace(f.Since) != "" {
		t, err := parseTimeFlag(f.Since)
		if err != nil {
			return domain.FilterQuery{}, fmt.Errorf("parse --since: %w", err)
		}
		q.Since = &t
	}

	if strings.TrimSpace(f.Until) != "" {
		t, err := parseTimeFlag(f.Until)
		if err != nil {
			return domain.FilterQuery{}, fmt.Errorf("parse --until: %w", err)
		}
		q.Until = &t
	}

	return q, nil
}

func parseTimeFlag(raw string) (time.Time, error) {
	s := strings.TrimSpace(raw)
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid timestamp %q (expected RFC3339, YYYY-MM-DD HH:MM:SS, or YYYY-MM-DD)", raw)
}

func splitFields(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var out []string
	for _, part := range strings.Split(raw, ",") {
		p := strings.TrimSpace(part)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func loadFromArgs(cmd *cobra.Command, deps Dependencies, args []string, opts domain.LoadOptions) (usecase.LoadResult, error) {
	ctx := cmd.Context()
	if len(args) == 1 && args[0] == "-" {
		return deps.LoadUC.LoadStdin(ctx, cmd.InOrStdin())
	}
	if len(args) == 0 {
		if hasPipedStdin(cmd.InOrStdin()) {
			return deps.LoadUC.LoadStdin(ctx, cmd.InOrStdin())
		}
		return usecase.LoadResult{}, fmt.Errorf("no input paths provided (pass file/directory paths or '-' for stdin)")
	}
	return deps.LoadUC.LoadPaths(ctx, args, opts)
}

func hasPipedStdin(r io.Reader) bool {
	if r == nil {
		return false
	}
	f, ok := r.(*os.File)
	if !ok {
		return true
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) == 0
}

func printWarnings(w io.Writer, warnings []domain.LoadWarning) {
	for _, warn := range warnings {
		fmt.Fprintf(w, "warning: %s: %v\n", warn.Source, warn.Err)
	}
}
