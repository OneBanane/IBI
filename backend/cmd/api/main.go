package main

import (
	"time"

	"github.com/OneBanane/IBI/backend/internal/config"
	"github.com/OneBanane/IBI/backend/internal/logging"

	"log/slog"
)

func main() {
	// Config upload
	cfg := config.MustLoad()

	// Setup logger
	log := logging.SetupNewLogger(cfg.Env)

	// Test message
	log.Info(
		"starting app",
		slog.String("env", cfg.Env),
	)

	// TODO: запустить сервер
	for {
		log.Info(
			"One more message...",
		)
		time.Sleep(5 * time.Second)
	}
}
