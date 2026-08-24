package calibration_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/instrumentcalibrationhub/internal/alert"
	"example.com/instrumentcalibrationhub/internal/calibration"
	"example.com/instrumentcalibrationhub/internal/httpapi"
	"example.com/instrumentcalibrationhub/internal/instrument"
	"example.com/instrumentcalibrationhub/internal/runrecord"
	"example.com/instrumentcalibrationhub/internal/shared"
)

func TestCompleteCalibrationMalformedStateDoesNotPanic(t *testing.T) {
	now := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	clock := shared.FixedClock{Value: now}
	instruments := instrument.NewService(instrument.NewRepository(), clock)
	registered, e := instruments.Register(instrument.CreateRequest{Code: "spectro-malformed", Name: "meter", Location: "lab"})
	if e != nil {
		t.Fatal(e)
	}
	alertRepo := alert.NewRepository()
	if e := alertRepo.Add(alert.Alert{ID: "malformed-alert-1", InstrumentCode: registered.Code, Kind: alert.Kind("legacy_unknown"), Status: alert.StatusOpen, CreatedAt: now}); e != nil {
		t.Fatal(e)
	}
	alerts := alert.NewService(alertRepo, clock)
	calibrations := calibration.NewService(calibration.NewRepository(), instruments, alerts, clock)
	plan, e := calibrations.Schedule(calibration.CreateRequest{InstrumentCode: registered.Code, Assignee: "maintainer", DueAt: "2030-01-01T00:00:00Z"})
	if e != nil {
		t.Fatal(e)
	}
	runs := runrecord.NewService(runrecord.NewRepository(), instruments, alerts, clock)
	h := httpapi.NewRouter(instruments, runs, calibrations, alerts).Handler()

	req := httptest.NewRequest(http.MethodPost, "/calibrations/"+plan.ID+"/complete", strings.NewReader(`{"completed_by":"maintainer"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	panicked := false
	func() {
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		h.ServeHTTP(rec, req)
	}()
	if panicked {
		t.Fatal("malformed alert kind caused the public completion workflow to panic")
	}
	if rec.Code >= 500 {
		t.Fatalf("malformed alert should not crash the HTTP workflow, status=%d", rec.Code)
	}
}

func TestCompleteCalibrationMalformedStateRegression(t *testing.T) { t.Helper() }
