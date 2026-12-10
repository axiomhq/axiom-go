package axiom

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// Correlation is a live correlation returned by the Axiom API.
type Correlation struct {
	// Name is the display name of the correlation.
	Name string `json:"name"`
	// Slug uniquely identifies the correlation in the organization.
	Slug string `json:"slug"`
	// CreatedAt is when the correlation was created.
	CreatedAt time.Time `json:"createdAt"`
	// UpdatedAt is when the correlation was last replaced.
	UpdatedAt time.Time `json:"updatedAt"`
	// LogsDataset is the logs dataset, omitted when unset.
	LogsDataset string `json:"logsDataset,omitempty"`
	// TracesDataset is the traces dataset, omitted when unset.
	TracesDataset string `json:"tracesDataset,omitempty"`
	// MetricsDataset is the metrics dataset, omitted when unset.
	MetricsDataset string `json:"metricsDataset,omitempty"`
}

// CorrelationInput is the body of a create or replace request.
//
// Name and slug are required. At least one dataset is required. A dataset kind
// left out of an update is removed. A different slug renames the correlation.
type CorrelationInput struct {
	Name           string `json:"name"`
	Slug           string `json:"slug"`
	LogsDataset    string `json:"logsDataset,omitempty"`
	TracesDataset  string `json:"tracesDataset,omitempty"`
	MetricsDataset string `json:"metricsDataset,omitempty"`
}

// CorrelationsService handles communication with the correlation operations of
// the Axiom API.
//
// Axiom API Reference: /v2/correlations
type CorrelationsService service

// List the organization's live correlations, sorted by name.
func (s *CorrelationsService) List(ctx context.Context) ([]*Correlation, error) {
	ctx, span := s.client.trace(ctx, "Correlations.List")
	defer span.End()

	var res []*Correlation
	if err := s.client.Call(ctx, http.MethodGet, s.basePath, nil, &res); err != nil {
		return nil, spanError(span, err)
	}

	return res, nil
}

// Get the live correlation with the given slug.
func (s *CorrelationsService) Get(ctx context.Context, slug string) (*Correlation, error) {
	ctx, span := s.client.trace(ctx, "Correlations.Get", trace.WithAttributes(
		attribute.String("axiom.correlation_slug", slug),
	))
	defer span.End()

	path, err := url.JoinPath(s.basePath, slug)
	if err != nil {
		return nil, spanError(span, err)
	}

	var res Correlation
	if err := s.client.Call(ctx, http.MethodGet, path, nil, &res); err != nil {
		return nil, spanError(span, err)
	}

	return &res, nil
}

// Create a correlation.
func (s *CorrelationsService) Create(ctx context.Context, input *CorrelationInput) (*Correlation, error) {
	ctx, span := s.client.trace(ctx, "Correlations.Create", trace.WithAttributes(
		attribute.String("axiom.correlation_slug", input.Slug),
	))
	defer span.End()

	var res Correlation
	if err := s.client.Call(ctx, http.MethodPost, s.basePath, input, &res); err != nil {
		return nil, spanError(span, err)
	}

	return &res, nil
}

// Update replaces the live correlation identified by slug.
//
// slug is the correlation's current slug. The slug in input is the slug after
// the update, which renames the correlation when it differs.
func (s *CorrelationsService) Update(ctx context.Context, slug string, input *CorrelationInput) (*Correlation, error) {
	ctx, span := s.client.trace(ctx, "Correlations.Update", trace.WithAttributes(
		attribute.String("axiom.correlation_slug", slug),
	))
	defer span.End()

	path, err := url.JoinPath(s.basePath, slug)
	if err != nil {
		return nil, spanError(span, err)
	}

	var res Correlation
	if err := s.client.Call(ctx, http.MethodPut, path, input, &res); err != nil {
		return nil, spanError(span, err)
	}

	return &res, nil
}

// Delete soft-deletes the live correlation with the given slug.
func (s *CorrelationsService) Delete(ctx context.Context, slug string) error {
	ctx, span := s.client.trace(ctx, "Correlations.Delete", trace.WithAttributes(
		attribute.String("axiom.correlation_slug", slug),
	))
	defer span.End()

	path, err := url.JoinPath(s.basePath, slug)
	if err != nil {
		return spanError(span, err)
	}

	if err := s.client.Call(ctx, http.MethodDelete, path, nil, nil); err != nil {
		return spanError(span, err)
	}

	return nil
}
