// Command xds is the xDS control plane that serves configuration to envoy.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/xds"
)

func main() {
	if err := run(); err != nil {
		slog.Error("xds stopped", "err", err)
		os.Exit(1)
	}
}

// run serves the snapshot to envoy and returns when the server stops.
func run() error {
	c, err := conf.NewXDSConf()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	slog.Info("xds started", "port", c.Port, "nodeID", c.NodeID)
	return xds.Run(ctx, *c, xds.GenerateSnapshot(*c))
}
