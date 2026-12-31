package usecase

import (
	"sort"
	"strings"
	"time"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

const defaultTopN = 20

// FrequencyUseCase computes value frequency, coverage, cardinality, and timeline histograms.
type FrequencyUseCase struct{}

// NewFrequencyUseCase constructs a FrequencyUseCase.
func NewFrequencyUseCase() *FrequencyUseCase {
	return &FrequencyUseCase{}
}

// Analyze generates a FrequencyReport over filteredEntries while recording total count from allEntries.
func (uc *FrequencyUseCase) Analyze(allEntries, filteredEntries []domain.LogEntry, opts domain.FrequencyOptions) domain.FrequencyReport {
	topN := opts.TopN
	if topN <= 0 {
		topN = defaultTopN
	}

	report := domain.FrequencyReport{
		TotalEntries:    len(allEntries),
		FilteredEntries: len(filteredEntries),
		ByField:         make(map[string]domain.FieldFrequency),
	}

	total := len(filteredEntries)
	if total == 0 {
		return report
	}

	levelCounts := make(map[string]int)
	formatCounts := make(map[string]int)
	sourceCounts := make(map[string]int)
	fieldCounts := make(map[string]map[string]int)
	fieldPresence := make(map[string]int)

	for _, entry := range filteredEntries {
		levelCounts[entry.Level.String()]++
		formatCounts[string(entry.Format)]++
		sourceCounts[entry.Source]++

		for k, v := range entry.FlattenedFields() {
			fieldPresence[k]++
			vc, ok := fieldCounts[k]
			if !ok {
				vc = make(map[string]int)
				fieldCounts[k] = vc
			}
			vc[v]++
		}
	}

	report.ByLevel = rankValues(levelCounts, total, topN)
	report.ByFormat = rankValues(formatCounts, total, topN)
	report.BySource = rankValues(sourceCounts, total, topN)

	if opts.Field != "" {
		report = singleFieldReport(report, opts.Field, fieldCounts, fieldPresence, total, topN)
		report.Timeline = buildTimeline(filteredEntries)
		return report
	}

	names := make([]string, 0, len(fieldCounts))
	for k := range fieldCounts {
		names = append(names, k)
	}
	sort.Strings(names)
	report.FieldNames = names

	for _, name := range names {
		vc := fieldCounts[name]
		present := fieldPresence[name]
		report.ByField[name] = domain.FieldFrequency{
			Field:        name,
			TotalPresent: present,
			Coverage:     pct(present, total),
			UniqueValues: len(vc),
			TopValues:    rankValues(vc, present, topN),
		}
	}

	report.Timeline = buildTimeline(filteredEntries)
	return report
}

func singleFieldReport(
	report domain.FrequencyReport,
	requested string,
	fieldCounts map[string]map[string]int,
	fieldPresence map[string]int,
	total int,
	topN int,
) domain.FrequencyReport {
	lower := strings.ToLower(strings.TrimSpace(requested))
	switch lower {
	case "_level", "level":
		if _, exists := fieldCounts[requested]; !exists {
			report.ByField = map[string]domain.FieldFrequency{
				"_level": {
					Field:        "_level",
					TotalPresent: total,
					Coverage:     100,
					UniqueValues: len(report.ByLevel),
					TopValues:    report.ByLevel,
				},
			}
			report.FieldNames = []string{"_level"}
			report.ByFormat = nil
			report.BySource = nil
			return report
		}
	case "_format", "format":
		if _, exists := fieldCounts[requested]; !exists {
			report.ByField = map[string]domain.FieldFrequency{
				"_format": {
					Field:        "_format",
					TotalPresent: total,
					Coverage:     100,
					UniqueValues: len(report.ByFormat),
					TopValues:    report.ByFormat,
				},
			}
			report.FieldNames = []string{"_format"}
			report.ByLevel = nil
			report.BySource = nil
			return report
		}
	case "_source", "source":
		if _, exists := fieldCounts[requested]; !exists {
			report.ByField = map[string]domain.FieldFrequency{
				"_source": {
					Field:        "_source",
					TotalPresent: total,
					Coverage:     100,
					UniqueValues: len(report.BySource),
					TopValues:    report.BySource,
				},
			}
			report.FieldNames = []string{"_source"}
			report.ByLevel = nil
			report.ByFormat = nil
			return report
		}
	}

	// Find exact or case-insensitive matching field name.
	matchedKey := requested
	vc, ok := fieldCounts[requested]
	if !ok {
		for k, counts := range fieldCounts {
			if strings.EqualFold(k, requested) {
				matchedKey = k
				vc = counts
				ok = true
				break
			}
		}
	}

	report.ByLevel = nil
	report.ByFormat = nil
	report.BySource = nil
	report.FieldNames = nil
	report.ByField = make(map[string]domain.FieldFrequency)

	if ok {
		present := fieldPresence[matchedKey]
		report.FieldNames = []string{matchedKey}
		report.ByField[matchedKey] = domain.FieldFrequency{
			Field:        matchedKey,
			TotalPresent: present,
			Coverage:     pct(present, total),
			UniqueValues: len(vc),
			TopValues:    rankValues(vc, present, topN),
		}
	}
	return report
}

func rankValues(counts map[string]int, denom int, topN int) []domain.ValueFrequency {
	if len(counts) == 0 {
		return nil
	}
	items := make([]domain.ValueFrequency, 0, len(counts))
	for v, c := range counts {
		items = append(items, domain.ValueFrequency{
			Value:      v,
			Count:      c,
			Percentage: pct(c, denom),
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Count != items[j].Count {
			return items[i].Count > items[j].Count
		}
		return items[i].Value < items[j].Value
	})
	if topN > 0 && len(items) > topN {
		items = items[:topN]
	}
	return items
}

func pct(count, total int) float64 {
	if total <= 0 {
		return 0
	}
	return float64(count) * 100.0 / float64(total)
}

func buildTimeline(entries []domain.LogEntry) []domain.TimelineBucket {
	var timestamps []time.Time
	var minT, maxT time.Time
	for _, e := range entries {
		if e.Timestamp == nil {
			continue
		}
		t := e.Timestamp.UTC()
		if len(timestamps) == 0 {
			minT, maxT = t, t
		} else {
			if t.Before(minT) {
				minT = t
			}
			if t.After(maxT) {
				maxT = t
			}
		}
		timestamps = append(timestamps, t)
	}
	if len(timestamps) == 0 {
		return nil
	}

	span := maxT.Sub(minT)
	step, layout := chooseBucketStep(span)
	start := minT.Truncate(step)
	end := maxT.Truncate(step)

	counts := make(map[time.Time]int)
	for _, t := range timestamps {
		b := t.Truncate(step)
		counts[b]++
	}

	var buckets []domain.TimelineBucket
	for cur := start; !cur.After(end) && len(buckets) < 20; cur = cur.Add(step) {
		buckets = append(buckets, domain.TimelineBucket{
			Label: cur.Format(layout),
			Start: cur,
			Count: counts[cur],
		})
	}
	return buckets
}

func chooseBucketStep(span time.Duration) (time.Duration, string) {
	switch {
	case span <= 20*time.Second:
		return time.Second, "15:04:05"
	case span <= 20*time.Minute:
		return time.Minute, "15:04"
	case span <= 20*time.Hour:
		return time.Hour, "01-02 15:00"
	default:
		step := span / 19
		if step < 24*time.Hour {
			return step.Truncate(time.Hour) + time.Hour, "01-02 15:00"
		}
		days := int(span/(24*time.Hour))/19 + 1
		return time.Duration(days) * 24 * time.Hour, "2006-01-02"
	}
}
