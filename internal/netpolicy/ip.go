package netpolicy

import (
	"errors"
	"net/netip"
)

type NetworkMode string

const (
	NetworkModeLocalOnly      NetworkMode = "local-only"
	NetworkModeExternalPublic NetworkMode = "external-public"
)

func ValidateIP(addr netip.Addr, mode NetworkMode) error {
	if !addr.IsValid() {
		return errors.New("invalid IP address")
	}

	if addr.Is4In6() {
		addr = addr.Unmap()
	}

	switch mode {
	case NetworkModeLocalOnly:
		if addr.IsLoopback() {
			return nil
		}
		return errors.New("destination is not loopback")

	case NetworkModeExternalPublic:
		if !isPublicUnicast(addr) {
			return errors.New("destination is not public unicast")
		}
		return nil

	default:
		return errors.New("unsupported network mode")
	}
}

var deniedPrefixes = mustParsePrefixes([]string{
	"0.0.0.0/8",
	"10.0.0.0/8",
	"100.64.0.0/10",
	"127.0.0.0/8",
	"169.254.0.0/16",
	"172.16.0.0/12",
	"192.0.0.0/24",
	"192.0.2.0/24",
	"192.168.0.0/16",
	"198.18.0.0/15",
	"198.51.100.0/24",
	"203.0.113.0/24",
	"192.88.99.0/24",
	"224.0.0.0/4",
	"240.0.0.0/4",
	"::/128",
	"::1/128",
	"::/96",
	"::ffff:0:0/96",
	"64:ff9b::/96",
	"64:ff9b:1::/48",
	"100::/64",
	"2001:db8::/32",
	"3fff::/20",
	"5f00::/16",
	"2001::/23",
	"2002::/16",
	"fc00::/7",
	"fe80::/10",
	"ff00::/8",
})

func mustParsePrefixes(values []string) []netip.Prefix {
	prefixes := make([]netip.Prefix, 0, len(values))
	for _, value := range values {
		prefix, err := netip.ParsePrefix(value)
		if err != nil {
			panic(err)
		}
		prefixes = append(prefixes, prefix)
	}
	return prefixes
}

var globalIPv6Prefix = netip.MustParsePrefix("2000::/3")

func isPublicUnicast(addr netip.Addr) bool {
	if !addr.IsValid() || !addr.IsGlobalUnicast() {
		return false
	}

	if addr.Is6() && !globalIPv6Prefix.Contains(addr) {
		return false
	}

	for _, prefix := range deniedPrefixes {
		if prefix.Contains(addr) {
			return false
		}
	}

	if addr.IsPrivate() ||
		addr.IsLoopback() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsMulticast() ||
		addr.IsUnspecified() {
		return false
	}

	return true
}
