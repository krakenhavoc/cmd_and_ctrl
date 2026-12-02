package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sangrophage — Creature — Zombie {B}{B}, 3/3 (Time Spiral, #5596):
//
//	"At the beginning of your upkeep, tap this creature unless you pay 2 life."
//
// Sirocco's pay-life prompt (CR 118.12) asked of the controller as the trigger
// resolves: a yes pays 2 life and leaves it untapped; a no, or a controller who
// cannot pay (CR 119.4), taps it. The trigger does nothing if the Sangrophage has left
// the battlefield by the time it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5d03e6a7-81ea-47d3-add7-8dfdbbfec6d3",
		Name:         "Sangrophage",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Sangrophage — tap this creature unless you pay 2 life", func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				return effects.B23PayLifeUnless{
					Chooser:  item.Controller,
					Life:     2,
					Question: "Sangrophage — pay 2 life? (Otherwise it becomes tapped)",
					Else:     sangrophageTap,
					Carry:    []uuid.UUID{item.SourceCardID},
				}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}

// sangrophageTap is the decline: tap the Sangrophage if it is still the same
// permanent. An on-disk key: never renamed, never reused.
var sangrophageTap = effects.PayUnlessBranches("pay-unless/sangrophage-tap", nil,
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		if len(r.Carry) == 0 || !effects.OnBattlefield(ctx.Game, r.Carry[0]) {
			return nil
		}
		return ctx.Game.TapTargetForEffect(r.Carry[0])
	})
