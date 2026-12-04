package conf

import (
	"net/netip"
	"testing"
)

func TestSelectSpeakerPeer(t *testing.T) {
	peers := map[string]SpeakerPeer{
		"a":   SpeakerPeer{Address: netip.MustParseAddr("192.168.100.2"), PeerASN: 65001, LocalASN: 65100, Subnet: netip.MustParsePrefix("192.168.100.0/24")},
		"bad": SpeakerPeer{Address: netip.MustParseAddr("192.168.200.1"), Subnet: netip.MustParsePrefix("192.168.200.0/24")},
	}
	tests := []struct {
		name    string
		zone    string
		host    string
		wantErr bool
	}{
		{"match", "a", "192.168.100.205", false},
		{"empty zone", "", "192.168.100.205", true},
		{"unknown zone", "x", "192.168.100.205", true},
		{"host outside subnet", "a", "192.168.200.203", true},
		{"missing asn", "bad", "192.168.200.203", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := SelectSpeakerPeer(peers, tt.zone, netip.MustParseAddr(tt.host))
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
