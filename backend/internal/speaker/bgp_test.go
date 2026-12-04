package speaker

import (
	"net"
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/osrg/gobgp/v4/api"
	"github.com/osrg/gobgp/v4/pkg/apiutil"
	"github.com/osrg/gobgp/v4/pkg/packet/bgp"
	"github.com/osrg/gobgp/v4/pkg/server"

	"github.com/appare45/load-balancer/internal/conf"
)

// TestBGPAdvertiseWithdraw runs a real GoBGP router on loopback and checks
// that Announce and Withdraw reach it with the configured next-hop.
func TestBGPAdvertiseWithdraw(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()

	var mu sync.Mutex
	routes := map[string]netip.Addr{}
	router := server.NewBgpServer()
	go router.Serve()
	defer router.Stop()
	if err := router.StartBgp(t.Context(), &api.StartBgpRequest{Global: &api.Global{
		Asn: 65001, RouterId: "127.0.0.1", ListenPort: int32(port), ListenAddresses: []string{"127.0.0.1"},
	}}); err != nil {
		t.Fatal(err)
	}
	if err := router.WatchEvent(t.Context(), server.WatchEventMessageCallbacks{OnBestPath: func(paths []*apiutil.Path, _ time.Time) {
		mu.Lock()
		defer mu.Unlock()
		for _, p := range paths {
			if p.Withdrawal {
				delete(routes, p.Nlri.String())
				continue
			}
			for _, a := range p.Attrs {
				if nh, ok := a.(*bgp.PathAttributeNextHop); ok {
					routes[p.Nlri.String()] = nh.Value
				}
			}
		}
	}}, server.WatchBestPath(false)); err != nil {
		t.Fatal(err)
	}
	if err := router.AddPeer(t.Context(), &api.AddPeerRequest{Peer: &api.Peer{
		Conf: &api.PeerConf{NeighborAddress: "127.0.0.1", PeerAsn: 65100},
	}}); err != nil {
		t.Fatal(err)
	}

	b, err := StartBGP(t.Context(), BGPConf{
		HostIP:   netip.MustParseAddr("192.168.100.205"),
		VIP:      netip.MustParseAddr("192.168.30.3"),
		Peer:     conf.SpeakerPeer{Address: netip.MustParseAddr("127.0.0.1"), PeerASN: 65001, LocalASN: 65100},
		peerPort: uint32(port),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Stop(t.Context())

	nextHop := func() (netip.Addr, bool) {
		mu.Lock()
		defer mu.Unlock()
		nh, ok := routes["192.168.30.3/32"]
		return nh, ok
	}
	waitFor := func(want bool) {
		t.Helper()
		for range 200 {
			if _, ok := nextHop(); ok == want {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("route present = %v, want %v", !want, want)
	}

	if err := b.Announce(); err != nil {
		t.Fatal(err)
	}
	waitFor(true)
	if nh, _ := nextHop(); nh.String() != "192.168.100.205" {
		t.Fatalf("next-hop = %s, want 192.168.100.205", nh)
	}
	if err := b.Withdraw(); err != nil {
		t.Fatal(err)
	}
	waitFor(false)
}
