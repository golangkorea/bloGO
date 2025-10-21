package debug

import "github.com/labstack/echo"

func (h *DebugHandler) SetupRoutes(e *echo.Echo) {
    e.GET("/debug/slow", h.Slow)
    e.POST("/debug/shutdown", h.Shutdown)
}