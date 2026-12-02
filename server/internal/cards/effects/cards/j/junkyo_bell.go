package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Junkyo Bell — Artifact {4} (Champions of Kamigawa, #5603):
//
//	"At the beginning of your upkeep, you may have target creature you control
//	 get +X/+X until end of turn, where X is the number of creatures you
//	 control. If you do, sacrifice that creature at the beginning of the next
//	 end step."
//
// The creature is chosen as the upkeep trigger goes on the stack; "you may" is
// asked as it resolves. X is the number of creatures you control counted as it
// resolves (CR 608.2h), and the pump is one until-end-of-turn record on the
// target. If you do, a delayed trigger (CR 603.7) sacrifices that same object
// at the next end step, only if it is still the permanent that was pumped
// (CR 400.7); the sacrifice cannot be refused. A target that has left by
// resolution gets nothing, and nothing is sacrificed (CR 608.2b).
//
// No simplification.
func init() {
	const label = "Junkyo Bell — target creature you control gets +X/+X until end of turn, where X is the number of creatures you control; if you do, sacrifice it at the beginning of the next end step"
	effects.Register(effects.Spec{
		OracleID:     "2935b603-d459-4f50-b244-0746febaaacd",
		Name:         "Junkyo Bell",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.Optional(effects.AtYourUpkeep(label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				target := effects.FirstLegalBattlefieldTarget(ctx)
				if target == uuid.Nil {
					return nil
				}
				x := len(effects.PermanentsControlledByMatching(g, item.Controller, effects.Creature()))
				if err := (effects.BoostUntilEOT{Target: target, Power: x, Toughness: x, Label: "Junkyo Bell — +X/+X until end of turn"}).Apply(ctx); err != nil {
					return err
				}
				return effects.ScheduleDelayedTrigger{
					At:    game.StepEnd,
					Label: "Junkyo Bell — sacrifice that creature",
					Cards: []uuid.UUID{target},
					Body:  effects.SacrificeListedCardsBody,
				}.Apply(ctx)
			}), "Junkyo Bell — have the target creature get +X/+X, then sacrifice it?"),
				effects.TargetCreature("target creature you control", effects.YouControl())),
		},
	})
}
