package main

import (
	"github.com/OneBanane/IBI/backend/internal/config"
	"github.com/OneBanane/IBI/backend/internal/logging"

	"log/slog"
)

func main() {
	cfg := config.MustLoad()

	log := logging.SetupNewLogger(cfg.Env)

	log.Info(
		"starting app",
		slog.String("env", cfg.Env),
	)

	// TODO: запустить сервер
	for {
	}
}
