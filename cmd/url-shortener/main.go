package main

import (

	"log/slog"
	"os"

	"github.com/virsi/shortly/cmd/internal/config"
)

const (
	envLocal = "local"
	envDevelopment = "development"
	envProduction = "production"
)


func main() {
	cfg := config.MustLoadConfig()
	//fmt.Println(cfg)
	log := setupLogger(cfg.Env)

	log.Info("Starting in ", slog.String("env", cfg.Env))
	log.Debug("debug")

}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case envLocal:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envDevelopment:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envProduction:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}

	return log
}
