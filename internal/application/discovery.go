package application

import (
	"log/slog"
	"os"
)

type Discovery struct {
	logger *slog.Logger
}

func NewDiscovery() *Discovery {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})

	return &Discovery{
		logger: slog.New(handler),
	}
}

func (d *Discovery) Start() {
	d.logger.Info("Starting discovery")
}
