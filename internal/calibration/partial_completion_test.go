package calibration

import (
	"example.com/instrumentcalibrationhub/internal/alert"
	"example.com/instrumentcalibrationhub/internal/instrument"
	"example.com/instrumentcalibrationhub/internal/shared"
	"testing"
	"time"
)

func TestFailedInstrumentSyncDoesNotLeaveCompletedPlan(t *testing.T) {
	clock := shared.FixedClock{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	ins := instrument.NewService(instrument.NewRepository(), clock)
	item, err := ins.Register(instrument.CreateRequest{Code: "paused-1", Name: "Meter", Location: "Lab"})
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(NewRepository(), ins, alert.NewService(alert.NewRepository(), clock), clock)
	p, err := svc.Schedule(CreateRequest{InstrumentCode: item.Code, DueAt: "2027-02-01T00:00:00Z", Assignee: "mei"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ins.Update(item.ID, instrument.UpdateRequest{Name: item.Name, Location: item.Location, Status: instrument.StatusPaused}); err != nil {
		t.Fatal(err)
	}
	_, err = svc.Complete(p.ID, CompleteRequest{CompletedBy: "mei"})
	if err == nil {
		return
	}
	stored, getErr := svc.Get(p.ID)
	if getErr != nil {
		t.Fatal(getErr)
	}
	if stored.Status == StatusCompleted && stored.CompletedAt != nil {
		t.Fatalf("failed completion persisted terminal plan: %#v", stored)
	}
}
