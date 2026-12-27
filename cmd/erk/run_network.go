package main

import (
	"context"
	"fmt"
	"os"

	"github.com/log-ai-ru/event-reliability-kit/internal/config"
	"github.com/log-ai-ru/event-reliability-kit/internal/netpolicy"
)

func checkRunNetwork(
	ctx context.Context,
	suite config.Suite,
	allowExternal bool,
	confirmExternal bool,
) error {
	urls := make([]string, 0, len(suite.Targets)+len(suite.Oracle.Targets))

	for _, target := range suite.Targets {
		urls = append(urls, target.URL)
	}
	for _, target := range suite.Oracle.Targets {
		urls = append(urls, target.URL)
	}

	externalFound := false

	for _, rawURL := range urls {
		destination, err := netpolicy.ParseDestination(rawURL)
		if err != nil {
			return fmt.Errorf("invalid destination: %w", err)
		}

		_, localErr := netpolicy.ResolveHost(
			ctx,
			destination.Host(),
			netpolicy.NetworkModeLocalOnly,
		)
		if localErr == nil {
			continue
		}

		_, externalErr := netpolicy.ResolveHost(
			ctx,
			destination.Host(),
			netpolicy.NetworkModeExternalPublic,
		)
		if externalErr != nil {
			return fmt.Errorf(
				"destination %q is neither loopback nor permitted public address",
				rawURL,
			)
		}

		externalFound = true
	}

	if !externalFound {
		return nil
	}

	fmt.Fprintln(os.Stderr,
		"WARNING: external endpoints detected. Requests may trigger business side effects, downstream workflows, notifications, charges, or irreversible operations.",
	)

	if !allowExternal {
		return fmt.Errorf("external endpoints require --allow-external")
	}
	if !confirmExternal {
		return fmt.Errorf("external endpoints require explicit --confirm-external")
	}

	return nil
}
