package http

import "github.com/labstack/echo"

type HttpRouter interface {
	SetupRoutes(e *echo.Echo)
}