package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Consuming Rage — Sorcery, no mana cost (Face the Hydra / Battle the Horde boss-deck cards, tbth, #6479):
//
//	"Whenever a Minotaur attacks this turn, it gets +2/+0 until end of turn.
//	 Destroy that creature at end of combat."
//
// A repeating delayed trigger (CR 603.7b) watching every attacking Minotaur
// this turn, whoever controls it. Each one gets +2/+0 as the trigger resolves,
// and a second delayed trigger at the beginning of this combat's end of combat
// step (CR 511.2) destroys it, unless it has left the battlefield by then.
// The card has no mana cost, so no player can cast it; it is built for the
// boss deck that does.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "be836ed0-fe0e-40a0-a7f2-cad50d36cee8",
		Name:         "Consuming Rage",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DelayedOnEvent{
				Label:      "Consuming Rage — the attacking Minotaur gets +2/+0 and is destroyed at end of combat",
				On:         []game.EventKind{game.EventAttack},
				Condition:  effects.S82OldE004AnyAttackerHasSubtype,
				CondParams: game.EffectParams{Name: ctx.TextSubtype("Minotaur")},
				Body:       effects.S82OldE004ConsumingRageBody,
				Repeats:    true,
			}.Apply(ctx)
		},
	})
}
