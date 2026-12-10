package axiom

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCorrelationsService_List(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Empty(t, r.URL.RawQuery)

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := io.WriteString(w, `[
			{
				"name": "Checkout",
				"slug": "checkout",
				"createdAt": "2026-12-10T10:00:00Z",
				"updatedAt": "2026-12-10T10:00:00Z",
				"logsDataset": "checkout-logs",
				"tracesDataset": "checkout-traces"
			}
		]`)
		assert.NoError(t, err)
	}

	client := setup(t, "GET /v2/correlations", hf)

	res, err := client.Correlations.List(t.Context())
	require.NoError(t, err)
	require.Len(t, res, 1)
	assert.Equal(t, "Checkout", res[0].Name)
	assert.Equal(t, "checkout", res[0].Slug)
	assert.Equal(t, "checkout-logs", res[0].LogsDataset)
	assert.Equal(t, "checkout-traces", res[0].TracesDataset)
	assert.Empty(t, res[0].MetricsDataset)
	assert.True(t, res[0].CreatedAt.Equal(time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)))
}

func TestCorrelationsService_Get(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := io.WriteString(w, `{
			"name": "Checkout",
			"slug": "checkout",
			"createdAt": "2026-12-10T10:00:00Z",
			"updatedAt": "2026-12-10T10:00:00Z",
			"logsDataset": "checkout-logs"
		}`)
		assert.NoError(t, err)
	}

	client := setup(t, "GET /v2/correlations/checkout", hf)

	res, err := client.Correlations.Get(t.Context(), "checkout")
	require.NoError(t, err)
	assert.Equal(t, "Checkout", res.Name)
	assert.Equal(t, "checkout-logs", res.LogsDataset)
	assert.Empty(t, res.TracesDataset)
}

func TestCorrelationsService_Create(t *testing.T) {
	input := &CorrelationInput{
		Name:          "Checkout",
		Slug:          "checkout",
		LogsDataset:   "checkout-logs",
		TracesDataset: "checkout-traces",
	}

	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, mediaTypeJSON, r.Header.Get(headerContentType))

		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		assert.JSONEq(t, `{
			"name": "Checkout",
			"slug": "checkout",
			"logsDataset": "checkout-logs",
			"tracesDataset": "checkout-traces"
		}`, string(body))

		w.Header().Set("Content-Type", mediaTypeJSON)
		w.WriteHeader(http.StatusCreated)
		_, err = io.WriteString(w, `{
			"name": "Checkout",
			"slug": "checkout",
			"createdAt": "2026-12-10T10:00:00Z",
			"updatedAt": "2026-12-10T10:00:00Z",
			"logsDataset": "checkout-logs",
			"tracesDataset": "checkout-traces"
		}`)
		assert.NoError(t, err)
	}

	client := setup(t, "POST /v2/correlations", hf)

	res, err := client.Correlations.Create(t.Context(), input)
	require.NoError(t, err)
	assert.Equal(t, "checkout", res.Slug)
	assert.Equal(t, "checkout-traces", res.TracesDataset)
}

func TestCorrelationsService_UpdateRenamesAndReplacesDatasets(t *testing.T) {
	input := &CorrelationInput{
		Name:           "Checkout v2",
		Slug:           "checkout-v2",
		LogsDataset:    "checkout-logs",
		MetricsDataset: "checkout-metrics",
	}

	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)

		body, err := io.ReadAll(r.Body)
		require.NoError(t, err)
		assert.NotContains(t, string(body), "tracesDataset")
		var sent CorrelationInput
		require.NoError(t, json.Unmarshal(body, &sent))
		assert.Equal(t, *input, sent)

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err = io.WriteString(w, `{
			"name": "Checkout v2",
			"slug": "checkout-v2",
			"createdAt": "2026-12-10T10:00:00Z",
			"updatedAt": "2026-12-10T11:30:00Z",
			"logsDataset": "checkout-logs",
			"metricsDataset": "checkout-metrics"
		}`)
		assert.NoError(t, err)
	}

	client := setup(t, "PUT /v2/correlations/checkout", hf)

	res, err := client.Correlations.Update(t.Context(), "checkout", input)
	require.NoError(t, err)
	assert.Equal(t, "checkout-v2", res.Slug)
	assert.Equal(t, "checkout-metrics", res.MetricsDataset)
	assert.Empty(t, res.TracesDataset)
}

func TestCorrelationsService_Delete(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		w.WriteHeader(http.StatusNoContent)
	}

	client := setup(t, "DELETE /v2/correlations/checkout", hf)

	require.NoError(t, client.Correlations.Delete(t.Context(), "checkout"))
}

func TestCorrelationsService_CreateConflict(t *testing.T) {
	hf := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", mediaTypeJSON)
		w.WriteHeader(http.StatusConflict)
		_, err := io.WriteString(w, `{"message":"A correlation with this slug already exists"}`)
		assert.NoError(t, err)
	}

	client := setup(t, "POST /v2/correlations", hf)

	_, err := client.Correlations.Create(t.Context(), &CorrelationInput{
		Name:        "Checkout",
		Slug:        "checkout",
		LogsDataset: "checkout-logs",
	})
	require.ErrorIs(t, err, ErrExists)
	var httpErr HTTPError
	require.ErrorAs(t, err, &httpErr)
	assert.Equal(t, "A correlation with this slug already exists", httpErr.Message)
}
