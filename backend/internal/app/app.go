package app

import (
	"context"
	nethttp "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo"
	"github.com/labstack/echo/middleware"

	"github.com/golangkorea/bloGO/internal/content"
	contenthandler "github.com/golangkorea/bloGO/internal/handler/http/content"
	dbg "github.com/golangkorea/bloGO/internal/handler/http/debug"
	"github.com/golangkorea/bloGO/internal/handler/http/health"
	httpiface "github.com/golangkorea/bloGO/internal/handler/http/interface"
	"github.com/golangkorea/bloGO/pkg/logger"
	"go.uber.org/atomic"
)

type App struct {
	ctx          context.Context
	cancel       context.CancelFunc

	echo         *echo.Echo

    httpHandlers []httpiface.HttpRouter

    readiness    *atomic.Bool
}

func NewApp(ctx context.Context) *App {
    derivedCtx, cancel := context.WithCancel(ctx)
    return &App{
        echo:         echo.New(),
        ctx:          derivedCtx,
        cancel:       cancel,
        readiness:    atomic.NewBool(false),
    }
}

func (a *App) Run() {
	a.injectDependency()
	a.preProcess()

	// Start Echo server
	go func() {
		e := a.echo
        e.Use(middleware.Logger())
        e.Use(middleware.Recover())
        e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
            return func(c echo.Context) error {
                if !a.readiness.Load() {
                    p := c.Request().URL.Path
                    if p != "/healthz" && p != "/readyz" {
                        logger.Info("readiness=false: reject new request", "path", p)
                        return c.NoContent(nethttp.StatusServiceUnavailable)
                    }
                }
                return next(c)
            }
        })

		for _, handler := range a.httpHandlers {
			handler.SetupRoutes(e)
		}

		logger.Info("starting server on :5678...")
        // mark readiness true just before starting to accept connections
        a.readiness.Store(true)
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
    a.readiness.Store(false)

	logger.Info("readiness=false: start drain window", "duration", "2s")
	time.Sleep(2 * time.Second)

    shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    if err := a.echo.Shutdown(shutdownCtx); err != nil {
		logger.Error("failed to shutdown server:", err)
	}

    // cancel application context after graceful shutdown completes
    a.cancel()
}

func (a *App) preProcess() {
	logger.Info("preparing to start server...")
}

func (a *App) postProcess() {
	logger.Info("shutting down gracefully...")
}



func (a *App) injectDependency() {
    // content store (best-effort; empty if no embedded content)
    var contentStore *content.Store
    if s, err := content.NewStore(); err == nil {
        contentStore = s
    }

    a.httpHandlers = []httpiface.HttpRouter{
        health.NewHealthHandler(a.readiness),
        dbg.NewDebugHandler(func(){
            p, _ := os.FindProcess(os.Getpid())
            _ = p.Signal(syscall.SIGTERM)
        }),
        contenthandler.NewContentHandler(contentStore),
    }
}