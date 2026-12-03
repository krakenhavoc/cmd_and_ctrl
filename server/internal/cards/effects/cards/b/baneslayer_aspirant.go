package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Baneslayer Aspirant — Creature — Human Soldier {1}{W}, 2/2 (Mystery Booster 2
// playtest, S82 gap7 f037, #6479):
//
//	"Baneslayer Aspirant gets +3/+3 and has flying, first strike, and lifelink
//	 as long as you have one or more emblems."
//
// Two statics gated on the controller's emblem count (conspiracies share the
// command-zone container and are not emblems: Game.EmblemsForPlayer skips
// them): a layer 7c +3/+3 on the Aspirant and a layer 6 grant of three
// keywords. Creating an emblem recomputes the layers, so the bonus appears the
// moment the emblem does.
//
// No simplification.
func init() {
	haveEmblem := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return source != nil && target.InstanceID == source.InstanceID && len(g.EmblemsForPlayer(source.Controller)) > 0
	}
	grant := effects.B16GrantKeywords(haveEmblem, "flying", "first strike", "lifelink")
	grant.Label = "As long as you have one or more emblems, Baneslayer Aspirant has flying, first strike, and lifelink."
	effects.Register(effects.Spec{
		OracleID:     "d4c14052-1e5f-4ae4-a1b7-31876ebe6ca8",
		Name:         "Baneslayer Aspirant",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Label:     "As long as you have one or more emblems, Baneslayer Aspirant gets +3/+3.",
				Layer:     game.Layer7PT,
				SubLayer:  game.SubLayer7C_Modify,
				AppliesTo: haveEmblem,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Power += 3
					c.Toughness += 3
				},
			},
			grant,
		},
	})
}
