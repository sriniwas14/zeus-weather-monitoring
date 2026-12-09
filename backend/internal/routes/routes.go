package routes

import (
	"net/http"

	"github.com/zeus-monitoring/backend/internal/controllers"
)

// Register mounts all HTTP routes onto the provided ServeMux.
func Register(
	mux *http.ServeMux,
	healthCtrl *controllers.HealthController,
	devicesCtrl *controllers.DevicesController,
	liveCtrl *controllers.LiveController,
) {
	if healthCtrl != nil {
		mux.Handle("GET /health", withCORS(http.HandlerFunc(healthCtrl.Check)))
	}
	if devicesCtrl != nil {
		mux.Handle("GET /devices", withCORS(http.HandlerFunc(devicesCtrl.ListDevices)))
		mux.Handle("GET /api/devices", withCORS(http.HandlerFunc(devicesCtrl.ListDevices)))
		mux.Handle("POST /devices/{id}/power", withCORS(http.HandlerFunc(devicesCtrl.SetPower)))
		mux.Handle("POST /api/devices/{id}/power", withCORS(http.HandlerFunc(devicesCtrl.SetPower)))
		mux.Handle("GET /readings", withCORS(http.HandlerFunc(devicesCtrl.ListReadings)))
		mux.Handle("GET /api/readings", withCORS(http.HandlerFunc(devicesCtrl.ListReadings)))
	}
	if liveCtrl != nil {
		mux.Handle("GET /live", withCORS(http.HandlerFunc(liveCtrl.Stream)))
		mux.Handle("GET /api/live", withCORS(http.HandlerFunc(liveCtrl.Stream)))
	}
	mux.Handle("OPTIONS /", withCORS(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})))
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
