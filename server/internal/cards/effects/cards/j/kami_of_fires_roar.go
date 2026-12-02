package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kami of Fire's Roar — Creature — Spirit {3}{R}, 2/3 (Champions of Kamigawa,
// #5603):
//
//	"Whenever you cast a Spirit or Arcane spell, target creature can't block
//	 this turn."
//
// The ki cycle's cast trigger (ChkB1SpiritOrArcane) with Beat a Path's
// until-end-of-turn "can't block" record on the one target, picked as the
// trigger goes on the stack. A creature that has left by resolution gets
// nothing (CR 608.2b); the record ends in the cleanup step (CR 514.2).
//
// No simplification.
func init() {
	const label = "Kami of Fire's Roar — target creature can't block this turn"
	effects.Register(effects.Spec{
		OracleID:     "c247382f-821e-4f3c-9d34-450794ce74c3",
		Name:         "Kami of Fire's Roar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WheneverYouCast(effects.ChkB1SpiritOrArcane(), label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if target := effects.FirstLegalBattlefieldTarget(ctx); target != uuid.Nil {
					return effects.RestrictUntilEOT{Target: target, Restrictions: game.CantBlock, Label: label}.Apply(ctx)
				}
				return nil
			}), effects.TargetCreature("target creature")),
		},
	})
}
