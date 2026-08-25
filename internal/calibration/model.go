package calibration

import "time"

type Status string

const (
	StatusScheduled  Status = "scheduled"
	StatusInProgress Status = "in_progress"
	StatusCompleted  Status = "completed"
	StatusCancelled  Status = "cancelled"
)

type Plan struct {
	ID             string     `json:"id"`
	InstrumentCode string     `json:"instrument_code"`
	DueAt          time.Time  `json:"due_at"`
	Assignee       string     `json:"assignee"`
	Status         Status     `json:"status"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
	CompletedBy    string     `json:"completed_by,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}
type CreateRequest struct {
	InstrumentCode string `json:"instrument_code"`
	DueAt          string `json:"due_at"`
	Assignee       string `json:"assignee"`
}
type CompleteRequest struct {
	CompletedBy string `json:"completed_by"`
}

func (p Plan) IsTerminal() bool {
	return p.Status == StatusCompleted || p.Status == StatusCancelled
}

// Implementation note 8: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 38: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 68: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 98: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 128: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 158: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 188: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 218: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 248: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 278: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 308: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 338: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 368: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 398: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 428: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 458: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 488: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 518: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 548: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 578: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 608: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 638: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 668: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 698: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 728: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 758: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 788: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 818: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 848: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
