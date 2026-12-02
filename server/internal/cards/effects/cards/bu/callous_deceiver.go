package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Callous Deceiver — Creature — Spirit {2}{U}, 1/3 (Champions of Kamigawa, S82
// #5603):
//
//	"{1}: Look at the top card of your library.
//	 {2}: Reveal the top card of your library. If it's a land card, this
//	 creature gets +1/+0 and gains flying until end of turn. Activate only
//	 once each turn."
//
// The Deceiver cycle's two rows (s82_old_d107_helpers.go), with flying as the
// boon.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e446bfa6-54b8-4dfa-98d3-023d12b7543d",
		Name:         "Callous Deceiver",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			effects.DeceiverLookAbility(),
			effects.DeceiverRevealAbility("Callous Deceiver", "this creature gets +1/+0 and gains flying",
				&game.Pump{Power: 1, Keywords: []string{"flying"}},
				func(ctx *effects.Context) error {
					return effects.UntilEndOfTurn(ctx, ctx.Source(), nil, "Callous Deceiver — +1/+0 and flying",
						game.ModifyPTMod(1, 0), game.AddKeywordsMod("flying"))
				}),
		},
	})
}
