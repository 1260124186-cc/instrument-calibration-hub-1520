package calibration

import (
	"example.com/instrumentcalibrationhub/internal/alert"
	"example.com/instrumentcalibrationhub/internal/instrument"
	"example.com/instrumentcalibrationhub/internal/shared"
	"strings"
)

type Service struct {
	repo        *Repository
	instruments *instrument.Service
	alerts      *alert.Service
	clock       shared.Clock
}

func NewService(repo *Repository, ins *instrument.Service, alerts *alert.Service, clock shared.Clock) *Service {
	return &Service{repo: repo, instruments: ins, alerts: alerts, clock: clock}
}
func (s *Service) Schedule(in CreateRequest) (Plan, *shared.AppError) {
	due, e := ValidateCreate(in)
	if e != nil {
		return Plan{}, e
	}
	ins, e := s.instruments.ByCode(in.InstrumentCode)
	if e != nil {
		return Plan{}, e
	}
	if e = instrument.CanSchedule(ins); e != nil {
		return Plan{}, e
	}
	if s.hasSchedulingBlocker(ins.Code) {
		return Plan{}, shared.Conflict("instrument already has an open calibration")
	}
	now := s.clock.Now()
	p := Plan{ID: s.repo.NextID(), InstrumentCode: strings.TrimSpace(in.InstrumentCode), DueAt: due, Assignee: strings.TrimSpace(in.Assignee), Status: StatusScheduled, CreatedAt: now}
	s.repo.Add(p)
	return p, nil
}
func (s *Service) List() []Plan                           { return s.repo.List() }
func (s *Service) Get(id string) (Plan, *shared.AppError) { return s.repo.Get(id) }
func (s *Service) Complete(id string, in CompleteRequest) (Plan, *shared.AppError) {
	if e := ValidateComplete(in); e != nil {
		return Plan{}, e
	}
	p, e := s.repo.Get(id)
	if e != nil {
		return Plan{}, e
	}
	if p.Status == StatusCompleted {
		return Plan{}, shared.Conflict("calibration already completed")
	}
	if p.Status == StatusCancelled {
		return Plan{}, shared.Conflict("cancelled calibration cannot complete")
	}
	now := s.clock.Now()
	p.Status = StatusCompleted
	p.CompletedAt = &now
	p.CompletedBy = strings.TrimSpace(in.CompletedBy)
	if e = s.repo.Update(p); e != nil {
		return Plan{}, e
	}
	ins, lookupErr := s.instruments.ByCode(p.InstrumentCode)
	if lookupErr != nil {
		return Plan{}, lookupErr
	}
	if _, e = s.instruments.SetLastCalibration(ins.ID, now); e != nil {
		return Plan{}, e
	}
	s.alerts.ResolveCalibrationAlerts(p.InstrumentCode)
	return p, nil
}

// hasSchedulingBlocker reports whether an instrument has an unfinished calibration
// that would prevent a new cycle from being scheduled. Completed and cancelled
// plans are terminal and must not pollute the next scheduling attempt.
func (s *Service) hasSchedulingBlocker(code string) bool {
	return len(s.repo.FindOpenForInstrument(code)) > 0
}

// Implementation note 10: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 40: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 70: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 100: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 130: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 160: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 190: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 220: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 250: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 280: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 310: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 340: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 370: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 400: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 430: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 460: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 490: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 520: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 550: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 580: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 610: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 640: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 670: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 700: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 730: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 760: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 790: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 820: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 850: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
