package axiom

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSLOsService_List(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, []string{"prod", "team a"}, r.URL.Query()["label"])
		assert.Equal(t, "all", r.URL.Query().Get("labelMatch"))
		assert.Equal(t, "l1,l2", r.URL.Query().Get("labelIds"))

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `[{"id":"slo1","name":"Checkout","intervalMinutes":5,"target":99.9,"windowDays":30,
			"sli":{"kind":"event","queries":[{"name":"sli","query":"q"}]},
			"alerts":[{"id":"mon1","type":"burn_rate","burnRate":10,"windowMinutes":60,"intervalMinutes":5,"notifierIds":["n1"],"name":"Custom","alertOnNoData":true,"triggerFromNRuns":3,"triggerAfterNPositiveResults":2,"secondDelay":15,"includeChart":true,"messageTitleTemplate":"T","metadata":{"team":"a"},"labelIds":["l9"],"disabledUntil":"2030-01-01T00:00:00Z"}],
			"labelIds":["l1"],"datasets":["logs"],"ruleVersions":[{"from":"2026-01-01T00:00:00Z","ruleId":"r1"}]}]`)
		assert.NoError(t, err)
	}
	client := setup(t, "GET /v2/slos", hf)

	res, err := client.SLOs.List(t.Context(), SLOListOptions{Labels: []string{"prod", "team a"}, LabelIDs: []string{"l1", "l2"}, MatchAllLabels: true})
	require.NoError(t, err)

	require.Len(t, res, 1)
	assert.Equal(t, "slo1", res[0].ID)
	assert.Equal(t, SLIKindEvent, res[0].SLI.Kind)
	name, title, yes, three, two, delay := "Custom", "T", true, int64(3), int64(2), int64(15)
	until := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, []SLOAlert{{
		ID: "mon1", Type: SLOAlertBurnRate, BurnRate: 10, WindowMinutes: 60, IntervalMinutes: 5, NotifierIDs: []string{"n1"},
		Name: &name, AlertOnNoData: &yes, TriggerFromNRuns: &three, TriggerAfterNPositiveResults: &two, SecondDelay: &delay,
		IncludeChart: &yes, MessageTitleTemplate: &title, Metadata: map[string]string{"team": "a"}, LabelIDs: []string{"l9"}, DisabledUntil: &until,
	}}, res[0].Alerts)
	assert.Equal(t, []string{"logs"}, res[0].Datasets)
	require.Len(t, res[0].RuleVersions, 1)
	assert.Equal(t, "r1", res[0].RuleVersions[0].RuleID)
}

func TestSLOsService_Get(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `{"id":"slo1","name":"Latency","intervalMinutes":1,
			"sli":{"kind":"time","condition":{"operator":"<","threshold":800},"queries":[{"name":"sli","query":"q","queryType":"apl"}]},
			"createdAt":"2026-01-01T00:00:00Z"}`)
		assert.NoError(t, err)
	}
	client := setup(t, "GET /v2/slos/slo1", hf)

	res, err := client.SLOs.Get(t.Context(), "slo1")
	require.NoError(t, err)

	assert.Equal(t, SLIKindTime, res.SLI.Kind)
	assert.Equal(t, &SLICondition{Operator: SLIOperatorLess, Threshold: 800}, res.SLI.Condition)
	assert.Equal(t, []SLIQuery{{Name: "sli", Query: "q", QueryType: SLIQueryTypeAPL}}, res.SLI.Queries)
	assert.Equal(t, 2026, res.CreatedAt.Year())
}

func TestSLOsService_CreateUpdateDelete(t *testing.T) {
	backfill := int64(7)
	req := SLO{
		Name:            "Checkout",
		Target:          99.5,
		WindowDays:      14,
		IntervalMinutes: 5,
		BackfillDays:    &backfill,
		LabelIDs:        []string{},
		SLI:             SLI{Queries: []SLIQuery{{Name: "sli", Query: "q"}}},
		Alerts:          []SLOAlert{{Type: SLOAlertNewGroup, IntervalMinutes: 5, NotifyEveryRun: new(true)}},
	}
	check := func(method string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, method, r.Method)
			raw, err := io.ReadAll(r.Body)
			require.NoError(t, err)
			var body map[string]any
			require.NoError(t, json.Unmarshal(raw, &body))
			assert.Equal(t, "Checkout", body["name"])
			assert.EqualValues(t, 7, body["backfillDays"])
			assert.Equal(t, []any{}, body["labelIds"])
			alert := body["alerts"].([]any)[0].(map[string]any)
			assert.Equal(t, true, alert["notifyEveryRun"])
			assert.NotContains(t, alert, "name")
			assert.NotContains(t, alert, "disabled")
			assert.NotContains(t, body, "id")
			assert.NotContains(t, body, "createdAt")

			w.Header().Set("Content-Type", mediaTypeJSON)
			_, err = fmt.Fprint(w, `{"id":"slo1","name":"Checkout"}`)
			assert.NoError(t, err)
		}
	}

	client := setup(t, "POST /v2/slos", check(http.MethodPost))
	res, err := client.SLOs.Create(t.Context(), req)
	require.NoError(t, err)
	assert.Equal(t, "slo1", res.ID)

	client = setup(t, "PUT /v2/slos/slo1", check(http.MethodPut))
	res, err = client.SLOs.Update(t.Context(), "slo1", req)
	require.NoError(t, err)
	assert.Equal(t, "slo1", res.ID)

	client = setup(t, "DELETE /v2/slos/slo1", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		w.WriteHeader(http.StatusNoContent)
	})
	require.NoError(t, client.SLOs.Delete(t.Context(), "slo1"))
}
