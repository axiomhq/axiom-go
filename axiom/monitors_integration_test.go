package axiom_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/axiomhq/axiom-go/axiom"
)

// MonitorsTestSuite tests all methods of the Axiom Monitors API against a
// live deployment.
type MonitorsTestSuite struct {
	IntegrationTestSuite

	// Setup once per suite.
	datasetID string

	// Setup once per test.
	monitor *axiom.Monitor
}

func TestMonitorsTestSuite(t *testing.T) {
	suite.Run(t, new(MonitorsTestSuite))
}

func (s *MonitorsTestSuite) SetupSuite() {
	s.IntegrationTestSuite.SetupSuite()

	dataset, err := s.client.Datasets.Create(s.suiteCtx, axiom.DatasetCreateRequest{
		Name:        "test-axiom-go-monitors-" + datasetSuffix,
		Description: "This is a test dataset for monitors integration tests.",
	})
	s.Require().NoError(err)
	s.Require().NotNil(dataset)

	_, err = s.client.Datasets.IngestEvents(s.suiteCtx, dataset.ID, []axiom.Event{{"new": "event"}})
	s.Require().NoError(err)

	s.datasetID = dataset.ID
}

func (s *MonitorsTestSuite) TearDownSuite() {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(s.suiteCtx), time.Second*15)
	defer cancel()

	if s.datasetID != "" {
		err := s.client.Datasets.Delete(ctx, s.datasetID)
		s.NoError(err)
	}

	s.IntegrationTestSuite.TearDownSuite()
}

func (s *MonitorsTestSuite) SetupTest() {
	s.IntegrationTestSuite.SetupTest()

	var err error
	s.monitor, err = s.client.Monitors.Create(s.ctx, axiom.MonitorCreateRequest{
		Monitor: axiom.Monitor{
			AlertOnNoData:                false,
			APLQuery:                     fmt.Sprintf("['%s'] | summarize count()", s.datasetID),
			Description:                  "A test monitor",
			Interval:                     time.Minute,
			Name:                         "Test Monitor",
			Operator:                     axiom.BelowOrEqual,
			Range:                        time.Minute * 5,
			Threshold:                    1,
			Delay:                        time.Second * 10,
			NotifyEveryRun:               true,
			SkipResolved:                 false,
			IncludeChart:                 true,
			TriggerFromNRuns:             3,
			TriggerAfterNPositiveResults: 2,
		},
	})
	s.Require().NoError(err)
	s.Require().NotNil(s.monitor)
	s.Equal(time.Second*10, s.monitor.Delay)
	s.True(s.monitor.IncludeChart)
}

func (s *MonitorsTestSuite) TearDownTest() {
	// Teardown routines use their own context to avoid not being run at all
	// when the suite gets cancelled or times out.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(s.ctx), time.Second*15)
	defer cancel()

	if s.monitor != nil {
		err := s.client.Monitors.Delete(ctx, s.monitor.ID)
		s.NoError(err)
	}

	s.IntegrationTestSuite.TearDownTest()
}

// deleteMonitor deletes a monitor that a test created. TearDownTest deletes the suite's monitor.
func (s *MonitorsTestSuite) deleteMonitor(id string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(s.ctx), time.Second*15)
	defer cancel()

	s.NoError(s.client.Monitors.Delete(ctx, id))
}

func (s *MonitorsTestSuite) Test() {
	// Let's update the monitor.
	monitor, err := s.client.Monitors.Update(s.ctx, s.monitor.ID, axiom.MonitorUpdateRequest{
		Monitor: axiom.Monitor{
			AlertOnNoData: false,
			APLQuery:      fmt.Sprintf("['%s'] | summarize count()", s.datasetID),
			Description:   "A very good test monitor",
			DisabledUntil: time.Now().Add(time.Minute * 10),
			Interval:      time.Minute,
			Name:          "Test Monitor",
			Operator:      axiom.BelowOrEqual,
			Range:         time.Minute * 10,
			Threshold:     5,
		},
	})
	s.Require().NoError(err)
	s.Require().NotNil(monitor)
	s.False(monitor.IncludeChart, "omitting includeChart on update should disable it")

	s.monitor = monitor

	// Get the monitor and make sure it matches what we have updated it to.
	monitor, err = s.client.Monitors.Get(s.ctx, s.monitor.ID)
	s.Require().NoError(err)
	s.Require().NotNil(monitor)

	s.Equal(s.monitor, monitor)

	// List all monitors and make sure the created monitor is part of that list.
	monitors, err := s.client.Monitors.List(s.ctx)
	s.Require().NoError(err)
	s.Require().NotEmpty(monitors)

	s.Contains(monitors, s.monitor)
}

func (s *MonitorsTestSuite) TestCreateMatchMonitor() {
	// Create the monitor
	monitor, err := s.client.Monitors.Create(s.ctx, axiom.MonitorCreateRequest{
		Monitor: axiom.Monitor{
			AlertOnNoData: false,
			APLQuery:      fmt.Sprintf("['%s']", s.datasetID),
			Description:   "A very good test monitor",
			DisabledUntil: time.Now().Add(time.Minute * 10),
			Interval:      time.Minute,
			Name:          "Test Monitor",
			Operator:      axiom.BelowOrEqual,
			Range:         time.Minute * 10,
			Threshold:     5,
			Type:          axiom.MonitorTypeMatchEvent,
		},
	})
	s.Require().NoError(err)
	s.Require().NotNil(monitor)
	defer s.deleteMonitor(monitor.ID)
	s.Equal(axiom.MonitorTypeMatchEvent.String(), monitor.Type.String())
	s.Equal(false, monitor.Disabled)

	// Disable the match monitor
	monitor.Disabled = true
	updatedMonitor, err := s.client.Monitors.Update(s.ctx, monitor.ID, axiom.MonitorUpdateRequest{
		Monitor: *monitor,
	})
	s.Require().NoError(err)
	s.Require().NotNil(updatedMonitor)
	s.True(updatedMonitor.Disabled, "monitor should be disabled")

	// Verify the monitor is disabled
	monitor, err = s.client.Monitors.Get(s.ctx, monitor.ID)
	s.Require().NoError(err)
	s.Require().NotNil(monitor)
	s.True(monitor.Disabled, "monitor should be disabled")

	// Re-enable the match monitor
	monitor.Disabled = false
	updatedMonitor, err = s.client.Monitors.Update(s.ctx, monitor.ID, axiom.MonitorUpdateRequest{
		Monitor: *monitor,
	})
	s.Require().NoError(err)
	s.Require().NotNil(updatedMonitor)
	s.False(updatedMonitor.Disabled, "monitor should be enabled")

	// Verify the monitor is re-enabled
	monitor, err = s.client.Monitors.Get(s.ctx, monitor.ID)
	s.Require().NoError(err)
	s.Require().NotNil(monitor)
	s.False(monitor.Disabled, "monitor should be enabled")
}

func (s *MonitorsTestSuite) TestCreateAnomalyDetectionMonitor() {
	// Create the monitor
	monitor, err := s.client.Monitors.Create(s.ctx, axiom.MonitorCreateRequest{
		Monitor: axiom.Monitor{
			AlertOnNoData: false,
			APLQuery:      fmt.Sprintf("['%s'] | summarize count() by bin_auto(_time)", s.datasetID),
			Description:   "A very good test monitor",
			Interval:      time.Minute,
			Name:          "Test Monitor",
			Operator:      axiom.Below,
			Range:         time.Minute * 10,
			Tolerance:     5,
			CompareDays:   7,
			Type:          axiom.MonitorTypeAnomalyDetection,
		},
	})
	s.Require().NoError(err)
	s.Require().NotNil(monitor)
	defer s.deleteMonitor(monitor.ID)
	s.Equal(axiom.MonitorTypeAnomalyDetection.String(), monitor.Type.String())
}

func (s *MonitorsTestSuite) TestCreateNewValuesMonitor() {
	monitor, err := s.client.Monitors.Create(s.ctx, axiom.MonitorCreateRequest{
		Monitor: axiom.Monitor{
			APLQuery:     fmt.Sprintf("['%s'] | summarize count() by new", s.datasetID),
			Description:  "A new values test monitor",
			Interval:     time.Minute,
			Name:         "Test Monitor",
			Type:         axiom.MonitorTypeNewValues,
			TrackedValue: "new",
			LookbackDays: 14,
			BackfillDays: 7,
		},
	})
	if err != nil && strings.Contains(err.Error(), "not enabled for this organization") {
		s.T().Skip("new values monitors are not enabled for this organization")
	}
	s.Require().NoError(err)
	s.Require().NotNil(monitor)
	defer s.deleteMonitor(monitor.ID)
	s.Equal(axiom.MonitorTypeNewValues, monitor.Type)
	s.Equal("new", monitor.TrackedValue)
	s.EqualValues(14, monitor.LookbackDays)
	s.EqualValues(7, monitor.BackfillDays)

	monitor.LookbackDays = 30
	updated, err := s.client.Monitors.Update(s.ctx, monitor.ID, axiom.MonitorUpdateRequest{Monitor: *monitor})
	s.Require().NoError(err)
	s.Require().NotNil(updated)
	s.Equal(axiom.MonitorTypeNewValues, updated.Type, "an update keeps the type")
	s.EqualValues(30, updated.LookbackDays)

	got, err := s.client.Monitors.Get(s.ctx, monitor.ID)
	s.Require().NoError(err)
	s.Equal(axiom.MonitorTypeNewValues, got.Type)
	s.Equal("new", got.TrackedValue)
	s.EqualValues(30, got.LookbackDays)
	s.EqualValues(7, got.BackfillDays)
}

func (s *MonitorsTestSuite) TestCreateMonitorWithMPLQuery() {
	expectedQuery := fmt.Sprintf("`%s`:`my-metric` | align to 5s using avg", s.datasetID)
	monitor, err := s.client.Monitors.Create(s.ctx, axiom.MonitorCreateRequest{
		Monitor: axiom.Monitor{
			AlertOnNoData: false,
			MPLQuery:      expectedQuery,
			Description:   "A test monitor using mplQuery",
			Interval:      time.Minute,
			Name:          "Test MPL Monitor",
			Operator:      axiom.BelowOrEqual,
			Range:         time.Minute * 5,
			Threshold:     1,
		},
	})
	s.Require().NoError(err)
	s.Require().NotNil(monitor)
	s.Require().NotEmpty(monitor.ID)
	s.Equal(expectedQuery, monitor.APLQuery)
	s.Empty(monitor.MPLQuery)

	defer s.deleteMonitor(monitor.ID)

	got, err := s.client.Monitors.Get(s.ctx, monitor.ID)
	s.Require().NoError(err)
	s.Require().NotNil(got)
	s.Equal(monitor.ID, got.ID)
	s.Equal(expectedQuery, got.APLQuery)
	s.Empty(got.MPLQuery)
}

func (s *MonitorsTestSuite) TestMonitorQueryExclusivityValidation() {
	_, err := s.client.Monitors.Create(s.ctx, axiom.MonitorCreateRequest{
		Monitor: axiom.Monitor{
			APLQuery:  fmt.Sprintf("['%s'] | summarize count()", s.datasetID),
			MPLQuery:  fmt.Sprintf("`%s`:`my-metric` | align to 5s using avg", s.datasetID),
			Interval:  time.Minute,
			Name:      "Invalid Dual Query Monitor",
			Operator:  axiom.BelowOrEqual,
			Range:     time.Minute * 5,
			Threshold: 1,
		},
	})
	s.Require().EqualError(err, "aplQuery and mplQuery are mutually exclusive, provide only one")
}

func (s *MonitorsTestSuite) TestMessageTemplateAndAnnotations() {
	template := &axiom.MonitorMessageTemplate{
		Title: `{{.Name}} is {{.Action}}`,
		Body:  `Value **{{.Value}}** crossed {{.Threshold}}.`,
	}

	monitor := *s.monitor
	monitor.CreateAnnotations = true
	monitor.MessageTemplate = template
	updated, err := s.client.Monitors.Update(s.ctx, s.monitor.ID, axiom.MonitorUpdateRequest{Monitor: monitor})
	if err != nil && strings.Contains(err.Error(), "not enabled") {
		s.T().Skip("message templates are not enabled for this organization")
	}
	s.Require().NoError(err)
	s.True(updated.CreateAnnotations)
	s.Equal(template, updated.MessageTemplate)

	// A monitor read back and sent unchanged keeps both.
	got, err := s.client.Monitors.Get(s.ctx, s.monitor.ID)
	s.Require().NoError(err)
	s.True(got.CreateAnnotations)
	s.Equal(template, got.MessageTemplate)
	s.NotNil(got.LabelNames, "the server always returns labelNames")

	got.Description = "kept template"
	updated, err = s.client.Monitors.Update(s.ctx, s.monitor.ID, axiom.MonitorUpdateRequest{Monitor: *got})
	s.Require().NoError(err)
	s.Equal(template, updated.MessageTemplate)
	s.True(updated.CreateAnnotations)

	// Leaving them out removes them.
	updated.MessageTemplate = nil
	updated.CreateAnnotations = false
	updated, err = s.client.Monitors.Update(s.ctx, s.monitor.ID, axiom.MonitorUpdateRequest{Monitor: *updated})
	s.Require().NoError(err)
	s.Nil(updated.MessageTemplate)
	s.False(updated.CreateAnnotations)

	s.monitor = updated
}

func (s *MonitorsTestSuite) TestHistory() {
	end := time.Now()
	start := end.Add(-time.Hour)

	items, err := s.client.Monitors.History(s.ctx, s.monitor.ID, start, end, axiom.MonitorHistoryKindNotification, axiom.MonitorHistoryKindRun)
	s.Require().NoError(err)
	for _, item := range items {
		s.Equal(s.monitor.ID, item.MonitorID)
		if item.Kind == axiom.MonitorHistoryKindRun {
			s.Require().NotNil(item.Run)
			s.NotEmpty(item.Run.ID)
		}
	}

	_, err = s.client.Monitors.History(s.ctx, s.monitor.ID, end, start)
	s.Error(err, "an end before the start is rejected")
}
