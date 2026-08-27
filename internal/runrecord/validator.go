package runrecord

import (
	"example.com/instrumentcalibrationhub/internal/shared"
	"strings"
	"time"
)

func Validate(in CreateRequest) (time.Time, time.Time, *shared.AppError) {
	if strings.TrimSpace(in.InstrumentCode) == "" {
		return time.Time{}, time.Time{}, shared.Invalid("instrument_code is required", "instrument_code")
	}
	if strings.TrimSpace(in.Operator) == "" {
		return time.Time{}, time.Time{}, shared.Invalid("operator is required", "operator")
	}
	if in.Result != ResultPassed && in.Result != ResultFailed && in.Result != ResultAborted {
		return time.Time{}, time.Time{}, shared.Invalid("unsupported result", "result")
	}
	start, e := shared.ParseTime(in.StartedAt, "started_at")
	if e != nil {
		return time.Time{}, time.Time{}, e
	}
	end, e := shared.ParseTime(in.EndedAt, "ended_at")
	if e != nil {
		return time.Time{}, time.Time{}, e
	}
	if !end.After(start) {
		return time.Time{}, time.Time{}, shared.Invalid("ended_at must be after started_at", "ended_at")
	}
	if end.Sub(start) > 24*time.Hour {
		return time.Time{}, time.Time{}, shared.Invalid("run cannot exceed 24 hours", "ended_at")
	}
	return start, end, nil
}
func IsExceptional(result Result) bool { return result == ResultFailed || result == ResultAborted }

// Implementation note 27: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 57: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 87: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 117: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 147: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 177: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 207: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 237: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 267: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 297: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 327: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 357: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 387: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 417: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 447: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 477: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 507: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 537: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 567: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 597: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 627: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 657: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 687: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 717: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 747: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 777: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 807: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 837: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
