package gui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func serve(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestAPIStateReturnsSnapshot(t *testing.T) {
	recorder := serve(t, NewHandler(NewSession(0)), http.MethodGet, "/api/state", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
		t.Fatalf("Content-Type = %q", got)
	}
	var state State
	if err := json.Unmarshal(recorder.Body.Bytes(), &state); err != nil {
		t.Fatalf("decode state: %v", err)
	}
	if state.Status != StatusIdle {
		t.Fatalf("status = %q, want idle", state.Status)
	}
}

func TestAPIRejectsWrongMethodWithJSONError(t *testing.T) {
	recorder := serve(t, NewHandler(NewSession(0)), http.MethodPost, "/api/state", "{}")
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", recorder.Code)
	}
	if got := recorder.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("Allow = %q, want GET", got)
	}
	var body errorResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	if body.Error == "" {
		t.Fatal("empty error message")
	}
}

func TestAPICommandValidation(t *testing.T) {
	recorder := serve(t, NewHandler(NewSession(0)), http.MethodPost, "/api/command",
		`{"name":"anc","args":["bass"]}`)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}
}

func TestAPICommandWithoutDevice(t *testing.T) {
	recorder := serve(t, NewHandler(NewSession(0)), http.MethodPost, "/api/command",
		`{"name":"anc","args":["anc"]}`)
	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", recorder.Code)
	}
	var body errorResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	if body.Error != ErrNotConnected.Error() {
		t.Fatalf("error = %q, want %q", body.Error, ErrNotConnected)
	}
}

func TestAPIConnectValidation(t *testing.T) {
	recorder := serve(t, NewHandler(NewSession(0)), http.MethodPost, "/api/connect",
		`{"address":"","vendor":"standard"}`)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}
}

func TestAPIScanResultsEmpty(t *testing.T) {
	recorder := serve(t, NewHandler(NewSession(0)), http.MethodGet, "/api/scan/results", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	var results ScanResults
	if err := json.Unmarshal(recorder.Body.Bytes(), &results); err != nil {
		t.Fatalf("decode results: %v", err)
	}
	if results.Scanning || results.Devices == nil || len(results.Devices) != 0 {
		t.Fatalf("results = %+v", results)
	}
}
