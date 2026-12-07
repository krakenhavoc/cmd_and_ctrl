package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f209_helpers.go — shared shapes of the S82 gap7 batch f209 spellbook
// cards (#6479, S7-18).

// ControlsAPlanetWithChargeCounters is "you control a Planet with N or more
// charge counters on it" (Brood Astronomer): a permanent `you` control that is
// a Planet through the layered view and has at least n charge counters.
func ControlsAPlanetWithChargeCounters(g *game.Game, you uuid.UUID, n int) bool {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == you && CardHasSubtype(c, "Planet") && c.Counters[game.CounterCharge] >= n {
			return true
		}
	}
	return false
}

// WarpForSliverCardsInHand is "Sliver cards in your hand have warp {cost}"
// (Sliver Weftwinder, CR 702.185a): a granted alternative cost that reaches
// only casts from the hand of a Sliver card and carries warp's exile clause
// (game.GrantedAltCostWarp). A card that prints its own warp keeps it as a
// second offer; the caster picks. The key is an on-disk identity.
func WarpForSliverCardsInHand(cost string) game.GrantedAlternativeCost {
	return game.GrantedAlternativeCost{
		Offer: game.AlternativeCost{
			Key:       game.GrantedAltCostWarp,
			Label:     "Warp " + cost,
			ManaCost:  cost,
			WarpExile: true,
		},
		Zones:      []game.ZoneKind{game.ZoneHand},
		Spells:     game.PermissionFilter{CreatureType: "Sliver"},
		SpellsText: "Sliver cards",
	}
}
