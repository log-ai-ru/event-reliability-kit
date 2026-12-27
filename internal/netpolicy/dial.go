package netpolicy

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"time"
)

type SafeDialer struct {
	mode        NetworkMode
	lookup      lookupIPFunc
	timeout     time.Duration
	dialContext func(context.Context, string, string) (net.Conn, error)
}

func NewSafeDialer(mode NetworkMode, timeout time.Duration) (*SafeDialer, error) {
	if mode != NetworkModeLocalOnly && mode != NetworkModeExternalPublic {
		return nil, errors.New("unsupported network mode")
	}
	if timeout <= 0 {
		return nil, errors.New("dial timeout must be positive")
	}

	return &SafeDialer{
		mode:    mode,
		lookup:  net.DefaultResolver.LookupNetIP,
		timeout: timeout,
	}, nil
}

func (d *SafeDialer) DialContext(
	ctx context.Context,
	network string,
	address string,
) (net.Conn, error) {
	if d == nil || d.lookup == nil {
		return nil, errors.New("uninitialized safe dialer")
	}
	if ctx == nil {
		return nil, errors.New("nil context")
	}
	if network != "tcp" && network != "tcp4" && network != "tcp6" {
		return nil, errors.New("unsupported network")
	}

	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("invalid dial address: %w", err)
	}

	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return nil, errors.New("invalid dial port")
	}

	addresses, err := resolveHost(ctx, host, d.mode, d.lookup)
	if err != nil {
		return nil, err
	}

	var failures []error

	for _, ip := range addresses {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if network == "tcp4" && !ip.Is4() {
			continue
		}
		if network == "tcp6" && !ip.Is6() {
			continue
		}

		dialer := net.Dialer{Timeout: d.timeout}
		dialContext := d.dialContext
		if dialContext == nil {
			dialContext = dialer.DialContext
		}

		target := net.JoinHostPort(ip.String(), strconv.Itoa(portNumber))
		conn, dialErr := dialContext(ctx, network, target)
		if dialErr != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			failures = append(failures, dialErr)
			continue
		}
		if err := ctx.Err(); err != nil {
			_ = conn.Close()
			return nil, err
		}

		remoteHost, _, splitErr := net.SplitHostPort(conn.RemoteAddr().String())
		if splitErr != nil {
			failures = append(failures, errors.Join(splitErr, conn.Close()))
			continue
		}

		actualIP, parseErr := netip.ParseAddr(remoteHost)
		if parseErr != nil {
			failures = append(failures, errors.Join(parseErr, conn.Close()))
			continue
		}
		if actualIP.Is4In6() {
			actualIP = actualIP.Unmap()
		}
		if actualIP != ip {
			failures = append(failures, errors.Join(
				errors.New("connected IP differs from validated IP"),
				conn.Close(),
			))
			continue
		}

		return conn, nil
	}

	if len(failures) == 0 {
		return nil, errors.New("no DNS addresses compatible with network")
	}

	return nil, errors.Join(failures...)
}
