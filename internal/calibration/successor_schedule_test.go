package calibration

import (
	"example.com/instrumentcalibrationhub/internal/alert"
	"example.com/instrumentcalibrationhub/internal/instrument"
	"example.com/instrumentcalibrationhub/internal/shared"
	"testing"
	"time"
)

func TestCompletedPlanDoesNotBlockSuccessorSchedule(t *testing.T) {
	clock := shared.FixedClock{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	ins := instrument.NewService(instrument.NewRepository(), clock)
	if _, err := ins.Register(instrument.CreateRequest{Code: "cal-1", Name: "Meter", Location: "Lab"}); err != nil {
		t.Fatal(err)
	}
	svc := NewService(NewRepository(), ins, alert.NewService(alert.NewRepository(), clock), clock)
	first, err := svc.Schedule(CreateRequest{InstrumentCode: "cal-1", DueAt: "2027-02-01T00:00:00Z", Assignee: "mei"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Complete(first.ID, CompleteRequest{CompletedBy: "mei"}); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Schedule(CreateRequest{InstrumentCode: "cal-1", DueAt: "2027-03-01T00:00:00Z", Assignee: "mei"}); err != nil {
		t.Fatalf("completed plan blocked successor: %v", err)
	}
}
