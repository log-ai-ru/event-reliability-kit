package netpolicy

import (
	"net/netip"
	"testing"
)

func TestValidateIP(t *testing.T) {
	tests := []struct {
		name    string
		addr    string
		mode    NetworkMode
		wantErr bool
	}{
		{"IPv4 loopback local", "127.0.0.1", NetworkModeLocalOnly, false},
		{"IPv6 loopback local", "::1", NetworkModeLocalOnly, false},
		{"private IPv4 local", "192.168.1.1", NetworkModeLocalOnly, true},
		{"public IPv4 local", "8.8.8.8", NetworkModeLocalOnly, true},
		{"private IPv4 external", "192.168.1.1", NetworkModeExternalPublic, true},
		{"public IPv4 external", "8.8.8.8", NetworkModeExternalPublic, false},
		{"public IPv6 external", "2606:4700:4700::1111", NetworkModeExternalPublic, false},
		{"reserved IPv6 external", "4000::1", NetworkModeExternalPublic, true},
		{"unallocated IPv6 external", "8000::1", NetworkModeExternalPublic, true},
		{"loopback external", "127.0.0.1", NetworkModeExternalPublic, true},
		{"link local external", "169.254.1.1", NetworkModeExternalPublic, true},
		{"documentation IPv4 external", "192.0.2.1", NetworkModeExternalPublic, true},
		{"CGNAT external", "100.64.0.1", NetworkModeExternalPublic, true},
		{"benchmark IPv4 external", "198.18.0.1", NetworkModeExternalPublic, true},
		{"documentation IPv6 external", "2001:db8::1", NetworkModeExternalPublic, true},
		{"expanded documentation IPv6 external", "3fff::1", NetworkModeExternalPublic, true},
		{"SRv6 SID IPv6 external", "5f00::1", NetworkModeExternalPublic, true},
		{"benchmark IPv6 external", "2001:2::1", NetworkModeExternalPublic, true},
		{"IPv6 special purpose external", "2001:20::1", NetworkModeExternalPublic, true},
		{"IPv4-compatible IPv6 external", "::2", NetworkModeExternalPublic, true},
		{"NAT64 well-known prefix external", "64:ff9b::808:808", NetworkModeExternalPublic, true},
		{"deprecated 6to4 relay external", "192.88.99.1", NetworkModeExternalPublic, true},
		{"IPv6 unique local external", "fd00::1", NetworkModeExternalPublic, true},
		{"IPv6 link local external", "fe80::1", NetworkModeExternalPublic, true},
		{"multicast external", "224.0.0.1", NetworkModeExternalPublic, true},
		{"unspecified external", "0.0.0.0", NetworkModeExternalPublic, true},
		{"mapped loopback local", "::ffff:127.0.0.1", NetworkModeLocalOnly, false},
		{"mapped private IPv4 external", "::ffff:192.168.1.1", NetworkModeExternalPublic, true},
		{"mapped public IPv4 external", "::ffff:8.8.8.8", NetworkModeExternalPublic, false},
		{"mapped public IPv4 local", "::ffff:8.8.8.8", NetworkModeLocalOnly, true},
		{"invalid mode", "8.8.8.8", NetworkMode("unknown"), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			addr, err := netip.ParseAddr(tt.addr)
			if err != nil {
				t.Fatal(err)
			}

			err = ValidateIP(addr, tt.mode)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateIP() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateIPRejectsInvalidAddress(t *testing.T) {
	if err := ValidateIP(netip.Addr{}, NetworkModeLocalOnly); err == nil {
		t.Fatal("expected invalid address to be rejected")
	}
}
