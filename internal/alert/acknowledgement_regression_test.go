package alert

import (
	"example.com/instrumentcalibrationhub/internal/shared"
	"testing"
	"time"
)

func TestSingleRunFailureAcknowledgementRegression(t *testing.T) {
	svc := NewService(NewRepository(), shared.FixedClock{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	created, err := svc.CreateForRun("run-regression", "scope-regression", "failed")
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Acknowledge(created.ID, AcknowledgeRequest{AcknowledgedBy: "mei"})
	if err != nil || got.Status != StatusAcknowledged {
		t.Fatalf("acknowledge run alert: %#v %v", got, err)
	}
}
