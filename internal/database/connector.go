package database

import (
	"context"
	"log/slog"

	"poc-reset-config/config"
)

// LogConnector stands in for a real connection pool. Replace Reconnect's body
// with opening a new pool, checking it, and swapping it in before closing old.
type LogConnector struct{ logger *slog.Logger }

func NewLogConnector(logger *slog.Logger) *LogConnector { return &LogConnector{logger: logger} }

func (c *LogConnector) Reconnect(_ context.Context, db config.DatabaseConfig) error {
	c.logger.Info("database reconnect requested",
		"driver", db.Driver,
		"host", db.Host,
		"port", db.Port,
		"database", db.Name,
		"user", db.User,
		"sslmode", db.SSLMode,
	)
	return nil
}
