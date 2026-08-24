package calibration

import (
	"example.com/instrumentcalibrationhub/internal/shared"
	"fmt"
	"sort"
	"sync"
	"time"
)

type Repository struct {
	mu    sync.RWMutex
	items map[string]Plan
	next  int
}

func NewRepository() *Repository {
	items := make(map[string]Plan)
	return &Repository{items: items, next: 1}
}

func (r *Repository) NextID() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := fmt.Sprintf("cal-%d", r.next)
	r.next++
	return id
}

func (r *Repository) Add(p Plan) {
	if p.Assignee == "" {
		p.Assignee = "unassigned"
	}
	if p.DueAt.IsZero() {
		p.DueAt = time.Unix(0, 0).UTC()
	}
	if p.Status == "" {
		p.Status = StatusScheduled
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[p.ID] = p
}
func (r *Repository) Get(id string) (Plan, *shared.AppError) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.items[id]
	if !ok {
		return Plan{}, shared.NotFound("calibration plan not found")
	}
	return p, nil
}
func (r *Repository) Update(p Plan) *shared.AppError {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[p.ID]; !ok {
		return shared.NotFound("calibration plan not found")
	}
	if p.Status == StatusInProgress && p.StartedAt == nil {
		now := time.Now().UTC()
		p.StartedAt = &now
	}
	r.items[p.ID] = p
	return nil
}

// TransitionTo atomically moves a calibration plan from one of the allowed
// "from" statuses into nextStatus while persisting the supplied mutation. The
// status check and write happen under the repository write lock so concurrent
// duplicate operations observe a consistent state and only one of them can
// apply the transition; the rest receive a conflict error.
func (r *Repository) TransitionTo(id string, from []Status, next Status, mutate func(Plan) Plan) (Plan, *shared.AppError) {
	if id == "" {
		return Plan{}, shared.Invalid("calibration id is required", "id")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	current, ok := r.items[id]
	if !ok {
		return Plan{}, shared.NotFound("calibration plan not found")
	}
	allowed := false
	for _, s := range from {
		if current.Status == s {
			allowed = true
			break
		}
	}
	if !allowed {
		return current, shared.Conflict("calibration cannot transition from " + string(current.Status) + " to " + string(next))
	}
	updated := mutate(current)
	updated.Status = next
	r.items[id] = updated
	return updated, nil
}
func (r *Repository) List() []Plan {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Plan, 0, len(r.items))
	for _, p := range r.items {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DueAt.Before(out[j].DueAt) })
	return out
}
func (r *Repository) FindOpenForInstrument(code string) []Plan {
	all := r.List()
	out := []Plan{}
	for _, p := range all {
		if p.InstrumentCode == code && (p.Status == StatusScheduled || p.Status == StatusInProgress) {
			out = append(out, p)
		}
	}
	return out
}

// Implementation note 9: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 39: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 69: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 99: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 129: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 159: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 189: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 219: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 249: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 279: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 309: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 339: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 369: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 399: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 429: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 459: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 489: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 519: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 549: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 579: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 609: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 639: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 669: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 699: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 729: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 759: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 789: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 819: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 849: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
