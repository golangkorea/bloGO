package health

import "github.com/labstack/echo"


func (h *HealthHandler) SetupRoutes(e *echo.Echo) {
    e.GET("/health", h.Health)
    e.GET("/healthz", h.Liveness)
    e.GET("/readyz", h.Readiness)
}
