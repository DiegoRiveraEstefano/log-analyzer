package exporter

import (
	"fmt"

	"github.com/DiegoRiveraEstefano/log-analyzer/internal/domain"
)

// Registry maps export formats to concrete Exporter implementations.
type Registry struct {
	exporters map[domain.ExportFormat]domain.Exporter
	order     []domain.ExportFormat
}

// NewDefaultRegistry registers all built-in exporters.
func NewDefaultRegistry() *Registry {
	r := &Registry{
		exporters: make(map[domain.ExportFormat]domain.Exporter),
	}
	for _, exp := range []domain.Exporter{
		NewJSONExporter(),
		NewJSONLExporter(),
		NewCSVExporter(),
		NewMarkdownExporter(),
		NewRawExporter(),
		NewTableExporter(),
	} {
		f := exp.Format()
		r.exporters[f] = exp
		r.order = append(r.order, f)
	}
	return r
}

// Get resolves an exporter by format.
func (r *Registry) Get(format domain.ExportFormat) (domain.Exporter, error) {
	exp, ok := r.exporters[format]
	if !ok {
		return nil, fmt.Errorf("no exporter registered for format %q", format)
	}
	return exp, nil
}

// Formats returns all registered export formats in display order.
func (r *Registry) Formats() []domain.ExportFormat {
	out := make([]domain.ExportFormat, len(r.order))
	copy(out, r.order)
	return out
}
