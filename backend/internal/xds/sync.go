// Package xds serves envoy the snapshot built from the sites in the database.
package xds

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/envoyproxy/go-control-plane/pkg/cache/v3"

	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/route"
	"github.com/appare45/load-balancer/internal/snapshot"
)

// Syncer keeps the snapshot of c.NodeID in the cache in step with the sites.
type Syncer struct {
	conf  conf.XDSConf
	sites route.SiteReader
	cache cache.SnapshotCache

	version int
	last    *cache.Snapshot
}

// NewSyncer returns a Syncer that reads sites and sets snapshots in snapshotCache.
func NewSyncer(c conf.XDSConf, sites route.SiteReader, snapshotCache cache.SnapshotCache) *Syncer {
	return &Syncer{conf: c, sites: sites, cache: snapshotCache}
}

// Run syncs every c.PollInterval until ctx is canceled.
func (s *Syncer) Run(ctx context.Context) {
	ticker := time.NewTicker(s.conf.PollInterval)
	defer ticker.Stop()
	for {
		if err := s.Sync(ctx); err != nil {
			slog.Error("sync snapshot", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Sync builds the snapshot from the current sites and sets it under a new
// version if its resources differ from the last one set.
func (s *Syncer) Sync(ctx context.Context) error {
	sites, err := s.sites.ListSites()
	if err != nil {
		return fmt.Errorf("list sites: %w", err)
	}
	snap, rejected, err := snapshot.BuildSnapshot(s.conf, strconv.Itoa(s.version+1), sites)
	if err != nil {
		return fmt.Errorf("build snapshot: %w", err)
	}
	if s.last != nil && sameResources(s.last, snap) {
		return nil
	}
	if err := snap.Consistent(); err != nil {
		return fmt.Errorf("snapshot inconsistency: %w", err)
	}
	if err := s.cache.SetSnapshot(ctx, s.conf.NodeID, snap); err != nil {
		return fmt.Errorf("set snapshot: %w", err)
	}
	s.version++
	s.last = snap

	for _, r := range rejected {
		slog.Warn("site left out of snapshot", "err", r.Err)
	}
	slog.Info("snapshot updated", "version", s.version, "sites", len(sites)-len(rejected))
	return nil
}

// sameResources reports whether a and b hold equal resources under the same names.
func sameResources(a, b *cache.Snapshot) bool {
	for i := range a.Resources {
		x, y := a.Resources[i].Items, b.Resources[i].Items
		if len(x) != len(y) {
			return false
		}
		for name, r := range x {
			other, ok := y[name]
			if !ok || !proto.Equal(r.Resource, other.Resource) {
				return false
			}
		}
	}
	return true
}
