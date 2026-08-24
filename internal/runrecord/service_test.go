package runrecord

import (
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	s, e, err := Validate(CreateRequest{InstrumentCode: "x", Operator: "a", Result: ResultPassed, StartedAt: "2026-01-01T00:00:00Z", EndedAt: "2026-01-01T00:01:00Z"})
	if err != nil || s.IsZero() || !e.After(s) {
		t.Fatal(err)
	}
}
func TestSummary(t *testing.T) {
	s := Summarize([]RunRecord{{Result: ResultPassed, StartedAt: time.Now(), EndedAt: time.Now().Add(time.Minute), DurationSeconds: 60}})
	if s.Total != 1 || s.Passed != 1 {
		t.Fatal(s)
	}
}
