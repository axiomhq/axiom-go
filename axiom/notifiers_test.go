package axiom

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNotifiersService_List(t *testing.T) {
	exp := []*Notifier{
		{
			ID:   "test",
			Name: "test",
			Properties: NotifierProperties{
				Email: &EmailConfig{
					Emails: []string{"test@test.com"},
				},
			},
			CreatedBy: "123",
		},
	}

	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `[{
			"id": "test",
			"name": "test",
			"createdBy":"123",
			"properties": {
				"email": {
					"emails": [
						"test@test.com"
					]
				}
			}
		}]`)
		assert.NoError(t, err)
	}
	client := setup(t, "GET /v2/notifiers", hf)

	res, err := client.Notifiers.List(t.Context())
	require.NoError(t, err)

	assert.Equal(t, exp, res)
}

func TestNotifiersService_Get(t *testing.T) {
	exp := &Notifier{
		ID:         "test",
		Name:       "test",
		Disabled:   true,
		LastError:  "webhook returned 410 Gone",
		LabelIDs:   []string{},
		LabelNames: []string{},
		Properties: NotifierProperties{
			Email: &EmailConfig{
				Emails: []string{"test@test.com"},
			},
		},
	}

	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `{
			"id": "test",
			"name": "test",
			"disabled": true,
			"lastError": "webhook returned 410 Gone",
			"labelIds": [],
			"labelNames": [],
			"properties": {
				"email": {
					"emails": [
						"test@test.com"
					]
				}
			}
		}`)
		assert.NoError(t, err)
	}
	client := setup(t, "GET /v2/notifiers/test", hf)

	res, err := client.Notifiers.Get(t.Context(), "test")
	require.NoError(t, err)

	assert.Equal(t, exp, res)
}

func TestNotifiersService_Create(t *testing.T) {
	exp := &Notifier{
		ID:   "test",
		Name: "test",
		Properties: NotifierProperties{
			Email: &EmailConfig{
				Emails: []string{"test@test.com"},
			},
		},
	}
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, mediaTypeJSON, r.Header.Get("Content-Type"))

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `{
			"id": "test",
			"name": "test",
			"properties": {
				"email": {
					"emails": [
						"test@test.com"
					]
				}
			}
		}`)
		assert.NoError(t, err)
	}
	client := setup(t, "POST /v2/notifiers", hf)

	res, err := client.Notifiers.Create(t.Context(), Notifier{
		Name: "test",
		Properties: NotifierProperties{
			Email: &EmailConfig{
				Emails: []string{"test@test.com"},
			},
		},
	})
	require.NoError(t, err)

	assert.Equal(t, exp, res)
}

func TestNotifiersService_Update(t *testing.T) {
	exp := &Notifier{
		ID:   "test",
		Name: "test",
		Properties: NotifierProperties{
			Email: &EmailConfig{
				Emails: []string{"test@test.com"},
			},
		},
	}
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)
		assert.Equal(t, mediaTypeJSON, r.Header.Get("Content-Type"))

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `{
			"id": "test",
			"name": "test",
			"properties": {
				"email": {
					"emails": [
						"test@test.com"
					]
				}
			}
		}`)
		assert.NoError(t, err)
	}
	client := setup(t, "PUT /v2/notifiers/test", hf)

	res, err := client.Notifiers.Update(t.Context(), "test", Notifier{
		Name: "test",
		Properties: NotifierProperties{
			Email: &EmailConfig{
				Emails: []string{"test@test.com"},
			},
		},
	})
	require.NoError(t, err)

	assert.Equal(t, exp, res)
}

func TestNotifiersService_Delete(t *testing.T) {
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)

		w.WriteHeader(http.StatusNoContent)
	}

	client := setup(t, "DELETE /v2/notifiers/testID", hf)

	err := client.Notifiers.Delete(t.Context(), "testID")
	require.NoError(t, err)
}

func TestNotifiersService_Create_CustomWebhook(t *testing.T) {
	exp := &Notifier{
		ID:   "test",
		Name: "test",
		Properties: NotifierProperties{
			CustomWebhook: &CustomWebhook{
				URL: "http://example.com/webhook",
				Headers: map[string]string{
					"Authorization": "Bearer token",
				},
				SecretHeaders: map[string]string{
					"X-Api-Key": "encrypted:abc",
				},
				Body: "{\"key\":\"value\"}",
			},
		},
	}
	hf := func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, mediaTypeJSON, r.Header.Get("Content-Type"))

		var body struct {
			Properties struct {
				CustomWebhook map[string]json.RawMessage `json:"customWebhook"`
			} `json:"properties"`
		}
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		assert.JSONEq(t, `{"X-Api-Key": "secret"}`, string(body.Properties.CustomWebhook["secretHeaders"]))

		w.Header().Set("Content-Type", mediaTypeJSON)
		_, err := fmt.Fprint(w, `{
			"id": "test",
			"name": "test",
			"properties": {
				"customWebhook": {
					"url": "http://example.com/webhook",
					"headers": {
						"Authorization": "Bearer token"
					},
					"secretHeaders": {
						"X-Api-Key": "encrypted:abc"
					},
					"body": "{\"key\":\"value\"}"
				}
			}
		}`)
		assert.NoError(t, err)
	}
	client := setup(t, "POST /v2/notifiers", hf)

	res, err := client.Notifiers.Create(t.Context(), Notifier{
		Name: "test",
		Properties: NotifierProperties{
			CustomWebhook: &CustomWebhook{
				URL: "http://example.com/webhook",
				Headers: map[string]string{
					"Authorization": "Bearer token",
				},
				SecretHeaders: map[string]string{
					"X-Api-Key": "secret",
				},
				Body: "{\"key\":\"value\"}",
			},
		},
	})

	require.NoError(t, err)
	assert.Equal(t, exp, res)
}

func TestNotifierProperties_MarshalJSON(t *testing.T) {
	tests := []struct {
		name  string
		props NotifierProperties
		want  string
	}{
		{"incidentIo", NotifierProperties{IncidentIO: &IncidentIOConfig{AlertSourceConfigID: "src", Token: "tok"}}, `{"incidentIo":{"alertSourceConfigId":"src","token":"tok"}}`},
		{"jiraServiceManagement", NotifierProperties{JiraServiceManagement: &JiraServiceManagementConfig{APIKey: "key"}}, `{"jiraServiceManagement":{"apiKey":"key"}}`},
		{"cursor", NotifierProperties{Cursor: &CursorConfig{WebhookURL: "https://cursor.example", Token: "tok"}}, `{"cursor":{"webhookUrl":"https://cursor.example","token":"tok"}}`},
		{"claudeCode", NotifierProperties{ClaudeCode: &ClaudeCodeConfig{RoutineID: "trig_1", Token: "tok"}}, `{"claudeCode":{"routineId":"trig_1","token":"tok"}}`},
		{"chatgptWorkspaceAgent", NotifierProperties{ChatGPTWorkspaceAgent: &ChatGPTWorkspaceAgentConfig{TriggerID: "agtch_1", Token: "tok"}}, `{"chatgptWorkspaceAgent":{"triggerId":"agtch_1","token":"tok"}}`},
		{"amp", NotifierProperties{Amp: &AmpConfig{WebhookURL: "https://amp.example"}}, `{"amp":{"webhookUrl":"https://amp.example"}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.props)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(b))

			var got NotifierProperties
			require.NoError(t, json.Unmarshal([]byte(tt.want), &got))
			assert.Equal(t, tt.props, got)
		})
	}
}
