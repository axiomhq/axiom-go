package axiom

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/axiomhq/axiom-go/axiom/ingest"
	"github.com/axiomhq/axiom-go/axiom/query"
	"github.com/axiomhq/axiom-go/internal/test/testhelper"
)

const actQueryResp = `{
	"tables": [
		{
			"name": "0",
			"sources": [
				{
					"name": "test"
				}
			],
			"fields": [
				{
					"name": "_time",
					"type": "string"
				},
				{
					"name": "_sysTime",
					"type": "string"
				},
				{
					"name": "_rowId",
					"type": "string"
				},
				{
					"name": "agent",
					"type": "string"
				},
				{
					"name": "bytes",
					"type": "float64"
				},
				{
					"name": "referrer",
					"type": "string"
				},
				{
					"name": "remote_ip",
					"type": "string"
				},
				{
					"name": "remote_user",
					"type": "string"
				},
				{
					"name": "request",
					"type": "string"
				},
				{
					"name": "response",
					"type": "float64"
				},
				{
					"name": "time",
					"type": "string"
				}
			],
			"range": {
				"field": "_time",
				"start": "2023-03-21T13:38:51.735448191Z",
				"end": "2023-03-28T13:38:51.735448191Z"
			},
			"columns": [
				[
					"2020-11-19T11:06:31.569475746Z",
					"2020-11-19T11:06:31.569479846Z"
				],
				[
					"2020-11-19T11:06:31.581384524Z",
					"2020-11-19T11:06:31.581384524Z"
				],
				[
					"c776x1uafkpu-4918f6cb9000095-0",
					"c776x1uafnvq-4918f6cb9000095-1"
				],
				[
					"Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
					"Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)"
				],
				[
					0,
					0
				],
				[
					"-",
					"-"
				],
				[
					"93.180.71.3",
					"93.180.71.3"
				],
				[
					"-",
					"-"
				],
				[
					"GET /downloads/product_1 HTTP/1.1",
					"GET /downloads/product_1 HTTP/1.1"
				],
				[
					304,
					304
				],
				[
					"17/May/2015:08:05:32 +0000",
					"17/May/2015:08:05:23 +0000"
				]
			]
		}
	],
	"status": {
		"minCursor": "c776x1uafkpu-4918f6cb9000095-0",
		"maxCursor": "c776x1uafnvq-4918f6cb9000095-1",
		"elapsedTime": 542114,
		"rowsExamined": 142655,
		"rowsMatched": 142655
	}
}`

var (
	expQueryRes = &query.Result{
		Tables: []query.Table{
			{
				Name: "0",
				Sources: []query.Source{
					{
						Name: "test",
					},
				},
				Fields: []query.Field{
					{
						Name: "_time",
						Type: "string",
					},
					{
						Name: "_sysTime",
						Type: "string",
					},
					{
						Name: "_rowId",
						Type: "string",
					},
					{
						Name: "agent",
						Type: "string",
					},
					{
						Name: "bytes",
						Type: "float64",
					},
					{
						Name: "referrer",
						Type: "string",
					},
					{
						Name: "remote_ip",
						Type: "string",
					},
					{
						Name: "remote_user",
						Type: "string",
					},
					{
						Name: "request",
						Type: "string",
					},
					{
						Name: "response",
						Type: "float64",
					},
					{
						Name: "time",
						Type: "string",
					},
				},
				Range: &query.Range{
					Field: "_time",
					Start: parseTimeOrPanic("2023-03-21T13:38:51.735448191Z"),
					End:   parseTimeOrPanic("2023-03-28T13:38:51.735448191Z"),
				},
				Columns: []query.Column{
					[]any{
						"2020-11-19T11:06:31.569475746Z",
						"2020-11-19T11:06:31.569479846Z",
					},
					[]any{
						"2020-11-19T11:06:31.581384524Z",
						"2020-11-19T11:06:31.581384524Z",
					},
					[]any{
						"c776x1uafkpu-4918f6cb9000095-0",
						"c776x1uafnvq-4918f6cb9000095-1",
					},
					[]any{
						"Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
						"Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
					},
					[]any{
						float64(0),
						float64(0),
					},
					[]any{
						"-",
						"-",
					},
					[]any{
						"93.180.71.3",
						"93.180.71.3",
					},
					[]any{
						"-",
						"-",
					},
					[]any{
						"GET /downloads/product_1 HTTP/1.1",
						"GET /downloads/product_1 HTTP/1.1",
					},
					[]any{
						float64(304),
						float64(304),
					},
					[]any{
						"17/May/2015:08:05:32 +0000",
						"17/May/2015:08:05:23 +0000",
					},
				},
			},
		},
		Status: query.Status{
			ElapsedTime:  time.Microsecond * 542_114,
			MinCursor:    "c776x1uafkpu-4918f6cb9000095-0",
			MaxCursor:    "c776x1uafnvq-4918f6cb9000095-1",
			RowsExamined: 142655,
			RowsMatched:  142655,
		},
		TraceID: "abc",
	}
)

func TestDatasetsService_List(t *testing.T) {
	exp := []*Dataset{
		{
			ID:          "test",
			Name:        "test",
			Kind:        "axiom:events:v1",
			Description: "",
			CreatedBy:   "f83e245a-afdc-47ad-a765-4addd1994321",
			CreatedAt:   testhelper.MustTimeParse(t, time.RFC3339Nano, "2020-11-17T22:29:00.521238198Z"),
			CanWrite:    true,
		},
	}

	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `[
			{
				"id": "test",
				"name": "test",
				"kind": "axiom:events:v1",
				"who": "f83e245a-afdc-47ad-a765-4addd1994321",
				"created": "2020-11-17T22:29:00.521238198Z",
				"canWrite": true
			}
		]`)
		assert.NoError(t, err)
	}

	client := setup(t, "GET /v2/datasets", hf)

	res, err := client.Datasets.List(t.Context())
	require.NoError(t, err)

	assert.Equal(t, exp, res)
}

func TestDatasetsService_Get(t *testing.T) {
	exp := &Dataset{
		ID:          "test",
		Name:        "test",
		Kind:        "axiom:events:v1",
		Description: "This is a test description",
		CreatedBy:   "f83e245a-afdc-47ad-a765-4addd1994321",
		CreatedAt:   testhelper.MustTimeParse(t, time.RFC3339Nano, "2020-11-17T22:29:00.521238198Z"),
	}

	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `{
			"id": "test",
			"name": "test",
			"kind": "axiom:events:v1",
			"description": "This is a test description",
			"who": "f83e245a-afdc-47ad-a765-4addd1994321",
			"created": "2020-11-17T22:29:00.521238198Z",
			"labelIds": ["lbl_01m2j2jk97e8arkxqwmgw4n0px"],
			"labelNames": ["team=sdk"],
			"createdByAgent": false,
			"vacuumCandidate": false,
			"reclaimableFields": 0,
			"labels": [
				{
					"id": "lbl_01m2j2jk97e8arkxqwmgw4n0px",
					"name": "team=sdk",
					"description": "",
					"color": {
						"type": "palette",
						"name": "blue"
					}
				}
			]
		}`)
		assert.NoError(t, err)
	}

	client := setup(t, "GET /v2/datasets/test", hf)

	res, err := client.Datasets.Get(t.Context(), "test")
	require.NoError(t, err)

	assert.Equal(t, exp, res)
}

func TestDatasetsService_Create(t *testing.T) {
	exp := &Dataset{
		ID:                 "test",
		Name:               "test",
		Kind:               "axiom:events:v1",
		Description:        "This is a test description",
		UseRetentionPeriod: true,
		RetentionDays:      30,
		CreatedBy:          "f83e245a-afdc-47ad-a765-4addd1994321",
		CreatedAt:          testhelper.MustTimeParse(t, time.RFC3339Nano, "2020-11-18T21:30:20.623322799Z"),
	}

	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, mediaTypeJSON, r.Header.Get("Content-Type"))

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `{
			"id": "test",
			"name": "test",
			"kind": "axiom:events:v1",
			"description": "This is a test description",
			"useRetentionPeriod": true,
			"retentionDays": 30,
			"who": "f83e245a-afdc-47ad-a765-4addd1994321",
			"created": "2020-11-18T21:30:20.623322799Z"
		}`)
		assert.NoError(t, err)
	}

	client := setup(t, "POST /v2/datasets", hf)

	res, err := client.Datasets.Create(t.Context(), DatasetCreateRequest{
		Name:               "test",
		Kind:               "axiom:events:v1",
		Description:        "This is a test description",
		UseRetentionPeriod: true,
		RetentionDays:      30,
	})
	require.NoError(t, err)

	assert.Equal(t, exp, res)
}

func TestDatasetsService_Update(t *testing.T) {
	exp := &Dataset{
		ID:                 "test",
		Name:               "test",
		Description:        "This is the new description",
		UseRetentionPeriod: false, // This should be set to false after setting RetentionDays to 0.
		RetentionDays:      0,
		CreatedBy:          "f83e245a-afdc-47ad-a765-4addd1994321",
		CreatedAt:          testhelper.MustTimeParse(t, time.RFC3339Nano, "2020-11-18T21:30:20.623322799Z"),
	}

	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Equal(t, mediaTypeJSON, r.Header.Get("Content-Type"))

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `{
			"id": "test",
			"name": "test",
			"description": "This is the new description",
			"retentionDays": 0,
			"who": "f83e245a-afdc-47ad-a765-4addd1994321",
			"created": "2020-11-18T21:30:20.623322799Z"
		}`)
		assert.NoError(t, err)
	}

	client := setup(t, "PUT /v2/datasets/test", hf)

	res, err := client.Datasets.Update(t.Context(), "test", DatasetUpdateRequest{
		Description:   "This is the new description",
		RetentionDays: 0,
	})
	require.NoError(t, err)

	assert.Equal(t, exp, res)
}

func TestDatasetsService_Delete(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)

		w.WriteHeader(http.StatusNoContent)
	}

	client := setup(t, "DELETE /v2/datasets/test", hf)

	err := client.Datasets.Delete(t.Context(), "test")
	require.NoError(t, err)
}

func TestDatasetsService_Trim(t *testing.T) {
	hf := func(_ http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
	}

	client := setup(t, "POST /v2/datasets/test/trim", hf)

	err := client.Datasets.Trim(t.Context(), "test", time.Hour)
	require.NoError(t, err)
}

func TestDatasetsService_ListMapFields(t *testing.T) {
	exp := MapFields{"field1", "field2"}

	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `["field1", "field2"]`)
		assert.NoError(t, err)
	}

	client := setup(t, "GET /v2/datasets/test/mapfields", hf)

	res, err := client.Datasets.ListMapFields(t.Context(), "test")
	require.NoError(t, err)

	assert.Equal(t, exp, res)
}

func TestDatasetsService_CreateMapField(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, mediaTypeJSON, r.Header.Get("Content-Type"))

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `{
			"name": "field1"
		}`)
		assert.NoError(t, err)
	}

	client := setup(t, "POST /v2/datasets/test/mapfields", hf)

	res, err := client.Datasets.CreateMapField(t.Context(), "test", "field1")
	require.NoError(t, err)

	assert.Equal(t, "field1", res)
}

func TestDatasetsService_UpdateMapFields(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Equal(t, mediaTypeJSON, r.Header.Get("Content-Type"))

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `["field1", "field2"]`)
		assert.NoError(t, err)
	}

	client := setup(t, "PUT /v2/datasets/test/mapfields", hf)

	res, err := client.Datasets.UpdateMapFields(t.Context(), "test", MapFields{"field1", "field2"})
	require.NoError(t, err)

	assert.Equal(t, MapFields{"field1", "field2"}, res)
}

func TestDatasetsService_DeleteMapField(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)

		w.WriteHeader(http.StatusNoContent)
	}

	client := setup(t, "DELETE /v2/datasets/test/mapfields/field1", hf)

	err := client.Datasets.DeleteMapField(t.Context(), "test", "field1")
	require.NoError(t, err)
}

// TestDatasetsService_Ingest tests the ingest functionality of the client. It
// also tests the event labels functionality by setting two individual labels.
func TestDatasetsService_Ingest(t *testing.T) {
	exp := &ingest.Status{
		Ingested:       2,
		Failed:         0,
		Failures:       []*ingest.Failure{},
		ProcessedBytes: 630,
		BlocksCreated:  0,
		WALLength:      2,
		TraceID:        "abc",
	}

	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, mediaTypeJSON, r.Header.Get("Content-Type"))

		assert.Equal(t, "time", r.URL.Query().Get("timestamp-field"))
		assert.Equal(t, "2/Jan/2006:15:04:05 +0000", r.URL.Query().Get("timestamp-format"))
		assert.Equal(t, ";", r.URL.Query().Get("csv-delimiter"))
		eventLabels := assertValidJSON(t, strings.NewReader(r.Header.Get("X-Axiom-Event-Labels")))
		assert.Equal(t, "eu-west-1", eventLabels[0].(map[string]any)["region"])
		assert.EqualValues(t, 1, eventLabels[0].(map[string]any)["instance"])

		_ = assertValidJSON(t, r.Body)

		w.Header().Set("Content-Type", mediaTypeJSON)
		w.Header().Set("X-Axiom-Trace-Id", "abc")
		_, err := fmt.Fprint(w, `{
			"ingested": 2,
			"failed": 0,
			"failures": [],
			"processedBytes": 630,
			"blocksCreated": 0,
			"walLength": 2
		}`)
		assert.NoError(t, err)
	}

	client := setup(t, "POST /v1/datasets/test/ingest", hf)

	r := strings.NewReader(`[
		{
			"time": "17/May/2015:08:05:32 +0000",
			"remote_ip": "93.180.71.3",
			"remote_user": "-",
			"request": "GET /downloads/product_1 HTTP/1.1",
			"response": 304,
			"bytes": 0,
			"referrer": "-",
			"agent": "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)"
		},
		{
			"time": "17/May/2015:08:05:32 +0000",
			"remote_ip": "93.180.71.3",
			"remote_user": "-",
			"request": "GET /downloads/product_1 HTTP/1.1",
			"response": 304,
			"bytes": 0,
			"referrer": "-",
			"agent": "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)"
		}
	]`)

	res, err := client.Datasets.Ingest(t.Context(), "test", r, JSON, Identity,
		ingest.SetTimestampField("time"),
		ingest.SetTimestampFormat("2/Jan/2006:15:04:05 +0000"),
		ingest.SetCSVDelimiter(";"), // Obviously not valid for JSON, but perfectly fine to test for its presence in this test.
		ingest.SetEventLabel("region", "eu-west-1"),
		ingest.SetEventLabel("instance", 1),
	)
	require.NoError(t, err)

	assert.Equal(t, exp, res)
}

// TestDatasetsService_IngestEvents tests the ingest functionality of the
// client. It also tests the event labels functionality by setting a set of
// labels.
func TestDatasetsService_IngestEvents(t *testing.T) {
	exp := &ingest.Status{
		Ingested:       2,
		Failed:         0,
		Failures:       []*ingest.Failure{},
		ProcessedBytes: 630,
		BlocksCreated:  0,
		WALLength:      2,
		TraceID:        "abc",
	}

	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, mediaTypeNDJSON, r.Header.Get("Content-Type"))
		assert.Equal(t, "zstd", r.Header.Get("Content-Encoding"))
		eventLabels := assertValidJSON(t, strings.NewReader(r.Header.Get("X-Axiom-Event-Labels")))
		assert.Equal(t, "eu-west-1", eventLabels[0].(map[string]any)["region"])
		assert.EqualValues(t, 1, eventLabels[0].(map[string]any)["instance"])

		zsr, err := zstd.NewReader(r.Body)
		require.NoError(t, err)

		events := assertValidJSON(t, zsr)
		assert.Len(t, events, 2)
		zsr.Close()

		w.Header().Set("Content-Type", mediaTypeJSON)
		w.Header().Set("X-Axiom-Trace-Id", "abc")
		_, err = fmt.Fprint(w, `{
			"ingested": 2,
			"failed": 0,
			"failures": [],
			"processedBytes": 630,
			"blocksCreated": 0,
			"walLength": 2
		}`)
		assert.NoError(t, err)
	}

	client := setup(t, "POST /v1/datasets/test/ingest", hf)

	events := []Event{
		{
			"time":        "17/May/2015:08:05:32 +0000",
			"remote_ip":   "93.180.71.3",
			"remote_user": "-",
			"request":     "GET /downloads/product_1 HTTP/1.1",
			"response":    304,
			"bytes":       0,
			"referrer":    "-",
			"agent":       "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
		},
		{
			"time":        "17/May/2015:08:05:32 +0000",
			"remote_ip":   "93.180.71.3",
			"remote_user": "-",
			"request":     "GET /downloads/product_1 HTTP/1.1",
			"response":    304,
			"bytes":       0,
			"referrer":    "-",
			"agent":       "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
		},
	}

	res, err := client.Datasets.IngestEvents(t.Context(), "test", events, ingest.SetEventLabels(
		map[string]any{
			"region":   "eu-west-1",
			"instance": 1,
		},
	))
	require.NoError(t, err)

	assert.Equal(t, exp, res)
}

// TestDatasetsService_IngestEvents_Retry tests the retry ingest functionality
// of the client. It also tests the event labels functionality by setting no
// labels. It also tests for the presence of a trace ID in the response.
func TestDatasetsService_IngestEvents_Retry(t *testing.T) {
	exp := &ingest.Status{
		Ingested:       2,
		Failed:         0,
		Failures:       []*ingest.Failure{},
		ProcessedBytes: 630,
		BlocksCreated:  0,
		WALLength:      2,
		TraceID:        "abc",
	}

	hasErrored := false
	hf := func(w http.ResponseWriter, r *http.Request) {
		if !hasErrored {
			hasErrored = true
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, mediaTypeNDJSON, r.Header.Get("Content-Type"))
		assert.Equal(t, "zstd", r.Header.Get("Content-Encoding"))
		assert.Empty(t, r.Header.Get(headerEventLabels))

		zsr, err := zstd.NewReader(r.Body)
		require.NoError(t, err)

		events := assertValidJSON(t, zsr)
		assert.Len(t, events, 2)
		zsr.Close()

		w.Header().Set("Content-Type", mediaTypeJSON)
		w.Header().Set("X-Axiom-Trace-Id", "abc")
		_, err = fmt.Fprint(w, `{
			"ingested": 2,
			"failed": 0,
			"failures": [],
			"processedBytes": 630,
			"blocksCreated": 0,
			"walLength": 2
		}`)
		assert.NoError(t, err)
	}

	client := setup(t, "POST /v1/datasets/test/ingest", hf)

	events := []Event{
		{
			"time":        "17/May/2015:08:05:32 +0000",
			"remote_ip":   "93.180.71.3",
			"remote_user": "-",
			"request":     "GET /downloads/product_1 HTTP/1.1",
			"response":    304,
			"bytes":       0,
			"referrer":    "-",
			"agent":       "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
		},
		{
			"time":        "17/May/2015:08:05:32 +0000",
			"remote_ip":   "93.180.71.3",
			"remote_user": "-",
			"request":     "GET /downloads/product_1 HTTP/1.1",
			"response":    304,
			"bytes":       0,
			"referrer":    "-",
			"agent":       "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
		},
	}

	res, err := client.Datasets.IngestEvents(t.Context(), "test", events)
	require.NoError(t, err)

	assert.Equal(t, exp, res)
	assert.True(t, hasErrored)
}

type stallingRoundTripper struct{}

func (stallingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	<-req.Context().Done()
	_ = req.Body.Close()
	return nil, context.Cause(req.Context())
}

type failingRoundTripper struct {
	status int
}

func (rt failingRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	_, _ = io.Copy(io.Discard, req.Body)
	_ = req.Body.Close()
	if rt.status == 0 {
		return nil, errors.New("connection refused")
	}
	return &http.Response{StatusCode: rt.status, Header: http.Header{}, Body: http.NoBody, Request: req}, nil
}

func TestDatasetsService_IngestEvents_NoGoroutineLeak(t *testing.T) {
	tests := []struct {
		name    string
		rt      http.RoundTripper
		timeout time.Duration
		options []ingest.Option
	}{
		{name: "retries exhausted on network error", rt: failingRoundTripper{}},
		{name: "retries exhausted on 503", rt: failingRoundTripper{status: http.StatusServiceUnavailable}},
		{name: "deadline during backoff", rt: failingRoundTripper{}, timeout: time.Second},
		{name: "deadline during stalled attempt", rt: stallingRoundTripper{}, timeout: time.Second},
		{name: "request setup fails", rt: failingRoundTripper{}, options: []ingest.Option{ingest.SetEventLabel("k", make(chan int))}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				client, err := NewClient(SetURL(endpoint), SetToken(personalToken), SetClient(&http.Client{Transport: tt.rt}), SetNoEnv())
				require.NoError(t, err)

				ctx := context.Background()
				if tt.timeout > 0 {
					var cancel context.CancelFunc
					ctx, cancel = context.WithTimeout(ctx, tt.timeout)
					defer cancel()
				}

				start := time.Now()
				_, err = client.Datasets.IngestEvents(ctx, "test", []Event{{"message": "hello"}}, tt.options...)
				require.Error(t, err)
				if tt.timeout > 0 {
					assert.Equal(t, tt.timeout, time.Since(start))
				}
			})
		})
	}
}

func TestDatasetsService_IngestChannel_FlushTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, err := NewClient(SetURL(endpoint), SetToken(personalToken), SetClient(&http.Client{Transport: stallingRoundTripper{}}), SetNoEnv())
		require.NoError(t, err)

		events := make(chan Event)
		go func() {
			events <- Event{"message": "hello"}
			close(events)
		}()

		start := time.Now()
		_, err = client.Datasets.IngestChannel(context.Background(), "test", events)
		require.Error(t, err)
		elapsed := time.Since(start)
		assert.GreaterOrEqual(t, elapsed, 30*time.Second)
		assert.LessOrEqual(t, elapsed, 90*time.Second)
	})
}

func TestDatasetsService_IngestChannel_Unbuffered(t *testing.T) {
	exp := &ingest.Status{
		Ingested:       2,
		Failed:         0,
		ProcessedBytes: 630,
		BlocksCreated:  0,
		WALLength:      2,
	}

	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, mediaTypeNDJSON, r.Header.Get("Content-Type"))
		assert.Equal(t, "zstd", r.Header.Get("Content-Encoding"))

		zsr, err := zstd.NewReader(r.Body)
		require.NoError(t, err)

		events := assertValidJSON(t, zsr)
		assert.Len(t, events, 2)
		zsr.Close()

		w.Header().Set("Content-Type", mediaTypeJSON)
		w.Header().Set("X-Axiom-Trace-Id", "abc")
		_, err = fmt.Fprint(w, `{
			"ingested": 2,
			"failed": 0,
			"failures": [],
			"processedBytes": 630,
			"blocksCreated": 0,
			"walLength": 2
		}`)
		assert.NoError(t, err)
	}

	client := setup(t, "POST /v1/datasets/test/ingest", hf)

	events := []Event{
		{
			"time":        "17/May/2015:08:05:32 +0000",
			"remote_ip":   "93.180.71.3",
			"remote_user": "-",
			"request":     "GET /downloads/product_1 HTTP/1.1",
			"response":    304,
			"bytes":       0,
			"referrer":    "-",
			"agent":       "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
		},
		{
			"time":        "17/May/2015:08:05:32 +0000",
			"remote_ip":   "93.180.71.3",
			"remote_user": "-",
			"request":     "GET /downloads/product_1 HTTP/1.1",
			"response":    304,
			"bytes":       0,
			"referrer":    "-",
			"agent":       "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
		},
	}

	eventCh := make(chan Event)
	go func() {
		for _, e := range events {
			eventCh <- e
		}
		close(eventCh)
	}()

	res, err := client.Datasets.IngestChannel(t.Context(), "test", eventCh)
	require.NoError(t, err)

	assert.Equal(t, exp, res)
}

func TestDatasetsService_IngestChannel_Buffered(t *testing.T) {
	exp := &ingest.Status{
		Ingested:       2,
		Failed:         0,
		ProcessedBytes: 1260,
		BlocksCreated:  0,
		WALLength:      2,
	}

	handlerInvokedCount := 0
	hf := func(w http.ResponseWriter, r *http.Request) {
		handlerInvokedCount++

		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, mediaTypeNDJSON, r.Header.Get("Content-Type"))
		assert.Equal(t, "zstd", r.Header.Get("Content-Encoding"))

		zsr, err := zstd.NewReader(r.Body)
		require.NoError(t, err)

		events := assertValidJSON(t, zsr)
		assert.Len(t, events, 1)
		zsr.Close()

		// For the sake of simplicity in this handler, we'll just return the
		// same WAL length for each request.
		w.Header().Set("Content-Type", mediaTypeJSON)
		w.Header().Set("X-Axiom-Trace-Id", "abc")
		_, err = fmt.Fprintf(w, `{
			"ingested": %d,
			"failed": 0,
			"failures": [],
			"processedBytes": %d,
			"blocksCreated": 0,
			"walLength": 2
		}`, len(events), len(events)*630)
		assert.NoError(t, err)
	}

	client := setup(t, "POST /v1/datasets/test/ingest", hf)

	events := []Event{
		{
			"time":        "17/May/2015:08:05:32 +0000",
			"remote_ip":   "93.180.71.3",
			"remote_user": "-",
			"request":     "GET /downloads/product_1 HTTP/1.1",
			"response":    304,
			"bytes":       0,
			"referrer":    "-",
			"agent":       "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
		},
		{
			"time":        "17/May/2015:08:05:32 +0000",
			"remote_ip":   "93.180.71.3",
			"remote_user": "-",
			"request":     "GET /downloads/product_1 HTTP/1.1",
			"response":    304,
			"bytes":       0,
			"referrer":    "-",
			"agent":       "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
		},
	}

	eventCh := make(chan Event, 1)
	go func() {
		for _, e := range events {
			eventCh <- e
		}
		close(eventCh)
	}()

	res, err := client.Datasets.IngestChannel(t.Context(), "test", eventCh)
	require.NoError(t, err)

	assert.Equal(t, exp, res)
	assert.Equal(t, 2, handlerInvokedCount)
}

func TestDatasetsService_IngestChannel_UnbufferedSlow(t *testing.T) {
	exp := &ingest.Status{
		Ingested:       2,
		Failed:         0,
		ProcessedBytes: 1260,
		BlocksCreated:  0,
		WALLength:      2,
	}

	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, mediaTypeNDJSON, r.Header.Get("Content-Type"))
		assert.Equal(t, "zstd", r.Header.Get("Content-Encoding"))

		zsr, err := zstd.NewReader(r.Body)
		require.NoError(t, err)

		events := assertValidJSON(t, zsr)
		assert.Len(t, events, 1)
		zsr.Close()

		w.Header().Set("Content-Type", mediaTypeJSON)
		w.Header().Set("X-Axiom-Trace-Id", "abc")
		_, err = fmt.Fprintf(w, `{
			"ingested": %d,
			"failed": 0,
			"failures": [],
			"processedBytes": %d,
			"blocksCreated": 0,
			"walLength": 2
		}`, len(events), len(events)*630)
		assert.NoError(t, err)
	}

	client := setup(t, "POST /v1/datasets/test/ingest", hf)

	// Prevent idle keep-alive goroutines from blocking synctest's virtual
	// clock advancement.
	client.httpClient.Transport.(*http.Transport).DisableKeepAlives = true

	synctest.Test(t, func(t *testing.T) {
		events := []Event{
			{
				"time":        "17/May/2015:08:05:32 +0000",
				"remote_ip":   "93.180.71.3",
				"remote_user": "-",
				"request":     "GET /downloads/product_1 HTTP/1.1",
				"response":    304,
				"bytes":       0,
				"referrer":    "-",
				"agent":       "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
			},
			{
				"time":        "17/May/2015:08:05:32 +0000",
				"remote_ip":   "93.180.71.3",
				"remote_user": "-",
				"request":     "GET /downloads/product_1 HTTP/1.1",
				"response":    304,
				"bytes":       0,
				"referrer":    "-",
				"agent":       "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
			},
		}

		eventCh := make(chan Event)
		go func() {
			for _, e := range events {
				eventCh <- e
				time.Sleep(time.Second + time.Millisecond*250)
			}
			close(eventCh)
		}()

		res, err := client.Datasets.IngestChannel(t.Context(), "test", eventCh)
		require.NoError(t, err)

		assert.Equal(t, exp, res)
	})
}

func TestDatasetsService_IngestChannel_BufferedSlow(t *testing.T) {
	exp := &ingest.Status{
		Ingested:       2,
		Failed:         0,
		ProcessedBytes: 1260,
		BlocksCreated:  0,
		WALLength:      2,
	}

	handlerInvokedCount := 0
	hf := func(w http.ResponseWriter, r *http.Request) {
		handlerInvokedCount++

		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, mediaTypeNDJSON, r.Header.Get("Content-Type"))
		assert.Equal(t, "zstd", r.Header.Get("Content-Encoding"))

		zsr, err := zstd.NewReader(r.Body)
		require.NoError(t, err)

		events := assertValidJSON(t, zsr)
		assert.Len(t, events, 1)
		zsr.Close()

		w.Header().Set("Content-Type", mediaTypeJSON)
		w.Header().Set("X-Axiom-Trace-Id", "abc")
		_, err = fmt.Fprintf(w, `{
			"ingested": %d,
			"failed": 0,
			"failures": [],
			"processedBytes": %d,
			"blocksCreated": 0,
			"walLength": 2
		}`, len(events), len(events)*630)
		assert.NoError(t, err)
	}

	client := setup(t, "POST /v1/datasets/test/ingest", hf)

	// Prevent idle keep-alive goroutines from blocking synctest's virtual
	// clock advancement.
	client.httpClient.Transport.(*http.Transport).DisableKeepAlives = true

	synctest.Test(t, func(t *testing.T) {
		events := []Event{
			{
				"time":        "17/May/2015:08:05:32 +0000",
				"remote_ip":   "93.180.71.3",
				"remote_user": "-",
				"request":     "GET /downloads/product_1 HTTP/1.1",
				"response":    304,
				"bytes":       0,
				"referrer":    "-",
				"agent":       "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
			},
			{
				"time":        "17/May/2015:08:05:32 +0000",
				"remote_ip":   "93.180.71.3",
				"remote_user": "-",
				"request":     "GET /downloads/product_1 HTTP/1.1",
				"response":    304,
				"bytes":       0,
				"referrer":    "-",
				"agent":       "Debian APT-HTTP/1.3 (0.8.16~exp12ubuntu10.21)",
			},
		}

		eventCh := make(chan Event, 2)
		go func() {
			for _, e := range events {
				eventCh <- e
				time.Sleep(time.Second + time.Millisecond*250)
			}
			close(eventCh)
		}()

		res, err := client.Datasets.IngestChannel(t.Context(), "test", eventCh)
		require.NoError(t, err)

		assert.Equal(t, exp, res)
		assert.Equal(t, 2, handlerInvokedCount)
	})
}

// TODO(lukasmalkmus): Write an ingest test that contains some failures in the
// server response.

func TestDatasetsService_IngestChannel_FlushRetry(t *testing.T) {
	var handlerCalls int
	hf := func(w http.ResponseWriter, r *http.Request) {
		handlerCalls++

		zsr, err := zstd.NewReader(r.Body)
		require.NoError(t, err)
		events := assertValidJSON(t, zsr)
		zsr.Close()

		// First call fails — batch should be preserved for retry.
		if handlerCalls <= 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		// Retry succeeds — all events still present.
		assert.Len(t, events, 2)

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, _ = fmt.Fprint(w, `{"ingested":2,"failed":0,"failures":[],"processedBytes":630,"blocksCreated":0,"walLength":2}`)
	}

	client := setup(t, "POST /v1/datasets/test/ingest", hf)
	client.noRetry = true
	client.httpClient.Transport.(*http.Transport).DisableKeepAlives = true

	synctest.Test(t, func(t *testing.T) {
		eventCh := make(chan Event)
		go func() {
			eventCh <- Event{"message": "hello", "time": "17/May/2015:08:05:32 +0000"}
			eventCh <- Event{"message": "world", "time": "17/May/2015:08:05:33 +0000"}
			time.Sleep(3 * time.Second)
			close(eventCh)
		}()

		res, err := client.Datasets.IngestChannel(t.Context(), "test", eventCh)
		require.NoError(t, err)
		assert.Equal(t, 2, int(res.Ingested))
		assert.GreaterOrEqual(t, handlerCalls, 2)
	})
}

func TestDatasetsService_IngestChannel_ShutdownFlush(t *testing.T) {
	for _, tt := range []struct {
		name            string
		capacity        int
		failures        int32
		cancelOnFailure bool
		wantRequests    int32
		wantError       bool
	}{
		{name: "success", capacity: 2, wantRequests: 1},
		{name: "transient failure", capacity: 2, failures: 1, wantRequests: 2},
		{name: "last attempt succeeds", capacity: 2, failures: 2, wantRequests: 3},
		{name: "exhausted budget", capacity: 2, failures: 3, wantRequests: 3, wantError: true},
		{name: "preserves prior failures", capacity: 1, failures: 4, wantRequests: 3, wantError: true},
		{name: "canceled during flush", capacity: 2, failures: 1, cancelOnFailure: true, wantRequests: 1, wantError: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var requests atomic.Int32
			hf := func(w http.ResponseWriter, r *http.Request) {
				attempt := requests.Add(1)
				reader, err := zstd.NewReader(r.Body)
				require.NoError(t, err)
				defer reader.Close()
				events := assertValidJSON(t, reader)
				assert.Equal(t, []any{map[string]any{"message": "final event"}}, events)
				if attempt <= tt.failures {
					if tt.cancelOnFailure {
						cancel()
					}
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				w.Header().Set("Content-Type", mediaTypeJSON)
				_, _ = fmt.Fprint(w, `{"ingested":1,"failed":0,"failures":[],"processedBytes":25,"blocksCreated":0,"walLength":1}`)
			}
			client := setup(t, "POST /v1/datasets/test/ingest", hf)
			// Isolate the channel's flush budget from Client.Do's HTTP retries.
			client.noRetry = true
			events := make(chan Event, tt.capacity)
			events <- Event{"message": "final event"}
			close(events)
			status, err := client.Datasets.IngestChannel(ctx, "test", events)
			if tt.wantError {
				require.Error(t, err)
				assert.Zero(t, status.Ingested)
			} else {
				require.NoError(t, err)
				assert.EqualValues(t, 1, status.Ingested)
			}
			if tt.cancelOnFailure {
				assert.ErrorIs(t, err, context.Canceled)
			}
			assert.Equal(t, tt.wantRequests, requests.Load())
		})
	}
}

func TestDatasetsService_Query(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, mediaTypeJSON, r.Header.Get("Content-Type"))

		assert.Equal(t, "tabular", r.URL.Query().Get("format"))

		var req aplQueryRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		if assert.NoError(t, err) {
			assert.EqualValues(t, "['test'] | where response == 304", req.APL)
			assert.NotEmpty(t, req.StartTime)
			assert.Empty(t, req.EndTime)
		}

		w.Header().Set("Content-Type", mediaTypeJSON)
		w.Header().Set("X-Axiom-Trace-Id", "abc")
		_, err = fmt.Fprint(w, actQueryResp)
		assert.NoError(t, err)
	}

	client := setup(t, "POST /v1/datasets/_apl", hf)

	res, err := client.Datasets.Query(t.Context(),
		"['test'] | where response == 304",
		query.SetStartTime(time.Now().Add(-time.Minute*5)),
	)
	require.NoError(t, err)

	assert.Equal(t, expQueryRes, res)
}

func TestDatasetsService_Query_EdgePersonalToken(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, organizationID, r.Header.Get("X-Axiom-Org-Id"))

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, actQueryResp)
		assert.NoError(t, err)
	}

	client := setup(t, "POST /v1/query/_apl", hf)
	require.NoError(t, client.Options(SetEdgeURL(client.config.BaseURL().String())))

	_, err := client.Datasets.Query(t.Context(), "['test']")
	require.NoError(t, err)
}

// TODO(lukasmalkmus): Add test for a query with an aggregation.

func TestDetectContentType(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    ContentType
		wantErr string
	}{
		// FIXME(lukasmalkmus): The function incorrectly detects the content
		// type as NDJSON as it strips newline characters from the input.
		// {
		// 	name:  "json - pretty",
		// 	input: "{\n\"a\":\"b\"\n}",
		// 	want:  JSON,
		// },
		{
			name:  "json - multiline",
			input: `[{"a":"b"}, {"c":"d"}]`,
			want:  JSON,
		},
		{
			name:  "ndjson - single line",
			input: `{"a":"b"}`,
			want:  NDJSON,
		},
		{
			name: "ndjson - single line",
			input: `{"a":"b"}
				{"c":"d"}`,
			want: NDJSON,
		},
		{
			name: CSV.String(),
			input: `Year,Make,Model,Length
				1997,Ford,E350,2.35
				2000,Mercury,Cougar,2.38`,
			want: CSV,
		},
		{
			name:    "eof",
			input:   "",
			wantErr: "couldn't find beginning of supported ingestion format",
		},
		{
			name:    "invalid",
			input:   "123",
			wantErr: "cannot determine content type",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, got, err := DetectContentType(strings.NewReader(tt.input))
			if tt.wantErr != "" {
				assert.EqualError(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)

			if b, err := io.ReadAll(r); assert.NoError(t, err) {
				assert.Equal(t, tt.input, string(b))
			}
			assert.Equal(t, tt.want.String(), got.String())
		})
	}
}

func assertValidJSON(t *testing.T, r io.Reader) []any {
	var (
		dec = json.NewDecoder(r)
		vs  []any
	)
	for dec.More() {
		var v any
		err := dec.Decode(&v)
		assert.NoError(t, err)
		assert.NotEmpty(t, v)
		vs = append(vs, v)
	}
	return vs
}

func parseTimeOrPanic(value string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		panic(err)
	}
	return t
}

func TestDatasetsService_IngestChannel_RetryKeepsMaximumBatchSize(t *testing.T) {
	const batchLimit = 10_000
	eventCh := make(chan Event, batchLimit)
	for i := range batchLimit {
		eventCh <- Event{"index": i}
	}

	var attempts atomic.Int32
	requestSizes := make(chan int, 5)
	hf := func(w http.ResponseWriter, r *http.Request) {
		attempt := attempts.Add(1)
		reader, err := zstd.NewReader(r.Body)
		require.NoError(t, err)
		defer reader.Close()
		events := assertValidJSON(t, reader)
		requestSizes <- len(events)
		if attempt == 1 {
			// Once the first request has drained the channel, another event
			// arrives before the temporary failure is returned.
			eventCh <- Event{"index": batchLimit}
			close(eventCh)
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if len(events) > batchLimit {
			w.WriteHeader(http.StatusRequestEntityTooLarge)
			return
		}
		w.Header().Set("Content-Type", mediaTypeJSON)
		_, _ = fmt.Fprintf(w, `{"ingested":%d,"failed":0,"failures":[]}`, len(events))
	}

	client := setup(t, "POST /v1/datasets/test/ingest", hf)
	// Exercise the channel retry logic, not Client.Do's per-request retries.
	client.noRetry = true
	status, err := client.Datasets.IngestChannel(t.Context(), "test", eventCh)
	var sizes []int
	for len(requestSizes) > 0 {
		sizes = append(sizes, <-requestSizes)
	}
	require.NoError(t, err, "request batch sizes: %v", sizes)
	assert.EqualValues(t, batchLimit+1, status.Ingested)
	assert.Equal(t, []int{batchLimit, batchLimit, 1}, sizes)
}
