package api

import "main/internal/config"

type App struct {
	Config *config.Config
}

func NewApp() *App {
	cfg := config.MustLoad()

	return &App{
		Config: cfg,
	}
}
