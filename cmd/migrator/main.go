package main

import (
	"Ozon/internal/config"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	cfg, err := config.InitConfig()
	if err != nil {
		slog.Error("config init failed", "err", err)
		os.Exit(1)
	}

	var action string
	flag.StringVar(&action, "action", "up", "Migration action: up or down")
	flag.Parse()

	dbURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)

	m, err := migrate.New("file://./migrations", dbURL)
	if err != nil {
		slog.Error("migrate init failed", "err", err)
		os.Exit(1)
	}

	switch action {
	case "up":
		if err := m.Up(); err != nil {
			if errors.Is(err, migrate.ErrNoChange) {
				slog.Info("no migrations to apply")
				return
			}
			slog.Error("migrate up failed", "err", err)
			os.Exit(1)
		}
		slog.Info("migrations applied")

	case "down":
		if err := m.Steps(-1); err != nil {
			if errors.Is(err, migrate.ErrNoChange) {
				slog.Info("no migrations to rollback")
				return
			}
			slog.Error("migrate down failed", "err", err)
			os.Exit(1)
		}
		slog.Info("rolled back 1 migration")

	default:
		slog.Error("unknown action, use 'up' or 'down'")
		os.Exit(1)
	}
}
