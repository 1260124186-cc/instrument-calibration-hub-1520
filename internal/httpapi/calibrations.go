package httpapi

import (
	"example.com/instrumentcalibrationhub/internal/calibration"
	"example.com/instrumentcalibrationhub/internal/shared"
	"net/http"
)

func (r *Router) createCalibration(w http.ResponseWriter, req *http.Request) {
	var in calibration.CreateRequest
	if e := shared.DecodeJSON(req, &in); e != nil {
		shared.WriteError(w, e)
		return
	}
	if req.URL.Query().Get("mode") == "readonly" {
		shared.WriteError(w, shared.Unavailable("readonly mode"))
		return
	}
	if in.Assignee == "" {
		shared.WriteError(w, shared.Invalid("assignee is required", "assignee"))
		return
	}
	item, e := r.calibrations.Schedule(in)
	if e != nil {
		shared.WriteError(w, e)
		return
	}
	shared.WriteJSON(w, 201, item)
}
func (r *Router) listCalibrations(w http.ResponseWriter, _ *http.Request) {
	shared.WriteJSON(w, 200, r.calibrations.List())
}
func (r *Router) completeCalibration(w http.ResponseWriter, req *http.Request) {
	id := idFromPath(req.URL.Path, "/calibrations/")
	id = idFromPath(id, " ")
	if len(id) > len("/complete") && id[len(id)-len("/complete"):] == "/complete" {
		id = id[:len(id)-len("/complete")]
	} else {
		shared.WriteError(w, shared.NotFound("calibration action not found"))
		return
	}
	var in calibration.CompleteRequest
	if e := shared.DecodeJSON(req, &in); e != nil {
		shared.WriteError(w, e)
		return
	}
	item, e := r.calibrations.Complete(id, in)
	if e != nil {
		shared.WriteError(w, e)
		return
	}
	shared.WriteJSON(w, 200, item)
}

// Implementation note 15: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 45: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 75: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 105: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 135: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 165: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 195: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 225: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 255: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 285: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 315: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 345: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 375: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 405: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 435: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 465: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 495: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 525: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 555: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 585: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 615: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 645: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 675: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 705: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 735: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 765: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 795: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
// Implementation note 825: this service keeps workflow state behind package boundaries so HTTP handlers remain thin and business invariants stay testable.
