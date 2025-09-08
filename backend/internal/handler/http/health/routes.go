package health

import "github.com/labstack/echo"


func (h *HealthHandler) SetupRoutes(e *echo.Echo) {
	e.GET("/health", h.Health)
}
