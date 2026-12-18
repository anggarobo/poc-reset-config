package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"poc-reset-config/config"
)

func TestConfigEndpointReadsCurrentValuesWithoutPassword(t *testing.T) {
	current := config.Config{
		App: config.AppConfig{Name: "service", LogLevel: "info"},
		Database: config.DatabaseConfig{
			Driver: "postgres", Host: "db-old", Port: 5432, Name: "app",
			User: "app-user", Password: "secret-value", SSLMode: "disable",
		},
	}
	handler := NewConfigHandler(func() config.Config { return current })

	read := func() string {
		t.Helper()
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/config", nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("GET /config status = %d, want %d", recorder.Code, http.StatusOK)
		}
		if got := recorder.Header().Get("Content-Type"); got != "application/json" {
			t.Fatalf("Content-Type = %q, want application/json", got)
		}
		return recorder.Body.String()
	}

	first := read()
	if !strings.Contains(first, `"host":"db-old"`) {
		t.Fatalf("initial response does not contain current host: %s", first)
	}
	if strings.Contains(first, "secret-value") || strings.Contains(first, `"password"`) {
		t.Fatalf("response must not contain database password: %s", first)
	}

	current.Database.Host = "db-new"
	second := read()
	if !strings.Contains(second, `"host":"db-new"`) {
		t.Fatalf("response did not reflect updated config: %s", second)
	}
}
