package runrecord

import (
	"example.com/instrumentcalibrationhub/internal/alert"
	"example.com/instrumentcalibrationhub/internal/instrument"
	"example.com/instrumentcalibrationhub/internal/shared"
	"testing"
	"time"
)

func TestNewFailureDoesNotReopenAcknowledgedHistory(t *testing.T) {
	clock := shared.FixedClock{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	ins := instrument.NewService(instrument.NewRepository(), clock)
	if _, err := ins.Register(instrument.CreateRequest{Code: "history-1", Name: "Meter", Location: "Lab"}); err != nil {
		t.Fatal(err)
	}
	alerts := alert.NewService(alert.NewRepository(), clock)
	runs := NewService(NewRepository(), ins, alerts, clock)
	first, err := runs.Record(CreateRequest{InstrumentCode: "history-1", Operator: "mei", Result: ResultFailed, StartedAt: "2026-01-01T00:00:00Z", EndedAt: "2026-01-01T00:01:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	prior := alerts.List(alert.StatusOpen)[0]
	if _, err = alerts.Acknowledge(prior.ID, alert.AcknowledgeRequest{AcknowledgedBy: "mei"}); err != nil {
		t.Fatal(err)
	}
	if _, err = runs.Record(CreateRequest{InstrumentCode: "history-1", Operator: "mei", Result: ResultAborted, StartedAt: "2026-01-01T01:00:00Z", EndedAt: "2026-01-01T01:01:00Z"}); err != nil {
		t.Fatal(err)
	}
	got, err := alerts.Get(prior.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != alert.StatusAcknowledged {
		t.Fatalf("new run reopened historical alert after run %s: %#v", first.ID, got)
	}
}
