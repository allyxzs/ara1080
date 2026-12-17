package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1080"`) || !strings.Contains(rec.Body.String(), `"porta":10800`) {
		t.Fatal(rec.Body.String())
	}
}
func TestDemoAndMonitor(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "Aurora Tower") || !strings.Contains(rec.Body.String(), `"health_score":86.1`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	body := `{"building":"X","readings":[{"floor":3,"system":"power","value":95},{"floor":3,"system":"water","value":280}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/monitor", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"critical"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/monitor", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/monitor", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatal("GET monitor should 405")
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ARA 1080") {
		t.Fatal("page")
	}
}
