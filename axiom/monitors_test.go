package axiom

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMonitorsService_List(t *testing.T) {
	exp := []*Monitor{
		{
			AlertOnNoData: false,
			APLQuery:      "['dataset'] | summarize count() by bin_auto(_time)",
			Description:   "test",
			DisabledUntil: parseTimeOrPanic("2024-03-12T18:43:37Z"),
			ID:            "test",
			Interval:      0,
			Name:          "test",
			NotifierIDs:   nil,
			Operator:      Above,
			Range:         time.Minute,
			Threshold:     1,
			Thresholds:    []MonitorThreshold{{Value: 1}},
		},
	}
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `[{
			"alertOnNoData": false,
			"aplQuery": "['dataset'] | summarize count() by bin_auto(_time)",
			"description": "test",
			"disabledUntil": "2024-03-12T18:43:37Z",
			"id": "test",
			"intervalMinutes": 0,
			"name": "test",
			"notifierIDs": null,
			"operator": "Above",
			"rangeMinutes": 1,
			"threshold": 1,
			"thresholds": [{"value": 1}]
		}]`)
		assert.NoError(t, err)
	}
	client := setup(t, "GET /v2/monitors", hf)

	res, err := client.Monitors.List(t.Context())
	require.NoError(t, err)

	assert.Equal(t, exp, res)
}

func TestMonitorsService_Get(t *testing.T) {
	exp := &Monitor{
		AlertOnNoData: false,
		MPLQuery:      "`dataset`:`my-metric` | align to 5s using avg",
		Description:   "test",
		DisabledUntil: time.Time{},
		ID:            "testID",
		Interval:      0,
		Name:          "test",
		NotifierIDs:   nil,
		Operator:      Above,
		Range:         time.Minute,
		Threshold:     95,
		Thresholds: []MonitorThreshold{
			{Name: "Heads up", Severity: MonitorSeverityWarning, Value: 80, Recovery: new(75.0)},
			{Name: "Page on-call", Severity: MonitorSeverityCritical, Value: 95},
		},
		Type: MonitorTypeThreshold,
	}
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)

		w.Header().Set("Content-Type", mediaTypeJSON)
		mplQuery := "`dataset`:`my-metric` | align to 5s using avg"
		_, err := fmt.Fprintf(w, `{
			"alertOnNoData": false,
			"mplQuery": %q,
			"description": "test",
			"id": "testID",
			"intervalMinutes": 0,
			"name": "test",
			"notifierIDs": null,
			"operator": "Above",
			"rangeMinutes": 1,
			"threshold": 95,
			"thresholds": [
				{"name": "Heads up", "severity": "warning", "value": 80, "recovery": 75},
				{"name": "Page on-call", "severity": "critical", "value": 95}
			],
			"type": "Threshold"
		}`, mplQuery)
		assert.NoError(t, err)
	}
	client := setup(t, "GET /v2/monitors/testID", hf)

	res, err := client.Monitors.Get(t.Context(), "testID")
	require.NoError(t, err)

	assert.Equal(t, exp, res)
}

func TestMonitor_MarshalUnmarshalJSON(t *testing.T) {
	exp := Monitor{
		APLQuery:     "['dataset'] | summarize count() by bin_auto(_time)",
		MPLQuery:     "`dataset`:`my-metric` | align to 5s using avg",
		Interval:     2 * time.Minute,
		Range:        3 * time.Minute,
		Delay:        10 * time.Second,
		Threshold:    1,
		IncludeChart: true,
		Type:         MonitorTypeNewValues,
		TrackedValue: "host",
		LookbackDays: 14,
		BackfillDays: 7,
	}

	b, err := json.Marshal(exp)
	require.NoError(t, err)

	var gotPayload map[string]any
	err = json.Unmarshal(b, &gotPayload)
	require.NoError(t, err)

	assert.Equal(t, exp.APLQuery, gotPayload["aplQuery"])
	assert.Equal(t, exp.MPLQuery, gotPayload["mplQuery"])
	assert.Equal(t, float64(2), gotPayload["intervalMinutes"])
	assert.Equal(t, float64(3), gotPayload["rangeMinutes"])
	assert.Equal(t, float64(10), gotPayload["secondDelay"])
	assert.Equal(t, true, gotPayload["includeChart"])
	assert.Equal(t, "NewValues", gotPayload["type"])
	assert.Equal(t, "host", gotPayload["trackedValue"])
	assert.Equal(t, float64(14), gotPayload["lookbackDays"])
	assert.Equal(t, float64(7), gotPayload["backfillDays"])
	assert.NotContains(t, gotPayload, "thresholds")

	var got Monitor
	err = json.Unmarshal(b, &got)
	require.NoError(t, err)

	assert.Equal(t, exp.APLQuery, got.APLQuery)
	assert.Equal(t, exp.MPLQuery, got.MPLQuery)
	assert.Equal(t, exp.Interval, got.Interval)
	assert.Equal(t, exp.Range, got.Range)
	assert.Equal(t, exp.Delay, got.Delay)
	assert.True(t, got.IncludeChart)
	assert.Equal(t, MonitorTypeNewValues, got.Type)
	assert.Equal(t, exp.TrackedValue, got.TrackedValue)
	assert.Equal(t, exp.LookbackDays, got.LookbackDays)
	assert.Equal(t, exp.BackfillDays, got.BackfillDays)

	// includeChart and the new values fields are omitted when unset, like the API.
	b, err = json.Marshal(Monitor{})
	require.NoError(t, err)
	assert.NotContains(t, string(b), "includeChart")
	assert.NotContains(t, string(b), "trackedValue")
	assert.NotContains(t, string(b), "lookbackDays")
	assert.NotContains(t, string(b), "backfillDays")
}

func TestMonitorThreshold_MarshalUnmarshalJSON(t *testing.T) {
	// The unnamed level of a monitor without levels sends only its value.
	b, err := json.Marshal([]MonitorThreshold{{Value: 1}})
	require.NoError(t, err)
	assert.JSONEq(t, `[{"value":1}]`, string(b))

	// Unknown and empty severities decode instead of failing the whole monitor.
	var got []MonitorThreshold
	err = json.Unmarshal([]byte(`[
		{"name": "Heads up", "severity": "fatal", "value": 80},
		{"name": "Page on-call", "severity": "", "value": 95}
	]`), &got)
	require.NoError(t, err)
	assert.Equal(t, []MonitorThreshold{
		{Name: "Heads up", Severity: "fatal", Value: 80},
		{Name: "Page on-call", Value: 95},
	}, got)

	// Notifiers are sent only on the levels that set them, under the key the
	// server expects, and round trip.
	levels := []MonitorThreshold{
		{Name: "Heads up", Severity: MonitorSeverityWarning, Value: 80},
		{Name: "Page on-call", Severity: MonitorSeverityCritical, Value: 95, NotifierIDs: []string{"pager", "slack"}},
	}
	b, err = json.Marshal(levels)
	require.NoError(t, err)
	assert.JSONEq(t, `[
		{"name": "Heads up", "severity": "warning", "value": 80},
		{"name": "Page on-call", "severity": "critical", "value": 95, "notifierIds": ["pager", "slack"]}
	]`, string(b))

	got = nil
	require.NoError(t, json.Unmarshal(b, &got))
	assert.Equal(t, levels, got)
}

func TestValidateMonitorQueries(t *testing.T) {
	t.Run("aplQuery only", func(t *testing.T) {
		err := validateMonitorQueries(Monitor{
			APLQuery: "['dataset'] | summarize count() by bin_auto(_time)",
		})
		require.NoError(t, err)
	})

	t.Run("mplQuery only", func(t *testing.T) {
		err := validateMonitorQueries(Monitor{
			MPLQuery: "`dataset`:`my-metric` | align to 5s using avg",
		})
		require.NoError(t, err)
	})

	t.Run("neither query", func(t *testing.T) {
		err := validateMonitorQueries(Monitor{})
		require.EqualError(t, err, "one of aplQuery or mplQuery is required")
	})

	t.Run("both queries", func(t *testing.T) {
		err := validateMonitorQueries(Monitor{
			APLQuery: "['dataset'] | summarize count() by bin_auto(_time)",
			MPLQuery: "`dataset`:`my-metric` | align to 5s using avg",
		})
		require.EqualError(t, err, "aplQuery and mplQuery are mutually exclusive, provide only one")
	})
}

func TestMonitorsService_Create(t *testing.T) {
	thresholds := []MonitorThreshold{
		{Name: "Heads up", Severity: MonitorSeverityWarning, Value: 80, Recovery: new(75.0)},
		{Name: "Page on-call", Severity: MonitorSeverityCritical, Value: 95},
	}
	exp := &Monitor{
		AlertOnNoData: false,
		APLQuery:      "['dataset'] | summarize count() by bin_auto(_time)",
		Description:   "test",
		DisabledUntil: time.Time{},
		ID:            "testID",
		Interval:      0,
		Name:          "test",
		NotifierIDs:   nil,
		Operator:      Above,
		Range:         time.Minute,
		Threshold:     95,
		Thresholds:    thresholds,
	}
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, mediaTypeJSON, r.Header.Get("Content-Type"))

		var body struct {
			Thresholds json.RawMessage `json:"thresholds"`
		}
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.JSONEq(t, `[
				{"name": "Heads up", "severity": "warning", "value": 80, "recovery": 75},
				{"name": "Page on-call", "severity": "critical", "value": 95}
			]`, string(body.Thresholds))

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `{
			"alertOnNoData": false,
			"aplQuery": "['dataset'] | summarize count() by bin_auto(_time)",
			"description": "test",
			"id": "testID",
			"intervalMinutes": 0,
			"name": "test",
			"notifierIDs": null,
			"operator": "Above",
			"rangeMinutes": 1,
			"threshold": 95,
			"thresholds": [
				{"name": "Heads up", "severity": "warning", "value": 80, "recovery": 75},
				{"name": "Page on-call", "severity": "critical", "value": 95}
			]
		}`)
		assert.NoError(t, err)
	}
	client := setup(t, "POST /v2/monitors", hf)

	res, err := client.Monitors.Create(t.Context(), MonitorCreateRequest{Monitor{
		AlertOnNoData: false,
		APLQuery:      "['dataset'] | summarize count() by bin_auto(_time)",
		Description:   "test",
		DisabledUntil: time.Time{},
		ID:            "testID",
		Interval:      0,
		Name:          "test",
		NotifierIDs:   nil,
		Operator:      Above,
		Range:         time.Minute,
		Thresholds:    thresholds,
	}})
	require.NoError(t, err)

	assert.Equal(t, exp, res)
}

func TestMonitorsService_Update(t *testing.T) {
	exp := &Monitor{
		AlertOnNoData:                false,
		APLQuery:                     "['dataset'] | summarize count() by bin_auto(_time)",
		Description:                  "test",
		DisabledUntil:                parseTimeOrPanic("2024-05-12T18:43:37Z"),
		ID:                           "testID",
		Interval:                     0,
		Name:                         "newTest",
		NotifierIDs:                  nil,
		Operator:                     Above,
		Range:                        time.Minute,
		Threshold:                    90,
		Thresholds:                   []MonitorThreshold{{Name: "Page on-call", Severity: MonitorSeverityCritical, Value: 90, Recovery: new(85.0)}},
		Delay:                        time.Second * 10,
		NotifyEveryRun:               true,
		SkipResolved:                 false,
		IncludeChart:                 true,
		CreateAnnotations:            true,
		MessageTemplate:              &MonitorMessageTemplate{Title: "{{.Name}}", Body: "**{{.Value}}**"},
		Metadata:                     map[string]string{"team": "atlas"},
		LabelIDs:                     []string{"lbl1"},
		LabelNames:                   []string{"prod"},
		SLOID:                        "slo1",
		CreatedByAgent:               true,
		TriggerFromNRuns:             5,
		TriggerAfterNPositiveResults: 3,
		Type:                         MonitorTypeThreshold,
		Tolerance:                    4,
		CompareDays:                  8,
	}
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Equal(t, mediaTypeJSON, r.Header.Get("Content-Type"))

		var body map[string]json.RawMessage
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.JSONEq(t, `[{"name": "Page on-call", "severity": "critical", "value": 90, "recovery": 85}]`, string(body["thresholds"]))
		assert.JSONEq(t, `{"team": "atlas"}`, string(body["metadata"]))
		assert.JSONEq(t, `true`, string(body["createAnnotations"]))
		assert.JSONEq(t, `{"title": "{{.Name}}", "body": "**{{.Value}}**"}`, string(body["messageTemplate"]))
		assert.JSONEq(t, `["lbl1"]`, string(body["labelIds"]))

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `{
			"alertOnNoData": false,
			"aplQuery": "['dataset'] | summarize count() by bin_auto(_time)",
			"description": "test",
			"disabledUntil": "2024-05-12T18:43:37Z",
			"id": "testID",
			"intervalMinutes": 0,
			"name": "newTest",
			"notifierIDs": null,
			"operator": "Above",
			"rangeMinutes": 1,
			"threshold": 90,
			"thresholds": [{"name": "Page on-call", "severity": "critical", "value": 90, "recovery": 85}],
			"secondDelay": 10,
			"notifyEveryRun": true,
			"skipResolved": false,
			"includeChart": true,
			"createAnnotations": true,
			"messageTemplate": {"title": "{{.Name}}", "body": "**{{.Value}}**"},
			"metadata": {"team": "atlas"},
			"labelIds": ["lbl1"],
			"labelNames": ["prod"],
			"sloId": "slo1",
			"createdByAgent": true,
			"triggerFromNRuns": 5,
			"triggerAfterNPositiveResults": 3,
			"type": "Threshold",
			"tolerance": 4,
			"compareDays": 8
		}`)
		assert.NoError(t, err)
	}
	client := setup(t, "PUT /v2/monitors/testID", hf)

	res, err := client.Monitors.Update(t.Context(), "testID", MonitorUpdateRequest{Monitor{
		AlertOnNoData:     false,
		APLQuery:          "['dataset'] | summarize count() by bin_auto(_time)",
		Description:       "test",
		DisabledUntil:     parseTimeOrPanic("2024-05-12T18:43:37Z"),
		ID:                "testID",
		Interval:          0,
		Name:              "newTest",
		NotifierIDs:       nil,
		Operator:          Above,
		Range:             time.Minute,
		Thresholds:        []MonitorThreshold{{Name: "Page on-call", Severity: MonitorSeverityCritical, Value: 90, Recovery: new(85.0)}},
		Delay:             time.Second * 10,
		IncludeChart:      true,
		CreateAnnotations: true,
		MessageTemplate:   &MonitorMessageTemplate{Title: "{{.Name}}", Body: "**{{.Value}}**"},
		Metadata:          map[string]string{"team": "atlas"},
		LabelIDs:          []string{"lbl1"},
	}})
	require.NoError(t, err)

	assert.Equal(t, exp, res)
	assert.Equal(t, time.Second*10, res.Delay)
}

func TestMonitorsService_Update_LegacyLevel(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		var body map[string]json.RawMessage
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.JSONEq(t, `5`, string(body["threshold"]))
		assert.NotContains(t, body, "metadata", "a nil Metadata keeps the stored metadata")
		assert.NotContains(t, body, "labelIds", "a nil LabelIDs keeps the assigned labels")
		assert.NotContains(t, body, "messageTemplate")
		assert.JSONEq(t, `[{"value":1}]`, string(body["thresholds"]))

		// The server takes the new value from threshold, not the echoed level.
		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `{
			"id": "testID",
			"aplQuery": "['dataset'] | summarize count()",
			"operator": "Above",
			"threshold": 5,
			"thresholds": [{"value": 5}]
		}`)
		assert.NoError(t, err)
	}
	client := setup(t, "PUT /v2/monitors/testID", hf)

	// A monitor read back from Get, with only Threshold changed.
	res, err := client.Monitors.Update(t.Context(), "testID", MonitorUpdateRequest{Monitor{
		APLQuery:   "['dataset'] | summarize count()",
		Operator:   Above,
		Threshold:  5,
		Thresholds: []MonitorThreshold{{Value: 1}},
	}})
	require.NoError(t, err)

	assert.Equal(t, float64(5), res.Threshold)
	assert.Equal(t, []MonitorThreshold{{Value: 5}}, res.Thresholds)
}

func TestMonitorsService_Update_RemoveLevels(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Threshold  float64         `json:"threshold"`
			Thresholds json.RawMessage `json:"thresholds"`
			Metadata   json.RawMessage `json:"metadata"`
			LabelIDs   json.RawMessage `json:"labelIds"`
		}
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.Equal(t, float64(7), body.Threshold)
		assert.JSONEq(t, `[]`, string(body.LabelIDs), "an empty LabelIDs removes the labels")
		assert.JSONEq(t, `[]`, string(body.Thresholds))
		assert.JSONEq(t, `{}`, string(body.Metadata), "an empty Metadata removes it")

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `{
			"id": "testID",
			"aplQuery": "['dataset'] | summarize count()",
			"operator": "Above",
			"threshold": 7,
			"thresholds": [{"value": 7}]
		}`)
		assert.NoError(t, err)
	}
	client := setup(t, "PUT /v2/monitors/testID", hf)

	res, err := client.Monitors.Update(t.Context(), "testID", MonitorUpdateRequest{Monitor{
		APLQuery:   "['dataset'] | summarize count()",
		Operator:   Above,
		Threshold:  7,
		Thresholds: []MonitorThreshold{},
		Metadata:   map[string]string{},
		LabelIDs:   []string{},
	}})
	require.NoError(t, err)

	assert.Equal(t, float64(7), res.Threshold)
	assert.Equal(t, []MonitorThreshold{{Value: 7}}, res.Thresholds)
}

func TestMonitorsService_History(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "2024-03-20T15:00:00Z", r.URL.Query().Get("startTime"))
		assert.Equal(t, "2024-03-20T16:00:00.5Z", r.URL.Query().Get("endTime"))
		assert.Equal(t, []string{"notification", "run"}, r.URL.Query()["kind"])

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `[
			{
				"kind": "run",
				"name": "High CPU",
				"checkId": "testID",
				"timestamp": "2024-03-20T15:30:00Z",
				"state": "error",
				"run": {
					"runId": "run1",
					"groupValues": "host=a",
					"matchingValue": 42.5,
					"queryStartTime": "2024-03-20T15:15:00Z",
					"queryEndTime": null,
					"error": "query failed"
				}
			},
			{
				"kind": "notification",
				"name": "Triggered: High CPU",
				"checkId": "testID",
				"timestamp": "2024-03-20T15:20:00Z",
				"state": "open"
			}
		]`)
		assert.NoError(t, err)
	}
	client := setup(t, "GET /v2/monitors/testID/history", hf)

	start := parseTimeOrPanic("2024-03-20T15:00:00Z")
	end := parseTimeOrPanic("2024-03-20T16:00:00.5Z")
	res, err := client.Monitors.History(t.Context(), "testID", start, end, MonitorHistoryKindNotification, MonitorHistoryKindRun)
	require.NoError(t, err)

	queryStart := parseTimeOrPanic("2024-03-20T15:15:00Z")
	assert.Equal(t, []*MonitorHistoryItem{
		{
			Kind:      MonitorHistoryKindRun,
			Name:      "High CPU",
			MonitorID: "testID",
			Timestamp: parseTimeOrPanic("2024-03-20T15:30:00Z"),
			State:     "error",
			Run: &MonitorRun{
				ID:             "run1",
				GroupValues:    "host=a",
				MatchingValue:  42.5,
				QueryStartTime: &queryStart,
				Error:          "query failed",
			},
		},
		{
			Kind:      MonitorHistoryKindNotification,
			Name:      "Triggered: High CPU",
			MonitorID: "testID",
			Timestamp: parseTimeOrPanic("2024-03-20T15:20:00Z"),
			State:     "open",
		},
	}, res)
}

func TestMonitorsService_History_DefaultKind(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.NotContains(t, r.URL.Query(), "kind", "the server defaults to notifications")

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `[]`)
		assert.NoError(t, err)
	}
	client := setup(t, "GET /v2/monitors/testID/history", hf)

	now := time.Now()
	res, err := client.Monitors.History(t.Context(), "testID", now.Add(-time.Hour), now)
	require.NoError(t, err)
	assert.Empty(t, res)
}

func TestMonitorsService_Delete(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)

		w.WriteHeader(http.StatusNoContent)
	}

	client := setup(t, "DELETE /v2/monitors/testID", hf)

	err := client.Monitors.Delete(t.Context(), "testID")
	require.NoError(t, err)
}
