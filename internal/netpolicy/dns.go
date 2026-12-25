package netpolicy

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
)

type lookupIPFunc func(context.Context, string, string) ([]netip.Addr, error)

func ResolveHost(ctx context.Context, host string, mode NetworkMode) ([]netip.Addr, error) {
	return resolveHost(ctx, host, mode, net.DefaultResolver.LookupNetIP)
}

func resolveHost(
	ctx context.Context,
	host string,
	mode NetworkMode,
	lookup lookupIPFunc,
) ([]netip.Addr, error) {
	if ctx == nil {
		return nil, errors.New("nil context")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if lookup == nil {
		return nil, errors.New("nil DNS lookup function")
	}
	if host == "" {
		return nil, errors.New("empty hostname")
	}

	if addr, err := netip.ParseAddr(host); err == nil {
		if addr.Is4In6() {
			addr = addr.Unmap()
		}
		if err := ValidateIP(addr, mode); err != nil {
			return nil, err
		}
		return []netip.Addr{addr}, nil
	}

	if strings.Contains(host, ":") {
		return nil, errors.New("invalid IP literal")
	}

	absoluteHost := strings.TrimSuffix(strings.ToLower(host), ".") + "."
	if err := validateDNSName(strings.TrimSuffix(absoluteHost, ".")); err != nil {
		return nil, err
	}

	addresses, err := lookup(ctx, "ip", absoluteHost)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(addresses) == 0 {
		return nil, errors.New("DNS returned no addresses")
	}

	normalized := make([]netip.Addr, 0, len(addresses))
	seen := make(map[netip.Addr]struct{}, len(addresses))

	for _, addr := range addresses {
		if !addr.IsValid() {
			return nil, errors.New("DNS returned invalid address")
		}
		if addr.Is4In6() {
			addr = addr.Unmap()
		}
		if err := ValidateIP(addr, mode); err != nil {
			return nil, err
		}
		if _, exists := seen[addr]; exists {
			continue
		}
		seen[addr] = struct{}{}
		normalized = append(normalized, addr)
	}

	return normalized, nil
}
