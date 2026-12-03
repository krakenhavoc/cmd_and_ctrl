package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Descend on the Prey — Sorcery, no mana cost (Face the Hydra / Battle the
// Horde boss-deck cards, tbth, #6479):
//
//	"Whenever a Minotaur attacks this turn, it gains first strike until end of
//	 turn and must be blocked this turn if able."
//
// A repeating delayed trigger (CR 603.7b) over every attacking Minotaur this
// turn, whoever controls it; each gains first strike and the "must be blocked
// if able" requirement (CR 509.1c) as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b0cb91a3-b38b-4afc-b873-17717e53e3ce",
		Name:         "Descend on the Prey",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DelayedOnEvent{
				Label:      "Descend on the Prey — the attacking Minotaur gains first strike and must be blocked if able",
				On:         []game.EventKind{game.EventAttack},
				Condition:  effects.S82OldE004AnyAttackerHasSubtype,
				CondParams: game.EffectParams{Name: ctx.TextSubtype("Minotaur")},
				Body:       effects.S82OldE005AttackerFirstStrikeMustBeBlocked,
				Repeats:    true,
			}.Apply(ctx)
		},
	})
}
