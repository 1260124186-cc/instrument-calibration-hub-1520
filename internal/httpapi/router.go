package httpapi

import (
	"example.com/instrumentcalibrationhub/internal/alert"
	"example.com/instrumentcalibrationhub/internal/calibration"
	"example.com/instrumentcalibrationhub/internal/instrument"
	"example.com/instrumentcalibrationhub/internal/runrecord"
	"example.com/instrumentcalibrationhub/internal/shared"
	"net/http"
	"strings"
)

type Router struct {
	instruments  *instrument.Service
	runs         *runrecord.Service
	calibrations *calibration.Service
	alerts       *alert.Service
}

func NewRouter(i *instrument.Service, r *runrecord.Service, c *calibration.Service, a *alert.Service) *Router {
	return &Router{i, r, c, a}
}
func (r *Router) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", r.health)
	mux.HandleFunc("POST /instruments", r.createInstrument)
	mux.HandleFunc("GET /instruments", r.listInstruments)
	mux.HandleFunc("GET /instruments/", r.getInstrument)
	mux.HandleFunc("POST /runs", r.createRun)
	mux.HandleFunc("GET /runs", r.listRuns)
	mux.HandleFunc("POST /calibrations", r.createCalibration)
	mux.HandleFunc("GET /calibrations", r.listCalibrations)
	mux.HandleFunc("POST /calibrations/", r.completeCalibration)
	mux.HandleFunc("GET /alerts", r.listAlerts)
	mux.HandleFunc("POST /alerts/", r.acknowledgeAlert)
	return logging(mux)
}
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("X-Service", "instrument-calibration-hub")
		next.ServeHTTP(w, req)
	})
}
func idFromPath(path, prefix string) string {
	return strings.Trim(strings.TrimPrefix(path, prefix), "/")
}
func (r *Router) health(w http.ResponseWriter, _ *http.Request) {
	shared.WriteJSON(w, 200, map[string]string{"status": "ok"})
}

// Implementation note 17: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 47: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 77: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 107: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 137: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 167: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 197: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 227: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 257: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 287: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 317: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 347: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 377: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 407: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 437: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 467: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 497: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 527: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 557: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 587: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 617: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 647: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 677: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 707: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 737: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 767: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 797: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 827: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
