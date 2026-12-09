// Package xds serves envoy the snapshot built from the sites in the database.
package xds

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/envoyproxy/go-control-plane/pkg/cache/v3"
	"github.com/envoyproxy/go-control-plane/pkg/resource/v3"

	"github.com/ultra-coins/load-balancer/servers/internal/conf"
	"github.com/ultra-coins/load-balancer/servers/internal/route"
	"github.com/ultra-coins/load-balancer/servers/internal/snapshot"
)

// Syncer keeps the snapshot of c.NodeCluster in the cache in step with the sites.
type Syncer struct {
	conf  conf.XDSConf
	sites route.SiteReader
	cache cache.SnapshotCache

	version string
	ready   chan struct{}
	once    sync.Once
}

// NewSyncer returns a Syncer that reads sites and sets snapshots in snapshotCache.
func NewSyncer(c conf.XDSConf, sites route.SiteReader, snapshotCache cache.SnapshotCache) *Syncer {
	return &Syncer{conf: c, sites: sites, cache: snapshotCache, ready: make(chan struct{})}
}

// Ready is closed once the first snapshot is set.
func (s *Syncer) Ready() <-chan struct{} { return s.ready }

// Run syncs every c.PollInterval until ctx is canceled. A sync that takes
// longer than c.PollInterval is abandoned.
func (s *Syncer) Run(ctx context.Context) {
	ticker := time.NewTicker(s.conf.PollInterval)
	defer ticker.Stop()
	for {
		syncCtx, cancel := context.WithTimeout(ctx, s.conf.PollInterval)
		if err := s.Sync(syncCtx); err != nil {
			slog.Error("sync snapshot", "err", err)
		}
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Sync builds the snapshot from the current sites and sets it, versioned by
// its content version, unless that version is already set.
func (s *Syncer) Sync(ctx context.Context) error {
	sites, err := s.sites.ListSites(ctx)
	if err != nil {
		return fmt.Errorf("list sites: %w", err)
	}
	snap, rejected, err := snapshot.BuildSnapshot(s.conf, sites)
	if err != nil {
		return fmt.Errorf("build snapshot: %w", err)
	}
	if err := snap.Consistent(); err != nil {
		return fmt.Errorf("snapshot inconsistency: %w", err)
	}
	version := snap.GetVersion(resource.ListenerType)
	if version == s.version {
		return nil
	}
	if err := s.cache.SetSnapshot(ctx, s.conf.NodeCluster, snap); err != nil {
		return fmt.Errorf("set snapshot: %w", err)
	}
	s.version = version
	s.once.Do(func() { close(s.ready) })

	for _, r := range rejected {
		slog.Warn("site left out of snapshot", "err", r.Err)
	}
	slog.Info("snapshot updated", "version", version, "sites", len(sites)-len(rejected))
	return nil
}
