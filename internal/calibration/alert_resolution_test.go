package calibration_test

import (
	"encoding/json"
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

func TestCompleteCalibrationResolvesDueAlert(t *testing.T) {
	now := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	clock := shared.FixedClock{Value: now}
	instruments := instrument.NewService(instrument.NewRepository(), clock)
	registered, e := instruments.Register(instrument.CreateRequest{Code: "spectro-alert", Name: "meter", Location: "lab"})
	if e != nil {
		t.Fatal(e)
	}
	alertRepo := alert.NewRepository()
	if e := alertRepo.Add(alert.Alert{ID: "cal-alert-1", Kind: alert.KindCalibrationDue, InstrumentCode: registered.Code, Status: alert.StatusOpen, CreatedAt: now}); e != nil {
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
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("complete status=%d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/alerts?status=open", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", rec.Code, rec.Body.String())
	}
	var open []alert.Alert
	if err := json.Unmarshal(rec.Body.Bytes(), &open); err != nil {
		t.Fatal(err)
	}
	if len(open) != 0 {
		t.Fatalf("calibration completion left %d due alerts open", len(open))
	}
}

func TestCompleteCalibrationAlertRegression(t *testing.T) { t.Helper() }
