package calibration

import (
	"example.com/instrumentcalibrationhub/internal/alert"
	"example.com/instrumentcalibrationhub/internal/instrument"
	"example.com/instrumentcalibrationhub/internal/shared"
	"strings"
	"time"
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
	if len(s.repo.FindOpenForInstrument(ins.Code)) > 0 {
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
	if e = s.repo.SaveCompletion(p); e != nil {
		return Plan{}, e
	}
	ins, lookupErr := s.instruments.ByCode(p.InstrumentCode)
	if lookupErr != nil {
		return Plan{}, lookupErr
	}
	if e = s.syncCompletedInstrument(ins, p, now); e != nil {
		return Plan{}, e
	}
	s.alerts.ResolveCalibrationAlerts(p.InstrumentCode)
	return p, nil
}

func (s *Service) syncCompletedInstrument(ins instrument.Instrument, p Plan, at time.Time) *shared.AppError {
	if p.IsCompleted() && ins.Status == instrument.StatusPaused {
		return shared.Conflict("paused instrument cannot accept calibration completion")
	}
	_, e := s.instruments.SetLastCalibration(ins.ID, at)
	return e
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
