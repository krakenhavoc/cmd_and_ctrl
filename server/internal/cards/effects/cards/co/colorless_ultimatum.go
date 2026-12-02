package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Colorless Ultimatum — Sorcery {2}{C}{C}{C}{2} (Unknown Event, S82 gap7
// f054, #6479):
//
//	"Each opponent exiles half the cards in their library, rounded up. Until
//	 end of turn, creatures you control gain annihilator 1."
//
// The cost is the printed one: seven mana of which three are colorless-only
// {C}. Each opponent's count is read as the spell resolves and the cards
// come off the top of that library, in seat order; with an empty library
// nothing is exiled. The creatures are fixed as it resolves (CR 611.2c), so
// one that arrives later does not get annihilator.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "941c2669-6334-49cd-aa01-c53236eb8f44",
		Name:         "Colorless Ultimatum",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			for _, opp := range ctx.Opponents() {
				p := ctx.PlayerByID(opp)
				if p == nil || p.Library == nil {
					continue
				}
				if n := (p.Library.Size() + 1) / 2; n > 0 {
					if err := ctx.Game.ExileTopKeyedForEffect(opp, opp, n, game.KeyedTail{}); err != nil {
						return err
					}
				}
			}
			return effects.GrantKeywordUntilEOT{Match: effects.And(effects.Creature(), effects.YouControl()), Keywords: []string{"annihilator 1"},
				Label: "Colorless Ultimatum — annihilator 1"}.Apply(ctx)
		},
	})
}
