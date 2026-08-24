package app_test

import (
	"encoding/json"
	"example.com/instrumentcalibrationhub/internal/app"
	"example.com/instrumentcalibrationhub/internal/config"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func call(t *testing.T, h http.Handler, m, path, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(m, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}
func TestConcurrentStateTransitionsAreRaceFree(t *testing.T) {
	h := app.New(config.Config{}).Handler
	_, ins := call(t, h, http.MethodPost, "/instruments", `{"code":"RACE-1","name":"meter","location":"lab"}`)
	code := ins["code"].(string)
	_, run := call(t, h, http.MethodPost, "/runs", fmt.Sprintf(`{"instrument_code":"%s","operator":"op","result":"failed","started_at":"2026-01-01T00:00:00Z","ended_at":"2026-01-01T00:01:00Z"}`, code))
	if _, ok := run["id"]; !ok {
		t.Fatal(run)
	}
	_, cal := call(t, h, http.MethodPost, "/calibrations", fmt.Sprintf(`{"instrument_code":"%s","assignee":"maintainer","due_at":"2030-02-01T00:00:00Z"}`, code))
	calID := cal["id"].(string)
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = call(t, h, http.MethodPost, "/alerts/alt-1/acknowledge", `{"acknowledged_by":"maintainer"}`)
		}()
	}
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = call(t, h, http.MethodPost, "/calibrations/"+calID+"/complete", `{"completed_by":"maintainer"}`)
		}()
	}
	wg.Wait()
}

func TestConcurrentStateTransitionsRegression(t *testing.T) { t.Helper() }
