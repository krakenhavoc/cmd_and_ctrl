package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Master of the Wild Hunt Avatar — Vanguard (MTGO Vanguard, hand +1, life +3):
//
//	"{2}{G}: Create a green creature token that's a 2/2 Wolf, a 2/3
//	 Antelope with forestwalk, a 3/2 Cat with shroud, or a 4/4 Rhino with
//	 trample, chosen at random."
//
// An activated ability of a vanguard, from its owner's command zone (CR
// 902.7, ADR 0232). The token is one of four, drawn from the keyed pick
// stream, so an undo or a restore replays it. No simplification.
func init() {
	keys := []string{"2/2 green Wolf", "2/3 green Antelope with forestwalk", "3/2 green Cat with shroud", "4/4 green Rhino with trample"}
	effects.Register(effects.Spec{
		OracleID:     "f6e87b33-499a-4396-9935-6a9fc94dcb45",
		Name:         "Master of the Wild Hunt Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{G}: Create a green creature token that's a 2/2 Wolf, a 2/3 Antelope with forestwalk, a 3/2 Cat with shroud, or a 4/4 Rhino with trample, chosen at random.",
			Zones:   effects.VanguardZone,
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker, Tokens: 1},
			Cost:    effects.ManaCost("{2}{G}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				i := g.ChooseIndexAtRandomForEffect(effects.RandomDraw(ctx), len(keys))
				if i < 0 {
					return nil
				}
				return effects.CreateToken{Template: effects.TokenCard(keys[i]), N: 1}.Apply(ctx)
			},
		}},
	})
}
