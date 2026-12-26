package config

import (
	"errors"
	"net/http"
	"strings"

	"github.com/log-ai-ru/event-reliability-kit/internal/netpolicy"
)

var restrictedHTTPHeaders = map[string]struct{}{
	"host":              {},
	"content-length":    {},
	"transfer-encoding": {},
	"connection":        {},
	"keep-alive":        {},
	"proxy-connection":  {},
	"te":                {},
	"trailer":           {},
	"upgrade":           {},
}

var restrictedOracleHeaders = map[string]struct{}{
	"x-erk-run-id":            {},
	"x-erk-suite-id":          {},
	"x-erk-observation-phase": {},
}

func validateSuiteURL(raw, path string) error {
	if _, err := netpolicy.ParseDestination(raw); err != nil {
		return invalid(path, err)
	}
	return nil
}

func validateSuiteHeaders(headers http.Header, path string, oracle bool) error {
	for name, values := range headers {
		if !validSuiteHeaderName(name) {
			return invalid(path, errors.New("invalid HTTP header name"))
		}

		lowerName := strings.ToLower(name)
		if _, restricted := restrictedHTTPHeaders[lowerName]; restricted {
			return invalid(path, errors.New("restricted HTTP header"))
		}
		if oracle {
			if _, restricted := restrictedOracleHeaders[lowerName]; restricted {
				return invalid(path, errors.New("reserved ERK HTTP header"))
			}
		}

		for _, value := range values {
			for _, r := range value {
				if r == '\r' || r == '\n' || r == 0 ||
					(r < 32 && r != '\t') || r == 127 {
					return invalid(path, errors.New("invalid HTTP header value"))
				}
			}
		}
	}
	return nil
}

func validSuiteHeaderName(name string) bool {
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
