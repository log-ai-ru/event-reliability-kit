package http

import (
	"errors"
	"math"
	nethttp "net/http"
	"strings"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
	"github.com/log-ai-ru/event-reliability-kit/internal/netpolicy"
)

type TargetConfig struct {
	ID      model.TargetID
	URL     string
	Headers nethttp.Header
}

type Config struct {
	OracleID model.OracleID
	Targets  []TargetConfig

	NetworkMode netpolicy.NetworkMode

	ConnectionTimeoutNS   uint64
	MaxResponseBytes      uint64
	MaxConcurrentRequests uint64
}

func (c Config) Validate() error {
	if strings.TrimSpace(string(c.OracleID)) == "" {
		return errors.New("oracle ID is required")
	}

	if len(c.Targets) == 0 {
		return errors.New("at least one HTTP observation target is required")
	}

	if c.ConnectionTimeoutNS == 0 ||
		c.MaxResponseBytes == 0 ||
		c.MaxConcurrentRequests == 0 {
		return errors.New("HTTP Oracle limits must be positive")
	}

	if c.NetworkMode != netpolicy.NetworkModeLocalOnly &&
		c.NetworkMode != netpolicy.NetworkModeExternalPublic {
		return errors.New("invalid HTTP Oracle network mode")
	}

	if c.ConnectionTimeoutNS > math.MaxInt64 ||
		c.MaxConcurrentRequests > uint64(math.MaxInt) ||
		c.MaxResponseBytes >= math.MaxInt64 {
		return errors.New("HTTP Oracle limit exceeds supported range")
	}

	if time.Duration(c.ConnectionTimeoutNS) <= 0 {
		return errors.New("HTTP Oracle connection timeout exceeds supported duration")
	}

	seen := make(map[model.TargetID]struct{}, len(c.Targets))

	for _, target := range c.Targets {
		if strings.TrimSpace(string(target.ID)) == "" || strings.TrimSpace(target.URL) == "" {
			return errors.New("target ID and URL are required")
		}

		if _, exists := seen[target.ID]; exists {
			return errors.New("duplicate observation target ID")
		}

		seen[target.ID] = struct{}{}

		if _, err := netpolicy.ParseDestination(target.URL); err != nil {
			return errors.New("invalid observation target URL")
		}

		for name, values := range target.Headers {
			if !validHeaderName(name) {
				return errors.New("invalid Oracle HTTP header name")
			}

			switch strings.ToLower(name) {
			case "host",
				"content-length",
				"transfer-encoding",
				"connection",
				"keep-alive",
				"proxy-connection",
				"te",
				"trailer",
				"upgrade",
				"x-erk-run-id",
				"x-erk-suite-id",
				"x-erk-observation-phase":
				return errors.New("restricted Oracle HTTP header")
			}

			for _, value := range values {
				for _, r := range value {
					if r == '\r' || r == '\n' || r == 0 ||
						(r < 32 && r != '\t') || r == 127 {
						return errors.New("invalid Oracle HTTP header value")
					}
				}
			}
		}
	}

	return nil
}

func validHeaderName(name string) bool {
	if name == "" {
		return false
	}

	for _, r := range name {
		if (r >= 'a' && r <= 'z') ||
			(r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') ||
			strings.ContainsRune("!#$%&'*+-.^_`|~", r) {
			continue
		}

		return false
	}

	return true
}
