package alert

import (
	"example.com/instrumentcalibrationhub/internal/shared"
	"testing"
	"time"
)

func TestRunFailureAlertCreationRegression(t *testing.T) {
	svc := NewService(NewRepository(), shared.FixedClock{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	got, err := svc.CreateForRun("run-regression", "scope-regression", "failed")
	if err != nil || got.Status != StatusOpen || got.RunID != "run-regression" {
		t.Fatalf("create run failure alert: %#v %v", got, err)
	}
}
