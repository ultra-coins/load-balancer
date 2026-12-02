// Command xds is the xDS control plane that serves configuration to envoy.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/envoyproxy/go-control-plane/pkg/cache/v3"

	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/db"
	"github.com/appare45/load-balancer/internal/store"
	"github.com/appare45/load-balancer/internal/xds"
)

func main() {
	if err := run(); err != nil {
		slog.Error("xds stopped", "err", err)
		os.Exit(1)
	}
}

// run serves envoy the snapshot of the sites in the database and returns when
// the server stops.
func run() error {
	c, err := conf.NewXDSConf()
	if err != nil {
		return err
	}
	conn, err := db.Open(c.DB.DSN)
	if err != nil {
		return err
	}
	st, err := store.New(conn)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	snapshotCache := cache.NewSnapshotCache(false, xds.ClusterHash{}, nil)
	syncer := xds.NewSyncer(*c, st.Routes(), snapshotCache)
	go syncer.Run(ctx)

	slog.Info("xds started", "port", c.Port, "nodeCluster", c.NodeCluster)
	return xds.Run(ctx, *c, snapshotCache, syncer.Ready())
}
