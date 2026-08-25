package runrecord

import (
	"example.com/instrumentcalibrationhub/internal/alert"
	"example.com/instrumentcalibrationhub/internal/instrument"
	"example.com/instrumentcalibrationhub/internal/shared"
	"testing"
	"time"
)

func TestExceptionalRunPersistsAfterSuccessfulAlert(t *testing.T) {
	clock := shared.FixedClock{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	instruments := instrument.NewService(instrument.NewRepository(), clock)
	if _, err := instruments.Register(instrument.CreateRequest{Code: "scope-1", Name: "Scope", Location: "Lab"}); err != nil {
		t.Fatal(err)
	}
	alerts := alert.NewService(alert.NewRepository(), clock)
	runs := NewService(NewRepository(), instruments, alerts, clock)
	item, err := runs.Record(CreateRequest{InstrumentCode: "scope-1", Operator: "ana", Result: ResultFailed, StartedAt: "2026-01-01T00:00:00Z", EndedAt: "2026-01-01T00:01:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	if got := runs.List("scope-1"); len(got) != 1 || got[0].ID != item.ID {
		t.Fatalf("successful run disappeared: %#v", got)
	}
	if got := alerts.List(alert.StatusOpen); len(got) != 1 || got[0].RunID != item.ID {
		t.Fatalf("missing linked alert: %#v", got)
	}
}
