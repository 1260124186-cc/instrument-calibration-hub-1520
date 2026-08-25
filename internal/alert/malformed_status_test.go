package alert

import (
	"example.com/instrumentcalibrationhub/internal/shared"
	"testing"
	"time"
)

func TestAcknowledgeMalformedStoredStatusDoesNotPanic(t *testing.T) {
	repo := NewRepository()
	svc := NewService(repo, shared.FixedClock{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	if err := repo.Add(Alert{ID: "alt-legacy", Kind: KindRunFailure, InstrumentCode: "legacy", Status: Status("archived"), CreatedAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if got := recover(); got != nil {
			t.Fatalf("acknowledgement panicked: %v", got)
		}
	}()
	if _, err := svc.Acknowledge("alt-legacy", AcknowledgeRequest{AcknowledgedBy: "mei"}); err == nil {
		t.Fatal("malformed status should not be acknowledged")
	}
}
