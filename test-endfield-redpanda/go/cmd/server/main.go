package main

import (
	"log/slog"
	"main/internal/apps"
	"main/internal/config"
	"os"
)

func main() {
	cfg := config.MustLoad()

	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})

	logger := slog.New(handler)

	app := apps.NewApp(cfg, logger)

	app.Run()
}
