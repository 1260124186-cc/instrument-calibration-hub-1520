package calibration

import (
	"testing"
	"time"
)

func TestLifecycle(t *testing.T) {
	p := Plan{Status: StatusScheduled}
	q, e := Start(p, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if e != nil || q.Status != StatusInProgress {
		t.Fatal(e)
	}
}
