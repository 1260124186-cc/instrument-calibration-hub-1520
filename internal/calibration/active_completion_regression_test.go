package calibration

import (
	"example.com/instrumentcalibrationhub/internal/alert"
	"example.com/instrumentcalibrationhub/internal/instrument"
	"example.com/instrumentcalibrationhub/internal/shared"
	"testing"
	"time"
)

func TestActiveCompletionUpdatesInstrumentRegression(t *testing.T) {
	clock := shared.FixedClock{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	ins := instrument.NewService(instrument.NewRepository(), clock)
	item, err := ins.Register(instrument.CreateRequest{Code: "complete-regression", Name: "Meter", Location: "Lab"})
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(NewRepository(), ins, alert.NewService(alert.NewRepository(), clock), clock)
	plan, err := svc.Schedule(CreateRequest{InstrumentCode: item.Code, DueAt: "2027-02-01T00:00:00Z", Assignee: "mei"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Complete(plan.ID, CompleteRequest{CompletedBy: "mei"}); err != nil {
		t.Fatal(err)
	}
	stored, err := ins.ByCode(item.Code)
	if err != nil || stored.LastCalibrationAt == nil {
		t.Fatalf("instrument calibration timestamp: %#v %v", stored, err)
	}
}
