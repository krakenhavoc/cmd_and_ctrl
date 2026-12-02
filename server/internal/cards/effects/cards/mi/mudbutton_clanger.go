package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mudbutton Clanger — Creature — Goblin Warrior {R}, 1/1 (Morningtide, #5592):
//
//	"Kinship — At the beginning of your upkeep, you may look at the top card of
//	 your library. If it shares a creature type with this creature, you may
//	 reveal it. If you do, this creature gets +1/+1 until end of turn."
//
// Kinship is OldD058Kinship; the reward is the shared "this creature gets +P/+T
// until end of turn" body, which does nothing if the creature has left the
// battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b57e13ac-12fc-4b6a-9ca4-3ffb60c6b6ad",
		Name:         "Mudbutton Clanger",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OldD058Kinship("Mudbutton Clanger", "may/old-d059-mudbutton-clanger-reveal", func(ctx *effects.Context) error {
				return effects.ThisCreatureUntilEOT("Mudbutton Clanger — +1/+1", 1, 1)(ctx.Game, ctx.Item)
			}),
		},
	})
}
