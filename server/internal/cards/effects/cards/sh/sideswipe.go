package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sideswipe — Instant {1}{R} (Champions of Kamigawa, #5603):
//
//	"You may change any targets of target Arcane spell."
//
// Goblin Flectomancer's retarget with an Arcane clause: CR 115.7a, every slot
// of the spell may move, and declining is allowed.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "07180afc-5c63-42e0-907b-0ed52f777165",
		Name:         "Sideswipe",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect | game.AnswerRemove},
		Targets:      effects.TargetSpell("target Arcane spell", effects.Subtype("Arcane")),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetCard {
				return nil
			}
			return effects.ChangeTargets{
				StackID:  item.Targets[0].ID,
				Policy:   game.RetargetChooseNew,
				Optional: true,
				Reason:   "Sideswipe — change the targets",
			}.Apply(ctx)
		},
	})
}
