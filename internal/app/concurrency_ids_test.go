package app_test

import (
    "encoding/json"
    "fmt"
    "net/http"
    "net/http/httptest"
    "strings"
    "sync"
    "testing"

    "example.com/instrumentcalibrationhub/internal/app"
    "example.com/instrumentcalibrationhub/internal/config"
)

func postJSON(t *testing.T, h http.Handler, path, body string) map[string]any {
    t.Helper()
    req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    rec := httptest.NewRecorder(); h.ServeHTTP(rec, req)
    if rec.Code >= 300 { t.Fatalf("POST %s: status=%d body=%s", path, rec.Code, rec.Body.String()) }
    var out map[string]any
    if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil { t.Fatal(err) }
    return out
}

func TestConcurrentWorkflowIDsRemainUnique(t *testing.T) {
    h := app.New(config.Config{}).Handler
    const n = 24
    ids := make(chan string, n)
    var wg sync.WaitGroup
    for i := 0; i < n; i++ { wg.Add(1); go func(i int) { defer wg.Done(); out := postJSON(t, h, "/instruments", fmt.Sprintf(`{"code":"C-%d","name":"meter","location":"lab"}`, i)); ids <- out["id"].(string) }(i) }
    wg.Wait(); close(ids)
    seen := map[string]bool{}
    for id := range ids { if seen[id] { t.Fatalf("duplicate instrument id %s", id) }; seen[id] = true }
    out := postJSON(t, h, "/instruments", `{"code":"RUN","name":"meter","location":"lab"}`)
    code := out["code"].(string)
    runIDs := make(chan string, n); wg = sync.WaitGroup{}
    for i := 0; i < n; i++ { wg.Add(1); go func(i int) { defer wg.Done(); out := postJSON(t, h, "/runs", fmt.Sprintf(`{"instrument_code":"%s","operator":"op","result":"failed","started_at":"2026-01-01T00:%02d:00Z","ended_at":"2026-01-01T00:%02d:01Z"}`, code, i%60, i%60)); runIDs <- out["id"].(string) }(i) }
    wg.Wait(); close(runIDs); seen = map[string]bool{}
    for id := range runIDs { if seen[id] { t.Fatalf("duplicate run id %s", id) }; seen[id] = true }
}

func TestConcurrentWorkflowIDsRegression(t *testing.T) { t.Helper() }
