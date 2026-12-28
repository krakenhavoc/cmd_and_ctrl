package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Revive the Fallen — Sorcery {1}{B} (Morningtide, #5592):
//
//	"Return target creature card from a graveyard to its owner's hand. Clash with an
//	 opponent. If you win, return Revive the Fallen to its owner's hand. (Each
//	 clashing player reveals the top card of their library, then puts that card on
//	 their choice of the top or bottom. A player wins if their card had a greater
//	 mana value.)"
//
// A creature card from any graveyard returns to its owner's hand, then the clash of
// Release the Ants, whose win marks the resolving spell so that its card goes to its
// owner's hand (OldD060ClashWonReturnSpell). With the one target illegal as this
// resolves the whole spell does nothing, clash included (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2f857ef6-c1e5-4b85-b3fb-8163be4895b5",
		Name:         "Revive the Fallen",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		Targets:      effects.TargetCardInGraveyard("target creature card from a graveyard", effects.Creature()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			targets := ctx.LegalTargets()
			if len(targets) == 0 {
				return nil
			}
			return effects.ReturnToHandThen(ctx.Game, []uuid.UUID{targets[0].ID}, ctx.ItemTail(reviveTheFallenReturned))
		},
	})
}

// reviveTheFallenReturned is the clash, once the card has moved. An on-disk
// key: never renamed, never reused.
var reviveTheFallenReturned = effects.CardTail("revive-the-fallen/returned", func(ctx *effects.Context, _ game.TailOutcome) error {
	return effects.OldD060ClashThenReturnSpell(ctx)
})
