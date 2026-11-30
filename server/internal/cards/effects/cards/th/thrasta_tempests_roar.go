package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thrasta, Tempest's Roar — Legendary Creature — Dinosaur {10}{G}{G}, 7/7
// (Modern Horizons 2, S82 seam trample-over-planeswalkers, #5458, #5501):
//
//	"This spell costs {3} less to cast for each other spell cast this turn.
//	 Trample, haste
//	 Trample over planeswalkers (This creature can deal excess combat damage
//	 to the controller of the planeswalker it's attacking.)
//	 Thrasta has hexproof as long as it entered this turn."
//
// The reduction counts every spell any player has cast this turn; Thrasta is
// not yet cast while its cost is determined (CR 601.2f), so it never counts
// itself. Trample over planeswalkers is the engine keyword (CR 702.19c): the
// damage a planeswalker it attacks doesn't need goes to that planeswalker's
// controller, and a planeswalker removed from combat sends all of it to the
// defending player (CR 702.19e). Hexproof is Drownyard Behemoth's
// "as long as it entered this turn" grant.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "19d258fb-4cda-4cbb-b07a-8b4670488867",
		Name:            "Thrasta, Tempest's Roar",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample", "haste", game.KeywordTrampleOverPlaneswalkers},
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessEach(func(q game.CostQuery) int {
				if q.Game == nil {
					return 0
				}
				return 3 * effects.GapB138SpellsCastThisTurnByAnyone(q.Game)
			}, "This spell costs {3} less to cast for each other spell cast this turn."),
		},
		Static: []game.StaticAbility{
			effects.KeywordGrant(func(target *game.Card, g *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID && g.EnteredThisTurn(source.InstanceID)
			}, "hexproof"),
		},
	})
}
