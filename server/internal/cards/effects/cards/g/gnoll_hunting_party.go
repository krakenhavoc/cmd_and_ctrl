package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gnoll Hunting Party — Creature — Gnoll {5}{R}, 4/4 (Alchemy Horizons:
// Baldur's Gate; S82 GAP7 batch f190, #6479):
//
//	"This spell costs {1} less to cast for each creature you attacked with
//	 this turn.
//	 Double team
//	 As long as it's your turn, Gnoll Hunting Party has first strike."
//
// The discount is Search Party Captain's, read at CR 601.2f off this
// turn's attack record (Game.DistinctAttackersThisTurn): a creature that
// attacked in two combats counts once, one put onto the battlefield
// attacking was never declared (CR 508.4), and it reduces generic mana
// only, so the spell never costs less than {R}. Double team is the engine
// keyword (S7-15). The first strike is Bearer of Glory's layer-6 grant on
// its controller's own turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "207ffafa-f73d-4cc9-af4d-48b0ba6e97fb",
		Name:            "Gnoll Hunting Party",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDoubleTeam},
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessForEachCreatureYouAttackedWith(),
		},
		Static: []game.StaticAbility{
			effects.KeywordGrant(func(target *game.Card, g *game.Game, source *game.Card) bool {
				return effects.ThisPermanent(target, g, source) && effects.IsActivePlayer(g, source.Controller)
			}, "first strike"),
		},
	})
}
