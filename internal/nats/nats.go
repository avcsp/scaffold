package nats

import (
	"fmt"
	"log/slog"

	"scaffold/internal/config"

	natsgo "github.com/nats-io/nats.go"
)

var instance *natsgo.Conn

// Instance returns the NATS connection established by Connect.
// Returns nil if NATS_URI was not configured.
func Instance() *natsgo.Conn {
	return instance
}

// Connect opens a NATS connection if NATS_URI is set in the environment.
// Returns nil, nil if NATS_URI is not present (NATS is optional).
// Uses the scaffold logger for connection lifecycle events.
//
// Credentials go in the URI itself:
//   - nats://host:4222
//   - nats://user:pass@host:4222 (percent-encode special characters)
//   - nats://token@host:4222
//   - comma-separated for a cluster (each server carries its own credentials)
func Connect(log *slog.Logger) (*natsgo.Conn, error) {
	url := config.Getenv("NATS_URI", "")
	if url == "" {
		log.Info("NATS_URI not set, skipping NATS connection")
		return nil, nil
	}

	nc, err := natsgo.Connect(url, options(log)...)
	if err != nil {
		return nil, fmt.Errorf("nats connection failed: %w", err)
	}

	instance = nc
	log.Info("nats connected", "url", nc.ConnectedUrlRedacted())
	return nc, nil
}

// options builds the client options.
// Fails fast on the initial connect; reconnects indefinitely afterwards.
func options(log *slog.Logger) []natsgo.Option {
	opts := []natsgo.Option{
		natsgo.RetryOnFailedConnect(false),
		natsgo.MaxReconnects(-1),
		natsgo.DisconnectErrHandler(func(_ *natsgo.Conn, err error) {
			log.Warn("nats disconnected", "error", err)
		}),
		natsgo.ReconnectHandler(func(nc *natsgo.Conn) {
			log.Info("nats reconnected", "url", nc.ConnectedUrlRedacted())
		}),
		natsgo.ClosedHandler(func(_ *natsgo.Conn) {
			log.Info("nats connection closed")
		}),
		natsgo.ErrorHandler(func(_ *natsgo.Conn, sub *natsgo.Subscription, err error) {
			subject := ""
			if sub != nil {
				subject = sub.Subject
			}
			log.Error("nats error", "subject", subject, "error", err)
		}),
	}

	return opts
}

// Close drains the connection (flushing pending messages) and closes it.
// Safe to call with nil.
func Close(nc *natsgo.Conn) {
	if nc == nil {
		return
	}
	nc.Drain()
}
