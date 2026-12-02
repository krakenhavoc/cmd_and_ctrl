package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Feral Deceiver — Creature — Spirit {3}{G}, 3/2 (Champions of Kamigawa, S82
// #5603):
//
//	"{1}: Look at the top card of your library.
//	 {2}: Reveal the top card of your library. If it's a land card, this
//	 creature gets +2/+2 and gains trample until end of turn. Activate only
//	 once each turn."
//
// The Deceiver cycle's two rows (s82_old_d107_helpers.go), with +2/+2 and
// trample as the boon.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c3b8ea58-d84f-4c60-9f72-e4ec389eb93c",
		Name:         "Feral Deceiver",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			effects.DeceiverLookAbility(),
			effects.DeceiverRevealAbility("Feral Deceiver", "this creature gets +2/+2 and gains trample",
				&game.Pump{Power: 2, Toughness: 2, Keywords: []string{"trample"}},
				func(ctx *effects.Context) error {
					return effects.UntilEndOfTurn(ctx, ctx.Source(), nil, "Feral Deceiver — +2/+2 and trample",
						game.ModifyPTMod(2, 2), game.AddKeywordsMod("trample"))
				}),
		},
	})
}
