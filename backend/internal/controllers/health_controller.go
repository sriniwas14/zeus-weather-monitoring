package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/zeus-monitoring/backend/internal/utils"
)

// HealthController handles service and database health checks.
type HealthController struct {
	db *pgxpool.Pool
}

// NewHealthController constructs a HealthController.
func NewHealthController(db *pgxpool.Pool) *HealthController {
	return &HealthController{db: db}
}

// Check reports service health and TimescaleDB connectivity.
func (c *HealthController) Check(w http.ResponseWriter, r *http.Request) {
	status := map[string]string{
		"status":   "ok",
		"database": "not_configured",
	}

	if c.db != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := c.db.Ping(ctx); err != nil {
			utils.WriteError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		status["database"] = "ok"
	}

	utils.WriteJSON(w, http.StatusOK, status)
}
