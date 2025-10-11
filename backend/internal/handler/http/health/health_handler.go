package health

import (
	"net/http"

	"github.com/labstack/echo"
	"go.uber.org/atomic"
)

type HealthHandler struct{
    ready *atomic.Bool
}

func NewHealthHandler(ready *atomic.Bool) *HealthHandler {
    return &HealthHandler{ready: ready}
}

func (h *HealthHandler) Health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "hello Golang Korea"})
}

func (h *HealthHandler) Liveness(c echo.Context) error {
    return c.NoContent(http.StatusOK)
}

func (h *HealthHandler) Readiness(c echo.Context) error {
    if h.ready != nil && h.ready.Load() {
        return c.NoContent(http.StatusOK)
    }
    return c.NoContent(http.StatusServiceUnavailable)
}