package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_name_multiset_helpers.go — the S82 "name multiset search" group
// (#5458): "for each <permanent>, you may search your library for a card
// with the same name as that <permanent>. Put those cards onto the
// battlefield, then shuffle." (Doubling Chant, Clarion Ultimatum.)

// S82SeamSearchSameNameAsEach searches the controller's library for up to
// one card per slot, each sharing a name with its own slot's permanent
// (game.SearchRuleSameNameAsEach, CR 201.2a), puts them onto the
// battlefield together (tapped when `tapped`), then shuffles. `slots` are
// the permanents' names read as the effect resolves; `creatures` limits
// the finds to creature cards. A card with a stated quality may be left
// unfound (CR 701.23b), so this is "up to". With no slot there is nothing
// to search for, and the library is still shuffled ("then shuffle").
func S82SeamSearchSameNameAsEach(g *game.Game, player, source uuid.UUID, slots [][]string, creatures, tapped bool, reason string) error {
	rule := game.SearchRuleSameNameAsEach(slots)
	union := game.NameSlotsUnion(slots)
	if len(union) == 0 {
		return g.ShuffleLibraryForEffect(player)
	}
	return g.SearchLibraryThenForEffect(game.SearchLibrarySpec{
		Player: player,
		Source: source,
		Pred: func(c game.Card) bool {
			if creatures && !c.IsCreature() {
				return false
			}
			for _, n := range game.NamesOf(c) {
				if union[n] {
					return true
				}
			}
			return false
		},
		Dest:          game.ZoneBattlefield,
		Limit:         len(slots),
		UpTo:          true,
		Shuffle:       true,
		TappedOnEntry: tapped,
		Rule:          rule,
		Reason:        reason,
	})
}

// S82SeamPermanentNames is a permanent's names as the layers leave them
// (a copy effect's name, CR 707.2; none for a face-down permanent,
// CR 708.2), split as game.NamesOf splits them.
func S82SeamPermanentNames(c game.Card) []string {
	name := c.Effective().Name
	if name == "" {
		return nil
	}
	c.Name = name
	return game.NamesOf(c)
}
