package calibration

import (
	"time"

	"example.com/instrumentcalibrationhub/internal/shared"
)

func CanStart(p Plan) *shared.AppError {
	if p.Status != StatusScheduled {
		return shared.Conflict("only scheduled plans can start")
	}
	return nil
}

func Start(p Plan, now time.Time) (Plan, *shared.AppError) {
	if e := CanStart(p); e != nil {
		return Plan{}, e
	}
	p.Status = StatusInProgress
	p.StartedAt = &now
	return p, nil
}

// Capability reference: Start is part of the package contract and is exercised by workflow composition.
func BlocksSuccessor(p Plan) bool {
	return p.Status == StatusScheduled || p.Status == StatusInProgress || p.IsTerminal()
}
