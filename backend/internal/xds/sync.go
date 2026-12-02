// Package xds serves envoy the snapshot built from the sites in the database.
package xds

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"slices"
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

	version string
}

// NewSyncer returns a Syncer that reads sites and sets snapshots in snapshotCache.
func NewSyncer(c conf.XDSConf, sites route.SiteReader, snapshotCache cache.SnapshotCache) *Syncer {
	return &Syncer{conf: c, sites: sites, cache: snapshotCache}
}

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
// the hash of its resources, unless that version is already set.
func (s *Syncer) Sync(ctx context.Context) error {
	sites, err := s.sites.ListSites(ctx)
	if err != nil {
		return fmt.Errorf("list sites: %w", err)
	}
	snap, rejected, err := snapshot.BuildSnapshot(s.conf, "", sites)
	if err != nil {
		return fmt.Errorf("build snapshot: %w", err)
	}
	if err := snap.Consistent(); err != nil {
		return fmt.Errorf("snapshot inconsistency: %w", err)
	}
	version, err := contentVersion(snap)
	if err != nil {
		return fmt.Errorf("version snapshot: %w", err)
	}
	if version == s.version {
		return nil
	}
	for i := range snap.Resources {
		if snap.Resources[i].Items != nil {
			snap.Resources[i].Version = version
		}
	}
	if err := s.cache.SetSnapshot(ctx, s.conf.NodeID, snap); err != nil {
		return fmt.Errorf("set snapshot: %w", err)
	}
	s.version = version

	for _, r := range rejected {
		slog.Warn("site left out of snapshot", "err", r.Err)
	}
	slog.Info("snapshot updated", "version", version, "sites", len(sites)-len(rejected))
	return nil
}

// contentVersion returns a version that is equal for snapshots with equal
// resources, including across restarts.
func contentVersion(snap *cache.Snapshot) (string, error) {
	h := sha256.New()
	opts := proto.MarshalOptions{Deterministic: true}
	for _, res := range snap.Resources {
		names := make([]string, 0, len(res.Items))
		for name := range res.Items {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			b, err := opts.Marshal(res.Items[name].Resource)
			if err != nil {
				return "", fmt.Errorf("marshal %s: %w", name, err)
			}
			fmt.Fprintf(h, "%d:%s:%d:", len(name), name, len(b))
			h.Write(b)
		}
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
