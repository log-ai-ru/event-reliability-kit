package http

import (
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/log-ai-ru/event-reliability-kit/internal/model"
	"github.com/log-ai-ru/event-reliability-kit/internal/netpolicy"
)

type TargetConfig struct {
	ID      model.TargetID
	URL     string
	Method  string
	Headers http.Header
}

type Config struct {
	Targets               []TargetConfig
	NetworkMode           netpolicy.NetworkMode
	ConnectionTimeoutNS   uint64
	RequestTimeoutNS      uint64
	MaxPayloadBytes       uint64
	MaxResponseBytes      uint64
	MaxConcurrentRequests uint64
}

func (c Config) Validate() error {
	if len(c.Targets) == 0 {
		return errors.New("at least one HTTP target is required")
	}
	if c.ConnectionTimeoutNS == 0 ||
		c.RequestTimeoutNS == 0 ||
		c.MaxPayloadBytes == 0 ||
		c.MaxResponseBytes == 0 ||
		c.MaxConcurrentRequests == 0 {
		return errors.New("HTTP adapter limits must be positive")
	}

	if c.NetworkMode != netpolicy.NetworkModeLocalOnly && c.NetworkMode != netpolicy.NetworkModeExternalPublic {
		return errors.New("invalid HTTP adapter network mode")
	}
	if c.ConnectionTimeoutNS > math.MaxInt64 ||
		c.RequestTimeoutNS > math.MaxInt64 ||
		c.MaxConcurrentRequests > uint64(math.MaxInt) {
		return errors.New("HTTP adapter limit exceeds supported range")
	}

	if c.MaxResponseBytes >= math.MaxInt64 {
		return errors.New("maximum response size exceeds supported range")
	}
	if time.Duration(c.ConnectionTimeoutNS) <= 0 ||
		time.Duration(c.RequestTimeoutNS) <= 0 {
		return errors.New("HTTP adapter timeout exceeds supported duration")
	}

	seen := make(map[model.TargetID]struct{}, len(c.Targets))
	for _, target := range c.Targets {
		if target.ID == "" || strings.TrimSpace(target.URL) == "" {
			return errors.New("target ID and URL are required")
		}
		if _, exists := seen[target.ID]; exists {
			return errors.New("duplicate target ID")
		}
		seen[target.ID] = struct{}{}

		if target.Method == "" {
			return errors.New("target HTTP method is required")
		}
		for _, r := range target.Method {
			if r < 'A' || r > 'Z' {
				return errors.New("target HTTP method must contain uppercase ASCII letters")
			}
		}

		for name, values := range target.Headers {
			if !validHeaderName(name) {
				return errors.New("invalid target HTTP header name")
			}

			switch strings.ToLower(name) {
			case "host", "content-length", "transfer-encoding",
				"connection", "keep-alive", "proxy-connection",
				"te", "trailer", "upgrade":
				return errors.New("restricted target HTTP header")
			}

			for _, value := range values {
				for _, r := range value {
					if r == '\r' || r == '\n' || r == 0 ||
						(r < 32 && r != '\t') || r == 127 {
						return errors.New("invalid target HTTP header value")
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
