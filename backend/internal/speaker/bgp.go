package speaker

import (
	"context"
	"fmt"
	"log/slog"
	"net/netip"
	"time"

	"github.com/osrg/gobgp/v4/api"
	"github.com/osrg/gobgp/v4/pkg/apiutil"
	"github.com/osrg/gobgp/v4/pkg/packet/bgp"
	"github.com/osrg/gobgp/v4/pkg/server"

	"github.com/appare45/load-balancer/internal/conf"
)

// multihopTTL covers the extra hop through the node.
const multihopTTL = 2

// BGP is an embedded GoBGP server that advertises VIP/32 to one router.
type BGP struct {
	srv      *server.BgpServer
	path     *apiutil.Path
	hasRoute bool
}

// BGPConf is what StartBGP needs to open a session.
type BGPConf struct {
	HostIP netip.Addr
	VIP    netip.Addr
	Peer   conf.SpeakerPeer
	// peerPort overrides the router's TCP port for tests; 0 means 179.
	peerPort uint32
}

// StartBGP starts the server and connects to the peer. It advertises nothing
// until Announce.
func StartBGP(ctx context.Context, c BGPConf) (*BGP, error) {
	srv := server.NewBgpServer(server.LoggerOption(slog.Default(), &slog.LevelVar{}))
	go srv.Serve()

	if err := srv.StartBgp(ctx, &api.StartBgpRequest{Global: &api.Global{
		Asn:        c.Peer.LocalASN,
		RouterId:   c.HostIP.String(),
		ListenPort: -1,
	}}); err != nil {
		return nil, fmt.Errorf("start bgp: %w", err)
	}
	if err := srv.WatchEvent(ctx, server.WatchEventMessageCallbacks{OnPeerUpdate: logPeerState}, server.WatchPeer()); err != nil {
		return nil, fmt.Errorf("watch peer: %w", err)
	}

	peer := &api.Peer{
		Conf:      &api.PeerConf{NeighborAddress: c.Peer.Address.String(), PeerAsn: c.Peer.PeerASN},
		Transport: &api.Transport{RemotePort: c.peerPort},
		ApplyPolicy: &api.ApplyPolicy{ImportPolicy: &api.PolicyAssignment{
			Direction:     api.PolicyDirection_POLICY_DIRECTION_IMPORT,
			DefaultAction: api.RouteAction_ROUTE_ACTION_REJECT,
		}},
		AfiSafis: []*api.AfiSafi{{Config: &api.AfiSafiConfig{Family: &api.Family{Afi: api.Family_AFI_IP, Safi: api.Family_SAFI_UNICAST}, Enabled: true}}},
	}
	peer.EbgpMultihop = &api.EbgpMultihop{Enabled: true, MultihopTtl: multihopTTL}
	if err := srv.AddPeer(ctx, &api.AddPeerRequest{Peer: peer}); err != nil {
		return nil, fmt.Errorf("add peer: %w", err)
	}

	nlri, err := bgp.NewIPAddrPrefix(netip.PrefixFrom(c.VIP, 32))
	if err != nil {
		return nil, err
	}
	nextHop, err := bgp.NewPathAttributeNextHop(c.HostIP)
	if err != nil {
		return nil, err
	}
	return &BGP{srv: srv, path: &apiutil.Path{
		Family: bgp.RF_IPv4_UC,
		Nlri:   nlri,
		Attrs:  []bgp.PathAttributeInterface{bgp.NewPathAttributeOrigin(0), nextHop},
	}}, nil
}

func logPeerState(e *apiutil.WatchEventMessage_PeerEvent, _ time.Time) {
	if e.Type != apiutil.PEER_EVENT_STATE {
		return
	}
	slog.Info("peer state changed",
		"peer", e.Peer.Conf.NeighborAddress,
		"state", e.Peer.State.SessionState,
		"reason", e.Peer.State.DisconnectReason,
		"message", e.Peer.State.DisconnectMessage)
}

// Announce advertises VIP/32. It is a no-op when already advertised.
func (b *BGP) Announce() error {
	if b.hasRoute {
		return nil
	}
	res, err := b.srv.AddPath(apiutil.AddPathRequest{Paths: []*apiutil.Path{b.path}})
	if err != nil {
		return err
	}
	for _, r := range res {
		if r.Error != nil {
			return r.Error
		}
	}
	b.hasRoute = true
	return nil
}

// Withdraw withdraws VIP/32. It is a no-op when not advertised.
func (b *BGP) Withdraw() error {
	if !b.hasRoute {
		return nil
	}
	if err := b.srv.DeletePath(apiutil.DeletePathRequest{Paths: []*apiutil.Path{b.path}}); err != nil {
		return err
	}
	b.hasRoute = false
	return nil
}

// Stop closes the session, sending a NOTIFICATION to the router.
func (b *BGP) Stop(ctx context.Context) error {
	return b.srv.StopBgp(ctx, &api.StopBgpRequest{})
}
