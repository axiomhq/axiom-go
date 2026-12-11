package axiom

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// SLIKind is how an SLI records its value.
type SLIKind string

// All available [SLIKind]s.
const (
	// SLIKindEvent records good and total counts.
	SLIKindEvent SLIKind = "event"
	// SLIKindTime records one value per run and judges it against the
	// condition.
	SLIKindTime SLIKind = "time"
)

// SLIOperator compares the value of a time-based SLI to its threshold.
type SLIOperator string

// All available [SLIOperator]s.
const (
	SLIOperatorLess           SLIOperator = "<"
	SLIOperatorLessOrEqual    SLIOperator = "<="
	SLIOperatorGreater        SLIOperator = ">"
	SLIOperatorGreaterOrEqual SLIOperator = ">="
)

// SLIQueryType is the language of an SLI query.
type SLIQueryType string

// All available [SLIQueryType]s.
const (
	SLIQueryTypeAPL SLIQueryType = "apl"
	SLIQueryTypeMPL SLIQueryType = "mpl"
)

// SLOAlertType is the condition an SLO alert fires on.
type SLOAlertType string

// All available [SLOAlertType]s.
const (
	// SLOAlertBudgetRate fires when BudgetPercent of the error budget is
	// used within WindowMinutes.
	SLOAlertBudgetRate SLOAlertType = "budget_rate"
	// SLOAlertBurnRate fires when the error rate over WindowMinutes is at
	// least BurnRate times what the target allows.
	SLOAlertBurnRate SLOAlertType = "burn_rate"
	// SLOAlertSLOFailing fires when the error budget of the SLO window is
	// used up, or, with WindowMinutes, when it would be if the last
	// WindowMinutes repeat.
	SLOAlertSLOFailing SLOAlertType = "slo_failing"
	// SLOAlertStoppedReporting fires when nothing usable was recorded for
	// WindowMinutes.
	SLOAlertStoppedReporting SLOAlertType = "stopped_reporting"
	// SLOAlertNewGroup fires when a group records its first result. It needs
	// an SLI that groups by one column.
	SLOAlertNewGroup SLOAlertType = "new_group"
)

// SLIQuery is a named query an SLI records.
type SLIQuery struct {
	// Name is stored as query_name on every recorded row. An SLI is one
	// query named "sli", or two named "good" and "total".
	Name string `json:"name"`
	// Query is the APL or MPL query text.
	Query string `json:"query,omitempty"`
	// QueryType is the language of the query. It is detected from the query
	// text when empty.
	QueryType SLIQueryType `json:"queryType,omitempty"`
}

// SLICondition defines when the value of a time-based SLI is good.
type SLICondition struct {
	// Operator compares the value to the threshold.
	Operator SLIOperator `json:"operator"`
	// Threshold is the value the SLI is compared against.
	Threshold float64 `json:"threshold"`
}

// SLI is the service level indicator an SLO records. Each run reads one
// interval of data and stores one row per query.
type SLI struct {
	// Kind defaults to [SLIKindEvent] on create, and to the current kind on
	// update. It cannot be changed once the SLO exists.
	Kind SLIKind `json:"kind,omitempty"`
	// Condition judges the value of a [SLIKindTime] SLI.
	Condition *SLICondition `json:"condition,omitempty"`
	// Queries holds one or two queries.
	Queries []SLIQuery `json:"queries"`
}

// SLOAlert is a condition on an SLO that notifies when it holds. A monitor
// owned by the SLO evaluates it.
type SLOAlert struct {
	// ID is the ID of the alert's monitor. Set it on update to keep the
	// monitor, and leave it empty to create a new alert.
	ID string `json:"id,omitempty"`
	// Type cannot be changed once the alert exists.
	Type SLOAlertType `json:"type"`
	// BudgetPercent is the percent of the error budget a budget rate alert
	// fires at.
	BudgetPercent float64 `json:"budgetPercent,omitempty"`
	// BurnRate is the multiple of the allowed error rate a burn rate alert
	// fires at.
	BurnRate float64 `json:"burnRate,omitempty"`
	// WindowMinutes is the time the alert measures over.
	WindowMinutes int64 `json:"windowMinutes,omitempty"`
	// IntervalMinutes is how often the alert's monitor runs.
	IntervalMinutes int64 `json:"intervalMinutes"`
	// NotifierIDs are the notifiers of the alert's monitor.
	NotifierIDs []string `json:"notifierIds"`

	// The remaining fields are the optional settings of the alert's monitor.
	// A nil field is the default on create and keeps the current value on
	// update. Reading an SLO leaves Name, Description and Disabled nil while
	// the SLO generates them.

	// Name of the monitor. Generated from the SLO name and the alert when
	// nil.
	Name *string `json:"name,omitempty"`
	// Description of the monitor. Generated when nil.
	Description *string `json:"description,omitempty"`
	// Disabled pauses the alert. An alert of a disabled SLO is paused
	// whatever this says.
	Disabled *bool `json:"disabled,omitempty"`
	// AlertOnNoData fires the alert when the SLO recorded no data in the
	// checked time.
	AlertOnNoData *bool `json:"alertOnNoData,omitempty"`
	// Resolvable lets a person resolve the alert by hand.
	Resolvable *bool `json:"resolvable,omitempty"`
	// NotifyEveryRun notifies on every run while the condition holds, instead
	// of only when the state changes.
	NotifyEveryRun *bool `json:"notifyEveryRun,omitempty"`
	// SkipResolved skips the notification that the alert resolved.
	SkipResolved *bool `json:"skipResolved,omitempty"`
	// CreateAnnotations creates annotations when the alert fires and
	// resolves.
	CreateAnnotations *bool `json:"createAnnotations,omitempty"`
	// TriggerFromNRuns is the number of latest runs the alert looks at to
	// decide to fire, at least 1. It defaults to 1.
	TriggerFromNRuns *int64 `json:"triggerFromNRuns,omitempty"`
	// TriggerAfterNPositiveResults is the number of those runs in which the
	// condition must hold for the alert to fire, at least 1 and at most
	// TriggerFromNRuns. It defaults to 1.
	TriggerAfterNPositiveResults *int64 `json:"triggerAfterNPositiveResults,omitempty"`
	// SecondDelay is the seconds to wait after the end of the interval before
	// the alert runs, to allow for ingestion delay.
	SecondDelay *int64 `json:"secondDelay,omitempty"`
	// IncludeChart attaches a query chart to notifications.
	IncludeChart *bool `json:"includeChart,omitempty"`
	// MessageTitleTemplate is a Go template that replaces the title of
	// notifications. An empty value keeps the default title.
	MessageTitleTemplate *string `json:"messageTitleTemplate,omitempty"`
	// MessageBodyTemplate is a Go template, in Markdown, that replaces the
	// body of notifications. An empty value keeps the default body.
	MessageBodyTemplate *string `json:"messageBodyTemplate,omitempty"`
	// Metadata is static key-value pairs that notifications carry, up to 20.
	// A nil map is unset and an empty, non-nil map removes the pairs.
	Metadata map[string]string `json:"metadata"`
	// DisabledUntil snoozes the alert until then. It is not returned once it
	// has passed.
	DisabledUntil *time.Time `json:"disabledUntil,omitempty"`
	// LabelIDs are the labels of the alert's monitor. A nil slice is unset
	// and an empty, non-nil slice removes the labels.
	LabelIDs []string `json:"labelIds"`
}

// SLORuleVersion is a recording rule that recorded the SLI of an SLO.
type SLORuleVersion struct {
	// From is when the rule started to record.
	From time.Time `json:"from"`
	// RuleID is the ID of the recording rule.
	RuleID string `json:"ruleId"`
}

// SLO is a service level objective.
type SLO struct {
	// Name of the SLO.
	Name string `json:"name"`
	// Description of the SLO.
	Description string `json:"description,omitempty"`
	// SLI is the indicator the SLO records.
	SLI SLI `json:"sli"`
	// Target is the share of good events the SLO must keep over its window,
	// in percent. It defaults to 99.9.
	Target float64 `json:"target,omitempty"`
	// WindowDays is the length of the rolling window, from 1 to 90. It
	// defaults to 30.
	WindowDays int64 `json:"windowDays,omitempty"`
	// IntervalMinutes is how often the SLI is recorded.
	IntervalMinutes int64 `json:"intervalMinutes"`
	// SecondDelay is the seconds to wait after the end of the interval before
	// recording.
	SecondDelay int64 `json:"secondDelay,omitempty"`
	// BackfillDays is the days of history, up to 30, to record when the SLO is
	// created or an update changes the queries or the interval. It is not
	// returned.
	BackfillDays *int64 `json:"backfillDays,omitempty"`
	// Disabled pauses recording.
	Disabled bool `json:"disabled,omitempty"`
	// Alerts of the SLO, up to 20. On update the list replaces the alerts.
	Alerts []SLOAlert `json:"alerts"`
	// LabelIDs are the IDs of the labels assigned to the SLO. An empty,
	// non-nil slice clears them and nil leaves them unchanged.
	LabelIDs []string `json:"labelIds"`

	// ID is the unique ID of the SLO. Read-only.
	ID string `json:"id,omitempty"`
	// CreatedAt is when the SLO was created. Read-only.
	CreatedAt time.Time `json:"createdAt,omitzero"`
	// CreatedBy is the ID of the creator. Read-only.
	CreatedBy string `json:"createdBy,omitempty"`
	// UpdatedAt is when the SLO was last updated. Read-only.
	UpdatedAt time.Time `json:"updatedAt,omitzero"`
	// Datasets are the datasets the SLI reads. Read-only.
	Datasets []string `json:"datasets,omitempty"`
	// LabelNames are the names of the assigned labels. Read-only.
	LabelNames []string `json:"labelNames,omitempty"`
	// LastCheckTime is when the SLI was last recorded. Read-only.
	LastCheckTime time.Time `json:"lastCheckTime,omitzero"`
	// LastError is the error of the last run. Read-only.
	LastError string `json:"lastError,omitempty"`
	// RuleID is the recording rule that records the SLI. Read-only.
	RuleID string `json:"ruleId,omitempty"`
	// RuleVersions are the rules that recorded the SLI, oldest first.
	// Read-only.
	RuleVersions []SLORuleVersion `json:"ruleVersions,omitempty"`
	// SlosDataset is the dataset the SLI rows are recorded into. Read-only.
	SlosDataset string `json:"slosDataset,omitempty"`
}

// SLOListOptions filters [SLOsService.List]. The zero value lists all SLOs.
type SLOListOptions struct {
	// Labels filters by label names.
	Labels []string
	// LabelIDs returns SLOs assigned every given label ID.
	LabelIDs []string
	// MatchAllLabels requires every name in Labels on the same SLO. By
	// default one match is enough.
	MatchAllLabels bool
}

func (o SLOListOptions) query() string {
	v := url.Values{}
	for _, l := range o.Labels {
		v.Add("label", l)
	}
	if len(o.Labels) > 0 && o.MatchAllLabels {
		v.Set("labelMatch", "all")
	}
	if len(o.LabelIDs) > 0 {
		v.Set("labelIds", strings.Join(o.LabelIDs, ","))
	}
	return v.Encode()
}

// SLOsService bridges the Axiom SLO API. The API is in preview.
//
// Axiom API Reference: /v2/slos
type SLOsService service

// List SLOs, sorted by name.
func (s *SLOsService) List(ctx context.Context, opts SLOListOptions) ([]*SLO, error) {
	ctx, span := s.client.trace(ctx, "SLOs.List")
	defer span.End()

	path := s.basePath
	if q := opts.query(); q != "" {
		path += "?" + q
	}

	var res []*SLO
	if err := s.client.Call(ctx, http.MethodGet, path, nil, &res); err != nil {
		return nil, spanError(span, err)
	}

	return res, nil
}

// Get an SLO by id.
func (s *SLOsService) Get(ctx context.Context, id string) (*SLO, error) {
	ctx, span := s.client.trace(ctx, "SLOs.Get", trace.WithAttributes(
		attribute.String("axiom.slo_id", id),
	))
	defer span.End()

	path, err := url.JoinPath(s.basePath, id)
	if err != nil {
		return nil, spanError(span, err)
	}

	var res SLO
	if err := s.client.Call(ctx, http.MethodGet, path, nil, &res); err != nil {
		return nil, spanError(span, err)
	}

	return &res, nil
}

// Create an SLO and start recording its SLI.
func (s *SLOsService) Create(ctx context.Context, req SLO) (*SLO, error) {
	ctx, span := s.client.trace(ctx, "SLOs.Create", trace.WithAttributes(
		attribute.String("axiom.param.name", req.Name),
	))
	defer span.End()

	var res SLO
	if err := s.client.Call(ctx, http.MethodPost, s.basePath, req, &res); err != nil {
		return nil, spanError(span, err)
	}

	return &res, nil
}

// Update replaces the configuration of the SLO identified by the given id, so
// omitted fields reset to their defaults.
func (s *SLOsService) Update(ctx context.Context, id string, req SLO) (*SLO, error) {
	ctx, span := s.client.trace(ctx, "SLOs.Update", trace.WithAttributes(
		attribute.String("axiom.slo_id", id),
	))
	defer span.End()

	path, err := url.JoinPath(s.basePath, id)
	if err != nil {
		return nil, spanError(span, err)
	}

	var res SLO
	if err := s.client.Call(ctx, http.MethodPut, path, req, &res); err != nil {
		return nil, spanError(span, err)
	}

	return &res, nil
}

// Delete the SLO identified by the given id and stop its recording rule. The
// rows it recorded stay.
func (s *SLOsService) Delete(ctx context.Context, id string) error {
	ctx, span := s.client.trace(ctx, "SLOs.Delete", trace.WithAttributes(
		attribute.String("axiom.slo_id", id),
	))
	defer span.End()

	path, err := url.JoinPath(s.basePath, id)
	if err != nil {
		return spanError(span, err)
	}

	if err := s.client.Call(ctx, http.MethodDelete, path, nil, nil); err != nil {
		return spanError(span, err)
	}

	return nil
}
