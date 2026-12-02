package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Brutal Deceiver — Creature — Spirit {2}{R}, 2/2 (Champions of Kamigawa, S82
// #5603):
//
//	"{1}: Look at the top card of your library.
//	 {2}: Reveal the top card of your library. If it's a land card, this
//	 creature gets +1/+0 and gains first strike until end of turn. Activate
//	 only once each turn."
//
// The Deceiver cycle's two rows (s82_old_d107_helpers.go): the look is
// private to the controller, and the reveal is public; the boon applies only
// when the revealed card is a land card, once each turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "578e0577-0ad8-4bfb-a317-9684c508770a",
		Name:         "Brutal Deceiver",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			effects.DeceiverLookAbility(),
			effects.DeceiverRevealAbility("Brutal Deceiver", "this creature gets +1/+0 and gains first strike",
				&game.Pump{Power: 1, Keywords: []string{"first strike"}},
				func(ctx *effects.Context) error {
					return effects.UntilEndOfTurn(ctx, ctx.Source(), nil, "Brutal Deceiver — +1/+0 and first strike",
						game.ModifyPTMod(1, 0), game.AddKeywordsMod("first strike"))
				}),
		},
	})
}
