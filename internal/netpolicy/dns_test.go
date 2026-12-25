package netpolicy

import (
	"context"
	"errors"
	"net/netip"
	"testing"
)

func TestResolveHost(t *testing.T) {
	tests := []struct {
		name      string
		host      string
		mode      NetworkMode
		addresses []netip.Addr
		lookupErr error
		wantErr   bool
		wantCount int
	}{
		{
			name:      "public IPv4",
			host:      "example.test",
			mode:      NetworkModeExternalPublic,
			addresses: []netip.Addr{netip.MustParseAddr("8.8.8.8")},
			wantCount: 1,
		},
		{
			name:      "mixed public and private",
			host:      "example.test",
			mode:      NetworkModeExternalPublic,
			addresses: []netip.Addr{netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("192.168.1.1")},
			wantErr:   true,
		},
		{
			name:      "mixed public IPv4 and denied IPv6",
			host:      "example.test",
			mode:      NetworkModeExternalPublic,
			addresses: []netip.Addr{netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("::1")},
			wantErr:   true,
		},
		{
			name:      "mixed public IPv6 and private IPv4",
			host:      "example.test",
			mode:      NetworkModeExternalPublic,
			addresses: []netip.Addr{netip.MustParseAddr("2606:4700:4700::1111"), netip.MustParseAddr("10.0.0.1")},
			wantErr:   true,
		},
		{
			name:    "empty response",
			host:    "example.test",
			mode:    NetworkModeExternalPublic,
			wantErr: true,
		},
		{
			name:      "DNS error",
			host:      "example.test",
			mode:      NetworkModeExternalPublic,
			lookupErr: errors.New("lookup failed"),
			wantErr:   true,
		},
		{
			name:      "loopback local",
			host:      "localhost.test",
			mode:      NetworkModeLocalOnly,
			addresses: []netip.Addr{netip.MustParseAddr("127.0.0.1")},
			wantCount: 1,
		},
		{
			name:      "loopback external",
			host:      "localhost.test",
			mode:      NetworkModeExternalPublic,
			addresses: []netip.Addr{netip.MustParseAddr("127.0.0.1")},
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lookupCalled := false
			lookup := func(_ context.Context, network, host string) ([]netip.Addr, error) {
				lookupCalled = true
				if network != "ip" {
					t.Fatalf("network = %q, want ip", network)
				}
				if host != tt.host+"." {
					t.Fatalf("host = %q, want %q", host, tt.host+".")
				}
				return tt.addresses, tt.lookupErr
			}

			got, err := resolveHost(context.Background(), tt.host, tt.mode, lookup)
			if (err != nil) != tt.wantErr {
				t.Fatalf("resolveHost() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && len(got) != tt.wantCount {
				t.Fatalf("address count = %d, want %d", len(got), tt.wantCount)
			}
			if !lookupCalled {
				t.Fatal("DNS lookup was not called")
			}
		})
	}
}

func TestResolveHostIPLiteral(t *testing.T) {
	got, err := resolveHost(
		context.Background(),
		"127.0.0.1",
		NetworkModeLocalOnly,
		func(context.Context, string, string) ([]netip.Addr, error) {
			t.Fatal("DNS lookup must not be called for IP literal")
			return nil, nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].String() != "127.0.0.1" {
		t.Fatalf("unexpected result: %v", got)
	}
}

func TestResolveHostRejectsInvalidInput(t *testing.T) {
	lookup := func(context.Context, string, string) ([]netip.Addr, error) {
		t.Fatal("DNS lookup must not be called")
		return nil, nil
	}

	if _, err := resolveHost(nil, "example.test", NetworkModeExternalPublic, lookup); err == nil {
		t.Fatal("expected nil context rejection")
	}
	if _, err := resolveHost(context.Background(), "", NetworkModeExternalPublic, lookup); err == nil {
		t.Fatal("expected empty hostname rejection")
	}
	if _, err := resolveHost(context.Background(), "example.test", NetworkModeExternalPublic, nil); err == nil {
		t.Fatal("expected nil lookup rejection")
	}
}

func TestResolveHostRejectsCancelledContextForIPLiteral(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	lookupCalled := false
	lookup := func(context.Context, string, string) ([]netip.Addr, error) {
		lookupCalled = true
		return nil, nil
	}

	_, err := resolveHost(
		ctx,
		"8.8.8.8",
		NetworkModeExternalPublic,
		lookup,
	)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
	if lookupCalled {
		t.Fatal("DNS lookup must not be called for an IP literal")
	}
}
