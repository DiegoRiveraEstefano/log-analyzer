package domain

import "time"

// ValueFrequency represents the count and share of a single field value.
type ValueFrequency struct {
	Value      string  `json:"value"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

// FieldFrequency summarizes cardinality, coverage, and top values for one field.
type FieldFrequency struct {
	Field        string           `json:"field"`
	TotalPresent int              `json:"total_present"`
	Coverage     float64          `json:"coverage"`
	UniqueValues int              `json:"unique_values"`
	TopValues    []ValueFrequency `json:"top_values"`
}

// TimelineBucket represents log volume within a single time window.
type TimelineBucket struct {
	Label string    `json:"label"`
	Start time.Time `json:"start"`
	Count int       `json:"count"`
}

// FrequencyOptions configures frequency analysis output.
type FrequencyOptions struct {
	TopN  int
	Field string
}

// FrequencyReport contains frequency breakdowns across metadata and parsed fields.
type FrequencyReport struct {
	TotalEntries    int                       `json:"total_entries"`
	FilteredEntries int                       `json:"filtered_entries"`
	ByLevel         []ValueFrequency          `json:"by_level"`
	ByFormat        []ValueFrequency          `json:"by_format"`
	BySource        []ValueFrequency          `json:"by_source"`
	FieldNames      []string                  `json:"field_names"`
	ByField         map[string]FieldFrequency `json:"by_field"`
	Timeline        []TimelineBucket          `json:"timeline,omitempty"`
}
