package main

import (
	"context"

	"github.com/golangkorea/bloGO/internal/app"
	"github.com/golangkorea/bloGO/pkg/logger"
)

func main() {
	ctx := context.Background()

	application := app.NewApp(ctx)
	application.Run()

	logger.Info("hello golang korea")
}