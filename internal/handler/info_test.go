package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInfoEndpointReturnsAppAndBuildInfo(t *testing.T) {
	info := BuildInfo{Commit: "abc123", Version: "1.2.3", BuildID: "build-42", BuildDate: "2026-12-18"}
	info.App.Name = "sample-service"
	handler := NewInfoHandler(func() string { return "sample-service" }, info)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
	var got BuildInfo
	if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.App.Name != "sample-service" || got.Commit != "abc123" || got.Version != "1.2.3" || got.BuildID != "build-42" || got.BuildDate != "2026-12-18" {
		t.Fatalf("unexpected response: %+v", got)
	}
}

func TestInfoEndpointIsOnlyAvailableAtRoot(t *testing.T) {
	handler := NewInfoHandler(func() string { return "sample-service" }, BuildInfo{})
	for _, path := range []string{"/config", "/healthcheck"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want %d", path, recorder.Code, http.StatusNotFound)
		}
	}
}
