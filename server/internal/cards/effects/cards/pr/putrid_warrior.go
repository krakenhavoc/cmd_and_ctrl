package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Putrid Warrior — Creature — Zombie Soldier Warrior {W}{B}, 2/2
// (Apocalypse, #5614):
//
//	"Whenever this creature deals damage, choose one —
//	 • Each player loses 1 life.
//	 • Each player gains 1 life."
//
// El-Hajjâj's reading of "deals damage" (thisDealtDamage): one trigger
// for all the damage the Warrior deals at one time, combat or not, to
// players and permanents. The mode is a real "choose one" on the
// trigger (TriggeredAbility.Modes), picked as it is put on the stack
// (CR 700.2b). "Each player" is every player still in the game, the
// controller included (eachPlayerLifeChanges).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6ec24c24-7e87-4c12-b94e-3cd5b184beb5",
		Name:         "Putrid Warrior",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches:     []game.EventKind{game.EventDealDamage},
			AppliesTo:   effects.ThisDealtDamage,
			Key:         "Putrid Warrior — each player loses 1 life, or each player gains 1 life",
			DamageWatch: game.DamageWatch{BySelf: true},
			AtBatchEnd:  effects.ThatMuchDamageDealtAtLeast(1),
			Effect:      func(*game.Game, *game.StackItem) error { return nil },
			Modes: effects.ChooseOne(
				effects.ModeDoing("Each player loses 1 life.", nil,
					func(_ *game.StackItem, ctx *effects.Context, _ int) error {
						return effects.EachPlayerLifeChanges(ctx, -1)
					}),
				effects.ModeDoing("Each player gains 1 life.", nil,
					func(_ *game.StackItem, ctx *effects.Context, _ int) error {
						return effects.EachPlayerLifeChanges(ctx, 1)
					}),
			),
		}},
	})
}
