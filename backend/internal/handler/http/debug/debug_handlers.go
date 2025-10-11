package debug

import (
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo"
)

type DebugHandler struct{
    triggerShutdown func()
}

func onlyLocal(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		ip := net.ParseIP(c.RealIP())
		if ip != nil && ip.IsLoopback() {
			return next(c)
		}
		return echo.NewHTTPError(http.StatusNotFound)
	}
}

func NewDebugHandler(triggerShutdown func()) *DebugHandler {
    return &DebugHandler{triggerShutdown: triggerShutdown}
}

func (h *DebugHandler) SetupRoutes(e *echo.Echo) {
    e.GET("/debug/slow", h.Slow)
    e.POST("/debug/shutdown", h.Shutdown)
}

func (h *DebugHandler) Slow(c echo.Context) error {
    d := c.QueryParam("d")
    if d == "" {
        d = "5s"
    }
    dur, err := time.ParseDuration(d)
    if err != nil {
        return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid duration: " + d})
    }
    // Allow optional status override for demo
    statusStr := c.QueryParam("status")
    status := http.StatusOK
    if statusStr != "" {
        if code, convErr := strconv.Atoi(statusStr); convErr == nil {
            status = code
        }
    }
    time.Sleep(dur)
    return c.JSON(status, map[string]string{"message": "slow response", "duration": dur.String()})
}

func (h *DebugHandler) Shutdown(c echo.Context) error {
    if h.triggerShutdown != nil {
        go h.triggerShutdown()
    }
    return c.NoContent(http.StatusAccepted)
}


