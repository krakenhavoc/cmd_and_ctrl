package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Attempted Murder — Sorcery {X}{B}{B} (The List / PLST reprint,
// S82 gap batch d130, #5459):
//
//	"Choose target creature. Roll X six-sided dice. For each even result, put
//	 two -1/-1 counters on that creature. For each odd result, create a 1/2
//	 blue Bird creature token with flying named Storm Crow."
//
// The creature is chosen as the spell is cast (CR 601.2c) and rides the roll's
// tail; each kept die is judged on its own natural result (CR 706.2): an even
// one puts two -1/-1 counters on the creature if it is still on the battlefield
// (CR 608.2b), an odd one makes a Storm Crow for the spell's controller.
// X = 0 rolls nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "89e90361-822f-42b6-9ed9-d94e6d24fb95",
		Name:         "Attempted Murder",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
				return nil
			}
			x := ctx.X()
			if x <= 0 {
				return nil
			}
			return effects.RollDice{Sides: 6, N: x, Then: attemptedMurderRolled, TailCarry: []uuid.UUID{item.Targets[0].ID}}.Apply(ctx)
		},
	})
}

// attemptedMurderRolled reads each kept die: even puts two -1/-1 counters on
// the chosen creature, odd creates a Storm Crow. An on-disk key.
var attemptedMurderRolled = effects.CardTail("dice/attempted-murder-rolled", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Tail.Carry) == 0 {
		return nil
	}
	creature := o.Tail.Carry[0]
	for _, n := range o.Rolls {
		if n%2 == 0 {
			if err := (effects.AddCounter{Target: creature, Kind: game.CounterMinusOne, N: 2}).Apply(ctx); err != nil {
				return err
			}
			continue
		}
		if err := (effects.CreateToken{Template: effects.TokenCard("1/2 blue Bird with flying named Storm Crow"), N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
