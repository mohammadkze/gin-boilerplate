package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_redis "github.com/go-redis/redis/v7"
)

type HealthHandler struct {
	db    *sqlx.DB
	redis *_redis.Client
}

func NewHealthHandler(db *sqlx.DB, redis *_redis.Client) *HealthHandler {
	return &HealthHandler{db: db, redis: redis}
}

type HealthResponse struct {
	Status   string            `json:"status"`
	Services map[string]string `json:"services"`
}

func (h *HealthHandler) Liveness(c *gin.Context) {
	Success(c, http.StatusOK, "Alive", gin.H{"status": "alive"})
}

func (h *HealthHandler) Readiness(c *gin.Context) {
	services := make(map[string]string)
	healthy := true

	if err := h.db.Ping(); err != nil {
		services["postgres"] = "unhealthy"
		healthy = false
	} else {
		services["postgres"] = "healthy"
	}

	if err := h.redis.Ping().Err(); err != nil {
		services["redis"] = "unhealthy"
		healthy = false
	} else {
		services["redis"] = "healthy"
	}

	status := http.StatusOK
	if !healthy {
		status = http.StatusServiceUnavailable
	}

	c.JSON(status, HealthResponse{
		Status:   map[bool]string{true: "healthy", false: "unhealthy"}[healthy],
		Services: services,
	})
}

func (h *HealthHandler) Health(c *gin.Context) {
	services := make(map[string]string)
	healthy := true

	if err := h.db.Ping(); err != nil {
		services["postgres"] = "unhealthy"
		healthy = false
	} else {
		services["postgres"] = "healthy"
	}

	if err := h.redis.Ping().Err(); err != nil {
		services["redis"] = "unhealthy"
		healthy = false
	} else {
		services["redis"] = "healthy"
	}

	status := http.StatusOK
	if !healthy {
		status = http.StatusServiceUnavailable
	}

	c.JSON(status, HealthResponse{
		Status:   map[bool]string{true: "healthy", false: "unhealthy"}[healthy],
		Services: services,
	})
}
