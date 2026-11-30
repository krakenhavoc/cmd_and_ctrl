package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Season of the Witch — Enchantment {B}{B}{B} (The Dark, S82 OLD b862, #5638):
//
//	"At the beginning of your upkeep, sacrifice this enchantment unless you pay
//	 2 life.
//	 At the beginning of the end step, destroy all untapped creatures that
//	 didn't attack this turn, except for creatures that couldn't attack."
//
// The upkeep line is Barrow Ghoul's pay-unless with a life payment: declining,
// or a life total that can't pay (CR 119.4, 119.8), sacrifices it, and the
// table is held in the upkeep. The end-step line fires at every player's end
// step and destroys, all at once, each creature that is untapped, did not
// attack this turn and could have been declared as an attacker (#6211,
// Game.CouldHaveAttackedThisTurnForEffect, CR 508.1a, 508.1c): a creature that
// was tapped, summoning sick or barred from attacking, or that arrived after
// attackers were declared, is spared, and on a turn with no combat nothing is
// destroyed.
//
// No simplification.
func init() {
	pay := effects.LifePayment(2)
	sweep := effects.On(game.EventBeginEndStep, effects.AnyPlayer, "Season of the Witch — destroy all untapped creatures that didn't attack this turn, except for creatures that couldn't attack",
		effects.Do(effects.Instruction(func(ctx *effects.Context) error {
			return effects.DestroyAllMatching{Match: func(g *game.Game, _ uuid.UUID, c game.Card) bool {
				return c.IsCreature() && !c.Tapped && !g.AttackedThisTurn(c.InstanceID) && g.CouldHaveAttackedThisTurnForEffect(c.InstanceID)
			}}.Apply(ctx)
		})))
	sweep.Purpose = game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDestroy, Partial: true}}
	effects.Register(effects.Spec{
		OracleID:     "307813c5-c3a8-46c5-8ed4-3b244dd169dc",
		Name:         "Season of the Witch",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Season of the Witch — sacrifice it unless you pay 2 life",
				func(g *game.Game, item *game.StackItem) error {
					return effects.UpkeepPayUnless{
						Chooser:  item.Controller,
						Cost:     pay.Words,
						Action:   pay.Action,
						Question: "Season of the Witch — pay 2 life or sacrifice Season of the Witch?",
						Else:     effects.UpkeepSacrificeSource,
					}.Apply(effects.NewContext(g, item))
				}),
			sweep,
		},
	})
}
