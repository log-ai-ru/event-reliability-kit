package netpolicy

import (
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"
	"unicode"
)

type Destination struct {
	scheme string
	host   string
	port   string
}

func (d Destination) Scheme() string { return d.scheme }
func (d Destination) Host() string   { return d.host }
func (d Destination) Port() string   { return d.port }

func ParseDestination(raw string) (Destination, error) {
	if raw == "" {
		return Destination{}, errors.New("URL is required")
	}

	for _, r := range raw {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return Destination{}, errors.New("URL contains whitespace or control characters")
		}
	}
	if strings.Contains(raw, "\\") {
		return Destination{}, errors.New("URL contains a backslash")
	}

	u, err := url.Parse(raw)
	if err != nil {
		return Destination{}, errors.New("invalid URL")
	}
	if !u.IsAbs() || u.Opaque != "" || u.Host == "" {
		return Destination{}, errors.New("absolute hierarchical URL is required")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return Destination{}, errors.New("unsupported URL scheme")
	}
	if u.User != nil || u.Fragment != "" {
		return Destination{}, errors.New("URL userinfo and fragments are prohibited")
	}
	if strings.Contains(u.Host, "%") {
		return Destination{}, errors.New("percent-encoded host is prohibited")
	}

	host := u.Hostname()
	if host == "" {
		return Destination{}, errors.New("URL hostname is required")
	}
	for _, r := range host {
		if r > unicode.MaxASCII {
			return Destination{}, errors.New("hostname must use ASCII IDNA form")
		}
	}

	port := u.Port()
	if port == "" {
		if strings.HasSuffix(u.Host, ":") {
			return Destination{}, errors.New("empty port")
		}
		if u.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	} else {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return Destination{}, errors.New("invalid port")
		}
		port = strconv.Itoa(n)
	}

	host = strings.TrimSuffix(strings.ToLower(host), ".")
	if host == "" {
		return Destination{}, errors.New("invalid hostname")
	}

	if ip := net.ParseIP(host); ip != nil {
		host = ip.String()
	} else {
		if strings.Contains(host, ":") {
			return Destination{}, errors.New("invalid IP literal")
		}
		if looksLikeNumericIPv4(host) {
			return Destination{}, errors.New("non-canonical IPv4 address")
		}
		if err := validateDNSName(host); err != nil {
			return Destination{}, err
		}
	}

	return Destination{
		scheme: u.Scheme,
		host:   host,
		port:   port,
	}, nil
}

func validateDNSName(host string) error {
	if len(host) > 253 {
		return errors.New("hostname is too long")
	}

	labels := strings.Split(host, ".")
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 {
			return errors.New("invalid hostname label length")
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return errors.New("invalid hostname label")
		}
		for _, r := range label {
			if !(r >= 'a' && r <= 'z') &&
				!(r >= '0' && r <= '9') && r != '-' {
				return errors.New("invalid hostname character")
			}
		}
	}

	return nil
}

func looksLikeNumericIPv4(host string) bool {
	parts := strings.Split(host, ".")
	hasHex := false
	allNumeric := true

	for _, part := range parts {
		if len(part) >= 3 && strings.HasPrefix(part, "0x") {
			hasHex = true
			for _, r := range part[2:] {
				if !(r >= '0' && r <= '9') &&
					!(r >= 'a' && r <= 'f') {
					return false
				}
			}
			continue
		}

		for _, r := range part {
			if r < '0' || r > '9' {
				allNumeric = false
				break
			}
		}
		if !allNumeric {
			return false
		}
	}

	return hasHex || allNumeric
}
