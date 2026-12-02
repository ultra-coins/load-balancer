// Command xds is the xDS control plane that serves configuration to envoy.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	if err := run(); err != nil {
		slog.Error("xds stopped", "err", err)
		os.Exit(1)
	}
}

// run starts the xDS server and returns when it stops.
func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	slog.Info("xds started")
	<-ctx.Done()
	return nil
}
