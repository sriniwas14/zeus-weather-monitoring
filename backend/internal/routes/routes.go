package routes

import (
	"net/http"

	"github.com/zeus-monitoring/backend/internal/controllers"
)

// Register mounts all HTTP routes onto the provided ServeMux.
func Register(mux *http.ServeMux, healthCtrl *controllers.HealthController) {
	mux.HandleFunc("GET /health", healthCtrl.Check)
}
