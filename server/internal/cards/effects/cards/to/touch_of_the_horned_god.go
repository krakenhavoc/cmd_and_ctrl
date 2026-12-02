package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Touch of the Horned God — Sorcery, no mana cost (Face the Hydra / Battle the
// Horde boss-deck cards, tbth, #6479):
//
//	"Whenever a Minotaur attacks this turn, it gains deathtouch until end of turn."
//
// A repeating delayed trigger (CR 603.7b) over every attacking Minotaur this
// turn, whoever controls it; each gains deathtouch as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "aff2baa7-e129-4579-9022-59d8fbee4d63",
		Name:         "Touch of the Horned God",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DelayedOnEvent{
				Label:      "Touch of the Horned God — the attacking Minotaur gains deathtouch",
				On:         []game.EventKind{game.EventAttack},
				Condition:  effects.S82OldE004AnyAttackerHasSubtype,
				CondParams: game.EffectParams{Name: ctx.TextSubtype("Minotaur")},
				Body:       effects.S82OldE005AttackerDeathtouch,
				Repeats:    true,
			}.Apply(ctx)
		},
	})
}
