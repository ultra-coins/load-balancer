// Command speaker advertises the VIP over BGP while the envoy in the same Pod
// is healthy.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/appare45/load-balancer/internal/conf"
	"github.com/appare45/load-balancer/internal/speaker"
)

func main() {
	if err := run(); err != nil {
		slog.Error("speaker stopped", "err", err)
		os.Exit(1)
	}
}

// run advertises the VIP until SIGINT or SIGTERM, then withdraws it and stops
// BGP.
func run() error {
	c, err := conf.NewSpeakerConf()
	if err != nil {
		return err
	}
	peers, err := conf.LoadSpeakerPeers(conf.SpeakerPeersFile)
	if err != nil {
		return err
	}
	peer, err := conf.SelectSpeakerPeer(peers, c.Zone, c.HostIP)
	if err != nil {
		return err
	}
	slog.Info("selected peer", "zone", c.Zone, "peer", peer.Address, "peerAsn", peer.PeerASN,
		"localAsn", peer.LocalASN, "hostIP", c.HostIP, "vip", c.VIP)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	b, err := speaker.StartBGP(ctx, speaker.BGPConf{
		HostIP: c.HostIP, VIP: c.VIP, Peer: peer,
	})
	if err != nil {
		return err
	}

	speaker.NewController(speaker.NewChecker(c.Health).Check, b, c.Health).Run(ctx)

	stopCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return b.Stop(stopCtx)
}
