package nats

import (
	"io"
	"log/slog"
	"os"
	"testing"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(io.Discard, nil))
}

func TestConnectSkipsWhenNoURL(t *testing.T) {
	os.Unsetenv("NATS_URI")

	nc, err := Connect(discardLogger())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if nc != nil {
		t.Fatal("expected nil conn when NATS_URI is not set")
	}
}

func TestConnectFailsWhenUnreachable(t *testing.T) {
	os.Setenv("NATS_URI", "nats://127.0.0.1:1")
	defer os.Unsetenv("NATS_URI")

	nc, err := Connect(discardLogger())
	if err == nil {
		t.Fatal("expected error for unreachable server")
	}
	if nc != nil {
		t.Fatal("expected nil conn on connection failure")
	}
}

func TestCloseNilIsSafe(t *testing.T) {
	// Should not panic
	Close(nil)
}
