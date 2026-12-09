package routes_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zeus-monitoring/backend/internal/controllers"
	"github.com/zeus-monitoring/backend/internal/routes"
)

func TestHealthRoute(t *testing.T) {
	mux := http.NewServeMux()
	healthCtrl := controllers.NewHealthController(nil)
	routes.Register(mux, healthCtrl)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode json: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status=ok, got %q", body["status"])
	}
	if body["database"] != "not_configured" {
		t.Fatalf("expected database=not_configured, got %q", body["database"])
	}
}
