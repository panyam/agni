package relations

import (
	"context"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/facts"
)

// mustFacts is Facts for a test whose model has no tier that can fail.
func mustFacts(m check.Model) []facts.Row {
	rows, err := Facts(context.Background(), m)
	if err != nil {
		panic(err)
	}
	return rows
}

// mustTier is ModelTier for a test whose model has no tier that can fail.
func mustTier(m check.Model, kind string) []facts.Row {
	rows, err := ModelTier(context.Background(), m, kind)
	if err != nil {
		panic(err)
	}
	return rows
}
