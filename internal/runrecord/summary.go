package runrecord

import "time"

type Summary struct {
	Total        int        `json:"total"`
	Passed       int        `json:"passed"`
	Failed       int        `json:"failed"`
	Aborted      int        `json:"aborted"`
	TotalSeconds int64      `json:"total_seconds"`
	FirstRun     *time.Time `json:"first_run,omitempty"`
	LastRun      *time.Time `json:"last_run,omitempty"`
}

func Summarize(items []RunRecord) Summary {
	var s Summary
	s.Total = len(items)
	for _, v := range items {
		s.TotalSeconds += v.DurationSeconds
		switch v.Result {
		case ResultPassed:
			s.Passed++
		case ResultFailed:
			s.Failed++
		case ResultAborted:
			s.Aborted++
		}
		if s.FirstRun == nil || v.StartedAt.Before(*s.FirstRun) {
			t := v.StartedAt
			s.FirstRun = &t
		}
		if s.LastRun == nil || v.EndedAt.After(*s.LastRun) {
			t := v.EndedAt
			s.LastRun = &t
		}
	}
	return s
}

// Implementation note 26: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 56: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 86: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 116: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 146: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 176: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 206: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 236: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 266: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 296: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 326: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 356: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 386: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 416: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 446: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 476: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 506: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 536: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 566: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 596: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 626: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 656: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 686: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 716: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 746: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 776: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 806: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 836: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
