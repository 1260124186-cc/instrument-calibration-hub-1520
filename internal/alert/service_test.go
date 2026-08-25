package alert

import (
	"example.com/instrumentcalibrationhub/internal/shared"
	"testing"
	"time"
)

func TestAcknowledge(t *testing.T) {
	s := NewService(NewRepository(), shared.FixedClock{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	a, createErr := s.CreateForRun("r", "i", "failed")
	if createErr != nil {
		t.Fatal(createErr)
	}
	got, e := s.Acknowledge(a.ID, AcknowledgeRequest{AcknowledgedBy: "bob"})
	if e != nil || got.Status != StatusAcknowledged {
		t.Fatal(e)
	}
}
