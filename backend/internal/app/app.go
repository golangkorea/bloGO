package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"

	"github.com/golangkorea/bloGO/internal/handler/http/health"
	http "github.com/golangkorea/bloGO/internal/handler/http/interface"
	"github.com/golangkorea/bloGO/pkg/logger"
)

type App struct {
	ctx          context.Context
	cancel       context.CancelFunc

	echo         *echo.Echo

	httpHandlers []http.HttpRouter
}

func NewApp(ctx context.Context) *App {
	return &App{
		echo:         echo.New(),
		ctx:          ctx,
	}
}

func (a *App) Run() {
	a.injectDependency()
	a.preProcess()

	// Start Echo server
	go func() {
		e := a.echo
		e.Use(middleware.Recover())

		for _, handler := range a.httpHandlers {
			handler.SetupRoutes(e)
		}

		logger.Info("starting server on :5678...")
		if err := e.Start(":5678"); err != nil {
			logger.Error("failed to start server:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	logger.Info("waiting interrupt signal ...")
	<-quit

	a.postProcess()

	// shutdown echo server
	if err := a.echo.Shutdown(a.ctx); err != nil {
		logger.Error("failed to shutdown server:", err)
	}
}

func (a *App) preProcess() {
	logger.Info("preparing to start server...")
}

func (a *App) postProcess() {
	logger.Info("shutting down gracefully...")
	a.cancel()
}



func (a *App) injectDependency() {
	a.httpHandlers = []http.HttpRouter{
		health.NewHealthHandler(),
	}

	for _, handler := range a.httpHandlers {
		handler.SetupRoutes(a.echo)
	}
}