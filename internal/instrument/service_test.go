package instrument

import (
	"example.com/instrumentcalibrationhub/internal/shared"
	"testing"
	"time"
)

func TestRegisterAndUpdate(t *testing.T) {
	s := NewService(NewRepository(), shared.FixedClock{Value: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)})
	i, e := s.Register(CreateRequest{Code: "x-1", Name: "Spectrometer", Location: "Lab A"})
	if e != nil || i.Status != StatusActive {
		t.Fatalf("register: %#v %#v", i, e)
	}
	u, e := s.Update(i.ID, UpdateRequest{Name: "Updated", Location: "Lab B", Status: StatusPaused})
	if e != nil || u.Status != StatusPaused {
		t.Fatalf("update: %#v %#v", u, e)
	}
}
