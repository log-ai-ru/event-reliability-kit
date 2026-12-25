package netpolicy

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestSafeDialerResolvesOnEveryConnection(t *testing.T) {
	listener := startTestListener(t)
	defer listener.Close()

	var lookups atomic.Int32
	dialer := &SafeDialer{
		mode:    NetworkModeLocalOnly,
		timeout: time.Second,
		lookup: func(_ context.Context, network, host string) ([]netip.Addr, error) {
			lookups.Add(1)
			if network != "ip" || host != "service.test." {
				t.Fatalf("unexpected lookup: network=%q host=%q", network, host)
			}
			return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
		},
	}

	address := net.JoinHostPort("service.test", strconv.Itoa(listener.Addr().(*net.TCPAddr).Port))

	for i := 0; i < 2; i++ {
		conn, err := dialer.DialContext(context.Background(), "tcp", address)
		if err != nil {
			t.Fatal(err)
		}
		conn.Close()
	}

	if got := lookups.Load(); got != 2 {
		t.Fatalf("DNS lookups = %d, want 2", got)
	}
}

func TestSafeDialerRejectsDNSRebinding(t *testing.T) {
	var lookups atomic.Int32

	dialer := &SafeDialer{
		mode:    NetworkModeExternalPublic,
		timeout: time.Second,
		lookup: func(context.Context, string, string) ([]netip.Addr, error) {
			lookups.Add(1)
			return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
		},
	}

	_, err := dialer.DialContext(
		context.Background(),
		"tcp",
		"service.test:80",
	)
	if err == nil {
		t.Fatal("expected private address rejection")
	}
	if got := lookups.Load(); got != 1 {
		t.Fatalf("DNS lookups = %d, want 1", got)
	}
}

func TestSafeDialerRejectsInvalidInput(t *testing.T) {
	dialer := &SafeDialer{
		mode:    NetworkModeLocalOnly,
		timeout: time.Second,
		lookup: func(context.Context, string, string) ([]netip.Addr, error) {
			return nil, errors.New("unexpected lookup")
		},
	}

	tests := []struct {
		name    string
		ctx     context.Context
		network string
		address string
	}{
		{"nil context", nil, "tcp", "localhost:80"},
		{"unsupported network", context.Background(), "udp", "localhost:80"},
		{"invalid address", context.Background(), "tcp", "localhost"},
		{"invalid port", context.Background(), "tcp", "localhost:0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := dialer.DialContext(tt.ctx, tt.network, tt.address); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func startTestListener(t *testing.T) net.Listener {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	return listener
}

func TestSafeDialerRejectsCancelledContextBeforeDial(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var lookups atomic.Int32
	dialer := &SafeDialer{
		mode:    NetworkModeLocalOnly,
		timeout: time.Second,
		lookup: func(context.Context, string, string) ([]netip.Addr, error) {
			lookups.Add(1)
			return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
		},
	}

	_, err := dialer.DialContext(ctx, "tcp", "service.test:80")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got error %v, want context.Canceled", err)
	}
	if got := lookups.Load(); got != 0 {
		t.Fatalf("DNS lookups = %d, want 0", got)
	}
}

func TestSafeDialerRejectsIncompatibleAddressFamily(t *testing.T) {
	tests := []struct {
		name    string
		network string
		ip      string
	}{
		{
			name:    "tcp4 with IPv6 address",
			network: "tcp4",
			ip:      "::1",
		},
		{
			name:    "tcp6 with IPv4 address",
			network: "tcp6",
			ip:      "127.0.0.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dialer := &SafeDialer{
				mode:    NetworkModeLocalOnly,
				timeout: time.Second,
				lookup: func(context.Context, string, string) ([]netip.Addr, error) {
					return []netip.Addr{netip.MustParseAddr(tt.ip)}, nil
				},
			}

			_, err := dialer.DialContext(
				context.Background(),
				tt.network,
				"service.test:80",
			)
			if err == nil {
				t.Fatal("expected incompatible address family error")
			}
			if err.Error() != "no DNS addresses compatible with network" {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

type mismatchedRemoteConn struct {
	net.Conn
	closed bool
}

func (c *mismatchedRemoteConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{IP: net.ParseIP("127.0.0.2"), Port: 1234}
}

func (c *mismatchedRemoteConn) Close() error {
	c.closed = true
	return nil
}

func TestSafeDialerClosesConnectionOnRemoteIPMismatch(t *testing.T) {
	conn := &mismatchedRemoteConn{}

	dialer := &SafeDialer{
		mode:    NetworkModeLocalOnly,
		timeout: time.Second,
		lookup: func(context.Context, string, string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr("127.0.0.1")}, nil
		},
		dialContext: func(context.Context, string, string) (net.Conn, error) {
			return conn, nil
		},
	}

	_, err := dialer.DialContext(
		context.Background(),
		"tcp",
		"service.test:8080",
	)
	if err == nil {
		t.Fatal("expected remote IP mismatch error")
	}
	if !conn.closed {
		t.Fatal("connection was not closed after remote IP mismatch")
	}
}
