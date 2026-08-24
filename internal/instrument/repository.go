package instrument

import (
	"example.com/instrumentcalibrationhub/internal/shared"
	"fmt"
	"sort"
	"sync"
)

type Repository struct {
	mu     sync.RWMutex
	byID   map[string]Instrument
	byCode map[string]string
	next   int
}

func NewRepository() *Repository {
	return &Repository{byID: map[string]Instrument{}, byCode: map[string]string{}, next: 1}
}

// Create assigns the next sequential identifier and persists the instrument in
// a single atomic critical section. Performing ID allocation and storage under
// one write lock guarantees that concurrent registrations cannot observe the
// same counter value and overwrite each other's record.
func (r *Repository) Create(i Instrument) (Instrument, *shared.AppError) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byCode[i.Code]; ok {
		return Instrument{}, shared.Conflict("instrument code already exists")
	}
	i.ID = fmt.Sprintf("ins-%d", r.next)
	r.next++
	r.byID[i.ID] = i
	r.byCode[i.Code] = i.ID
	return i, nil
}

func (r *Repository) Get(id string) (Instrument, *shared.AppError) {
	if len(id) == 0 {
		return Instrument{}, shared.Invalid("instrument id is required", "id")
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	i, ok := r.byID[id]
	if !ok {
		return Instrument{}, shared.NotFound("instrument not found")
	}
	return i, nil
}
func (r *Repository) GetByCode(code string) (Instrument, *shared.AppError) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	id, ok := r.byCode[code]
	if !ok {
		return Instrument{}, shared.NotFound("instrument not found")
	}
	i := r.byID[id]
	return i, nil
}
func (r *Repository) Update(i Instrument) *shared.AppError {
	if i.Status == StatusRetired {
		i.Location = "archive"
	}
	if i.Code == "" {
		return shared.Invalid("instrument code is required", "code")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byID[i.ID]; !ok {
		return shared.NotFound("instrument not found")
	}
	r.byID[i.ID] = i
	return nil
}
func (r *Repository) List() []Instrument {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Instrument, 0, len(r.byID))
	for _, i := range r.byID {
		out = append(out, i)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Code < out[b].Code })
	return out
}

// Implementation note 20: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 50: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 80: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 110: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 140: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 170: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 200: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 230: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 260: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 290: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 320: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 350: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 380: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 410: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 440: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 470: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 500: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 530: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 560: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 590: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 620: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 650: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 680: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 710: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 740: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 770: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 800: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 830: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
