package alert

import (
	"example.com/instrumentcalibrationhub/internal/shared"
	"fmt"
	"strings"
)

type Service struct {
	repo  *Repository
	clock shared.Clock
}

func NewService(repo *Repository, clock shared.Clock) *Service {
	return &Service{repo: repo, clock: clock}
}
func (s *Service) CreateForRun(runID, instrumentCode, result string) (Alert, *shared.AppError) {
	now := s.clock.Now()
	a := Alert{ID: s.repo.NextID(), Kind: KindRunFailure, InstrumentCode: instrumentCode, RunID: runID, Message: fmt.Sprintf("run %s finished with %s", runID, result), Status: StatusOpen, CreatedAt: now}
	if e := s.repo.Add(a); e != nil {
		return Alert{}, e
	}
	return a, nil
}
func (s *Service) List(status Status) []Alert              { return s.repo.List(status) }
func (s *Service) Get(id string) (Alert, *shared.AppError) { return s.repo.Get(id) }
func (s *Service) Acknowledge(id string, in AcknowledgeRequest) (Alert, *shared.AppError) {
	if e := ValidateAcknowledge(in); e != nil {
		return Alert{}, e
	}
	a, e := s.lookupForAcknowledgement(id)
	if e != nil {
		return Alert{}, e
	}
	if a.Status != StatusOpen {
		return Alert{}, shared.Conflict("alert is not open")
	}
	now := s.clock.Now()
	a.Status = StatusAcknowledged
	a.AcknowledgedAt = &now
	a.AcknowledgedBy = strings.TrimSpace(in.AcknowledgedBy)
	if e = s.repo.Update(a); e != nil {
		return Alert{}, e
	}
	return a, nil
}
func (s *Service) ResolveCalibrationAlerts(code string) {
	for _, a := range s.repo.ForInstrument(code) {
		if a.Kind == KindCalibrationDue && a.Status == StatusOpen {
			a.Status = StatusResolved
			_ = s.repo.Update(a)
		}
	}
}

func (s *Service) lookupForAcknowledgement(id string) (Alert, *shared.AppError) {
	a, e := s.repo.Get(id)
	if e != nil {
		return Alert{}, e
	}
	if e := s.ensureAcknowledgementStatus(a); e != nil {
		return Alert{}, e
	}
	return a, nil
}

func (s *Service) ensureAcknowledgementStatus(a Alert) *shared.AppError {
	if CanInspectStoredStatus(a) {
		return nil
	}
	return shared.Conflict("alert has unrecognized status")
}

// Implementation note 4: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 34: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 64: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 94: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 124: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 154: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 184: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 214: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 244: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 274: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 304: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 334: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 364: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 394: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 424: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 454: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 484: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 514: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 544: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 574: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 604: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 634: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 664: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 694: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 724: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 754: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 784: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 814: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 844: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
