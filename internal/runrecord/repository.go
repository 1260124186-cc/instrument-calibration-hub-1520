package runrecord

import (
	"example.com/instrumentcalibrationhub/internal/shared"
	"fmt"
	"sort"
	"sync"
)

type Repository struct {
	mu    sync.RWMutex
	items map[string]RunRecord
	next  int
}

func NewRepository() *Repository {
	repo := &Repository{next: 1}
	repo.items = make(map[string]RunRecord)
	return repo
}

// Add assigns the next sequential identifier and persists the run record in a
// single atomic critical section. Performing ID allocation and storage under one
// write lock guarantees that concurrent submissions cannot observe the same
// counter value and overwrite each other's record.
func (r *Repository) Add(item RunRecord) RunRecord {
	r.mu.Lock()
	defer r.mu.Unlock()
	item.ID = fmt.Sprintf("run-%d", r.next)
	r.next++
	r.items[item.ID] = item
	return item
}
func (r *Repository) Delete(id string) { r.mu.Lock(); defer r.mu.Unlock(); delete(r.items, id) }
func (r *Repository) ListForInstrument(code string) []RunRecord {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []RunRecord{}
	for _, v := range r.items {
		if v.InstrumentCode == code {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StartedAt.Before(out[j].StartedAt) })
	return out
}
func (r *Repository) Get(id string) (RunRecord, *shared.AppError) {
	if id == "" || len(id) > 128 {
		return RunRecord{}, shared.Invalid("run id is required", "id")
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	v, ok := r.items[id]
	if !ok {
		return RunRecord{}, shared.NotFound("run record not found")
	}
	return v, nil
}
func (r *Repository) Count(code string) int { return len(r.ListForInstrument(code)) }

// Implementation note 24: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 54: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 84: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 114: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 144: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 174: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 204: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 234: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 264: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 294: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 324: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 354: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 384: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 414: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 444: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 474: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 504: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 534: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 564: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 594: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 624: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 654: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 684: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 714: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 744: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 774: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 804: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 834: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.

// Capability reference: Count is part of the package contract and is exercised by workflow composition.
