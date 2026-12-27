package main

import (
	"fmt"

	"github.com/log-ai-ru/event-reliability-kit/internal/config"
	"github.com/log-ai-ru/event-reliability-kit/internal/model"
)

func buildInvariantDefinitions(suite config.Suite) ([]model.InvariantDefinition, error) {
	definitions := make([]model.InvariantDefinition, 0, len(suite.Invariants))

	for _, item := range suite.Invariants {
		var expected *model.JSONValue

		if item.HasExpected {
			value := item.Expected
			expected = &value
		}

		definition, err := model.NewInvariantDefinition(
			item.ID,
			item.Target,
			item.Phase,
			item.Path,
			item.Operator,
			expected,
		)
		if err != nil {
			return nil, fmt.Errorf("invariant %q: %w", item.ID, err)
		}

		definitions = append(definitions, definition)
	}

	return definitions, nil
}
