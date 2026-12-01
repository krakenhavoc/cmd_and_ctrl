package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Swell of Courage — Instant {3}{W}{W} (Duel Decks: Elspeth vs. Tezzeret, S82
// OLD gap batch c020, #5578):
//
//	"Creatures you control get +2/+2 until end of turn.
//	 Reinforce X—{X}{W}{W} ({X}{W}{W}, Discard this card: Put X +1/+1 counters
//	 on target creature.)"
//
// Overrun's pump without the trample: one set of creatures locked as it
// resolves (CR 611.2c), +2/+2 until end of turn. The reinforce row is Wren's
// Run Hydra's: a hand ability whose cost carries {X}, which works only while
// the card is in its owner's hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "60033841-71c7-4370-a2bc-e570a5c100ea",
		Name:         "Swell of Courage",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.BoostUntilEOT{
				Match: effects.And(effects.Creature(), effects.YouControl()), Power: 2, Toughness: 2,
				Label: "Swell of Courage — creatures you control get +2/+2",
			}.Apply(ctx)
		},
		Activated: []effects.ActivatedAbility{
			effects.S82OldB37ReinforceX("{X}{W}{W}", "Reinforce X—{X}{W}{W} ({X}{W}{W}, Discard this card: Put X +1/+1 counters on target creature.)"),
		},
	})
}
