package axiom

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type Notifier struct {
	// ID is the unique ID of the notifier.
	ID string `json:"id"`
	// Name is the name of the notifier.
	Name string `json:"name"`
	// DisabledUntil sets the notifier's disabled until property.
	DisabledUntil time.Time `json:"disabledUntil"`
	// Disabled reports whether repeated delivery failures disabled the
	// notifier. It is false when the notifier is snoozed with DisabledUntil.
	// Read-only.
	Disabled bool `json:"disabled,omitempty"`
	// LastError is the delivery error that disabled the notifier. Read-only.
	LastError string `json:"lastError,omitempty"`
	// Properties of the notifier.
	Properties NotifierProperties `json:"properties"`
	// CreatedAt is the time when the notifier was created.
	CreatedAt time.Time `json:"createdAt"`
	// CreatedBy is the id of the user who created the notifier.
	CreatedBy string `json:"createdBy"`
	// CreatedByAgent reports whether the Axiom MCP server created the
	// notifier. Read-only.
	CreatedByAgent bool `json:"createdByAgent,omitempty"`
	// UpdatedAt is the time when the notifier was last updated.
	UpdatedAt time.Time `json:"updatedAt"`
	// LabelIDs are the IDs of the labels assigned to the notifier. Read-only.
	LabelIDs []string `json:"labelIds,omitempty"`
	// LabelNames are the names of the labels assigned to the notifier.
	// Read-only.
	LabelNames []string `json:"labelNames,omitempty"`
}

type NotifierProperties struct {
	// Discord configuration.
	Discord *DiscordConfig `json:"discord,omitempty"`
	// DiscordWebhook configuration.
	DiscordWebhook *DiscordWebhookConfig `json:"discordWebhook,omitempty"`
	// Email configuration.
	Email *EmailConfig `json:"email,omitempty"`
	// OpsGenie configuration.
	Opsgenie *OpsGenieConfig `json:"opsgenie,omitempty"`
	// PagerDuty configuration.
	Pagerduty *PagerDutyConfig `json:"pagerduty,omitempty"`
	// Slack configuration.
	Slack *SlackConfig `json:"slack,omitempty"`
	// Webhook configuration.
	Webhook *WebhookConfig `json:"webhook,omitempty"`
	// MicrosoftTeams configuration.
	MicrosoftTeams *MicrosoftTeams `json:"microsoftTeams,omitempty"`
	// CustomWebhook configuration.
	CustomWebhook *CustomWebhook `json:"customWebhook,omitempty"`
	// IncidentIO configuration.
	IncidentIO *IncidentIOConfig `json:"incidentIo,omitempty"`
	// JiraServiceManagement configuration.
	JiraServiceManagement *JiraServiceManagementConfig `json:"jiraServiceManagement,omitempty"`
	// Cursor configuration.
	Cursor *CursorConfig `json:"cursor,omitempty"`
	// ClaudeCode configuration.
	ClaudeCode *ClaudeCodeConfig `json:"claudeCode,omitempty"`
	// ChatGPTWorkspaceAgent configuration.
	ChatGPTWorkspaceAgent *ChatGPTWorkspaceAgentConfig `json:"chatgptWorkspaceAgent,omitempty"`
	// Amp configuration.
	Amp *AmpConfig `json:"amp,omitempty"`
}

type IncidentIOConfig struct {
	// AlertSourceConfigID is the ID of the incident.io HTTP alert source, the
	// last segment of its alert events URL.
	AlertSourceConfigID string `json:"alertSourceConfigId,omitempty"`
	// Token is the secret token of the alert source. Reads return it
	// encrypted; send that value back to keep it.
	Token string `json:"token,omitempty"`
}

type JiraServiceManagementConfig struct {
	// APIKey is the API key of the Jira Service Management API integration.
	// Reads return it encrypted; send that value back to keep it.
	APIKey string `json:"apiKey,omitempty"`
}

type CursorConfig struct {
	// WebhookURL is the webhook URL of a Cursor automation.
	WebhookURL string `json:"webhookUrl,omitempty"`
	// Token is the bearer token for the webhook. Reads return it encrypted;
	// send that value back to keep it.
	Token string `json:"token,omitempty"`
}

type ClaudeCodeConfig struct {
	// RoutineID is the routine ID from a Claude Code API trigger.
	RoutineID string `json:"routineId,omitempty"`
	// Token is the bearer token for the routine. Reads return it encrypted;
	// send that value back to keep it.
	Token string `json:"token,omitempty"`
}

type ChatGPTWorkspaceAgentConfig struct {
	// TriggerID is the API channel trigger ID, beginning with "agtch_".
	TriggerID string `json:"triggerId,omitempty"`
	// Token is a ChatGPT access token with the Workspace Agents scope. Reads
	// return it encrypted; send that value back to keep it.
	Token string `json:"token,omitempty"`
}

type AmpConfig struct {
	// WebhookURL is the secret HTTPS URL of an Amp plugin webhook. Reads return
	// it encrypted; send that value back to keep it.
	WebhookURL string `json:"webhookUrl,omitempty"`
}

type DiscordConfig struct {
	// DiscordChannel is the channel to send the message to.
	DiscordChannel string `json:"discordChannel,omitempty"`
	// DiscordToken is the token to use for authentication.
	DiscordToken string `json:"discordToken,omitempty"`
}

type DiscordWebhookConfig struct {
	// DiscordWebhookURL is the URL to send the message to.
	DiscordWebhookURL string `json:"discordWebhookUrl,omitempty"`
}

type EmailConfig struct {
	// Emails to send the message to.
	Emails []string `json:"emails"`
}

type OpsGenieConfig struct {
	// APIKey is the API key to use for authentication.
	APIKey string `json:"apiKey,omitempty"`
	// IsEU indicates whether the OpsGenie instance is in the EU.
	IsEU bool `json:"isEU,omitempty"`
}

type PagerDutyConfig struct {
	// RoutingKey is the routing key to use for authentication.
	RoutingKey string `json:"routingKey,omitempty"`
	// Token is the token required to access private resources in
	// Pager Duty
	Token string `json:"token,omitempty"`
}

type SlackConfig struct {
	// SlackChannel is the channel to send the message to.
	SlackURL string `json:"slackUrl,omitempty"`
}

type WebhookConfig struct {
	// URL is the URL to send the message to.
	URL string `json:"url,omitempty"`
}

type MicrosoftTeams struct {
	// URL is the URL to send the message to.
	URL string `json:"microsoftTeamsUrl,omitempty"`
}

type CustomWebhook struct {
	// URL is the destination URL for the webhook.
	URL string
	// Headers is a map of header keys and values to include in the webhook request.
	Headers map[string]string
	// SecretHeaders are headers with sensitive values, such as tokens. Reads
	// return the values encrypted; send them back to keep them.
	SecretHeaders map[string]string `json:"secretHeaders,omitempty"`
	// Body is the body of the webhook request.
	Body string
}

// Axiom API Reference: /v2/notifiers
type NotifiersService service

// List all available notifiers.
func (s *NotifiersService) List(ctx context.Context) ([]*Notifier, error) {
	ctx, span := s.client.trace(ctx, "Notifiers.List")
	defer span.End()

	var res []*Notifier
	if err := s.client.Call(ctx, http.MethodGet, s.basePath, nil, &res); err != nil {
		return nil, spanError(span, err)
	}

	return res, nil
}

// Get a notifier by id.
func (s *NotifiersService) Get(ctx context.Context, id string) (*Notifier, error) {
	ctx, span := s.client.trace(ctx, "Notifiers.Get", trace.WithAttributes(
		attribute.String("axiom.notifier_id", id),
	))
	defer span.End()

	path, err := url.JoinPath(s.basePath, id)
	if err != nil {
		return nil, spanError(span, err)
	}

	var res Notifier
	if err := s.client.Call(ctx, http.MethodGet, path, nil, &res); err != nil {
		return nil, spanError(span, err)
	}

	return &res, nil
}

// Create a notifier with the given properties.
func (s *NotifiersService) Create(ctx context.Context, req Notifier) (*Notifier, error) {
	ctx, span := s.client.trace(ctx, "Notifiers.Create", trace.WithAttributes(
		attribute.String("axiom.param.name", req.Name),
	))
	defer span.End()

	var res Notifier
	if err := s.client.Call(ctx, http.MethodPost, s.basePath, req, &res); err != nil {
		return nil, spanError(span, err)
	}

	return &res, nil
}

// Update the notifier identified by the given id with the given properties.
func (s *NotifiersService) Update(ctx context.Context, id string, req Notifier) (*Notifier, error) {
	ctx, span := s.client.trace(ctx, "Notifiers.Update", trace.WithAttributes(
		attribute.String("axiom.notifier_id", id),
	))
	defer span.End()

	path, err := url.JoinPath(s.basePath, id)
	if err != nil {
		return nil, spanError(span, err)
	}

	var res Notifier
	if err := s.client.Call(ctx, http.MethodPut, path, req, &res); err != nil {
		return nil, spanError(span, err)
	}

	return &res, nil
}

// Delete the notifier identified by the given id.
func (s *NotifiersService) Delete(ctx context.Context, id string) error {
	ctx, span := s.client.trace(ctx, "Notifiers.Delete", trace.WithAttributes(
		attribute.String("axiom.notifier_id", id),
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
