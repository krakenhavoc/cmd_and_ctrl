package catalog

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// buildList is build over a written-out list of specs.
func buildList(specs []effects.Spec, idx *cards.Index) Response {
	return build(slices.Values(specs), idx)
}

// buildListWithSets is buildWithSets over a written-out list of specs.
func buildListWithSets(specs []effects.Spec, idx *cards.Index) Response {
	return buildWithSets(slices.Values(specs), idx)
}
