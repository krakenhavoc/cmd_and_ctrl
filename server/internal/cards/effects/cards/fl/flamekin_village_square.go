package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Flamekin Village Square — Plane — Lorwyn (Unknown Event playtest, GAP7 seam
// S7-02; S82 GAP7 batch f194, #6479):
//
//	"Each creature spell you cast has evoke. Its evoke cost is equal to its mana
//	 cost reduced by {3}. (You may cast a spell for its evoke cost. If you do,
//	 it's sacrificed when it enters.)
//	 Whenever chaos ensues, return target creature card from your graveyard to
//	 the battlefield."
//
// A plane (ADR 0216 slice 4); "you" is the planar controller. The first
// ability is a granted alternative cost (ADR 0118 §3, as Aminatou's miracle
// and Ashling's evoke are): the spell's own mana cost less three generic mana,
// offered for every creature spell the controller casts from any zone, with
// evoke's sacrifice as it enters (CR 702.74a, 610.5). The plane's statics are
// read from the command zone (CR 901.7, granted_alternative_cost.go), so the
// offer ends when the plane is planeswalked away from. The chaos ability is
// Phoenix Nest's return, with one target.
//
// No simplification.
func init() {
	chaos := effects.Targeting(
		effects.WheneverChaosEnsues("Flamekin Village Square — return target creature card from your graveyard to the battlefield",
			func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.PutCardsFromZoneTogetherWith(ctx, game.ZoneGraveyard, effects.LegalTargetCardIDs(ctx),
					game.ZoneEntryOptions{}, game.TailRef{}, 0)
			}),
		effects.TargetCardInGraveyard("target creature card in your graveyard", effects.Creature(), effects.YouOwn()))
	effects.Register(effects.Spec{
		OracleID:                "b9ae25b7-66ad-4db6-953b-462ae1d6544f",
		Name:                    "Flamekin Village Square",
		Completeness:            effects.CompletenessFull,
		GrantedAlternativeCosts: []game.GrantedAlternativeCost{effects.EvokeForCreatureSpellsYouCastReducedBy(3)},
		Triggered:               []game.TriggeredAbility{chaos},
	})
}
