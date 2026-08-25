package alert

import (
	"example.com/instrumentcalibrationhub/internal/shared"
	"testing"
	"time"
)

func TestKnownStoredAlertAcknowledgementRegression(t *testing.T) {
	svc := NewService(NewRepository(), shared.FixedClock{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	created, err := svc.CreateForRun("run-regression", "legacy-regression", "failed")
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Acknowledge(created.ID, AcknowledgeRequest{AcknowledgedBy: "mei"})
	if err != nil || got.Status != StatusAcknowledged {
		t.Fatalf("acknowledge known alert: %#v %v", got, err)
	}
}
