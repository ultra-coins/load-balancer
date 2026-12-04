package conf

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"time"

	"github.com/caarlos0/env/v11"
)

// SpeakerPeersFile is the ConfigMap mount that holds the peers.
const SpeakerPeersFile = "/etc/speaker/peers.json"

// SpeakerConf configures the BGP speaker. It is shared by every Pod, apart from
// the peers file.
type SpeakerConf struct {
	// VIP is the address advertised as VIP/32.
	VIP netip.Addr `env:"VIP,required"`
	// HostIP is the node address, used as router-id and next-hop.
	HostIP netip.Addr `env:"HOST_IP,required"`
	// Zone is the key of the peers file.
	Zone string `env:"ZONE"`

	Health HealthConf
}

// HealthConf configures when the envoy in the same Pod counts as healthy.
type HealthConf struct {
	Interval time.Duration `env:"HEALTH_INTERVAL" envDefault:"2s"`
	Timeout  time.Duration `env:"HEALTH_TIMEOUT" envDefault:"1s"`
	// Rise is the consecutive successes before the VIP is advertised.
	Rise int `env:"HEALTH_RISE" envDefault:"3"`
	// Fall is the consecutive failures before the VIP is withdrawn.
	Fall int `env:"HEALTH_FALL" envDefault:"3"`
}

// SpeakerPeer is the router a zone's speakers connect to.
type SpeakerPeer struct {
	Address  netip.Addr   `json:"address"`
	PeerASN  uint32       `json:"peerAsn"`
	LocalASN uint32       `json:"localAsn"`
	Subnet   netip.Prefix `json:"subnet"`
}

// NewSpeakerConf reads and validates SpeakerConf from the environment.
func NewSpeakerConf() (*SpeakerConf, error) {
	var c SpeakerConf
	if err := env.Parse(&c); err != nil {
		return nil, err
	}
	if !c.VIP.Is4() {
		return nil, fmt.Errorf("VIP must be an IPv4 address, got %q", c.VIP)
	}
	if !c.HostIP.Is4() {
		return nil, fmt.Errorf("HOST_IP must be an IPv4 address, got %q", c.HostIP)
	}
	h := c.Health
	if h.Interval <= 0 || h.Timeout <= 0 || h.Rise < 1 || h.Fall < 1 {
		return nil, errors.New("HEALTH_INTERVAL and HEALTH_TIMEOUT must be positive, HEALTH_RISE and HEALTH_FALL at least 1")
	}
	return &c, nil
}

// LoadSpeakerPeers reads the peers file, a JSON object from zone to SpeakerPeer.
func LoadSpeakerPeers(path string) (map[string]SpeakerPeer, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var peers map[string]SpeakerPeer
	if err := json.Unmarshal(b, &peers); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return peers, nil
}

// SelectSpeakerPeer returns the SpeakerPeer of zone, which must contain hostIP in its subnet.
func SelectSpeakerPeer(peers map[string]SpeakerPeer, zone string, hostIP netip.Addr) (SpeakerPeer, error) {
	if zone == "" {
		return SpeakerPeer{}, errors.New("ZONE is empty")
	}
	p, ok := peers[zone]
	if !ok {
		return SpeakerPeer{}, fmt.Errorf("zone %q is not in the peers file", zone)
	}
	if !p.Address.Is4() || !p.Subnet.IsValid() || p.PeerASN == 0 || p.LocalASN == 0 {
		return SpeakerPeer{}, fmt.Errorf("zone %q: address, peerAsn, localAsn and subnet are required", zone)
	}
	if !p.Subnet.Contains(hostIP) {
		return SpeakerPeer{}, fmt.Errorf("zone %q: HOST_IP %s is not in subnet %s", zone, hostIP, p.Subnet)
	}
	return p, nil
}
