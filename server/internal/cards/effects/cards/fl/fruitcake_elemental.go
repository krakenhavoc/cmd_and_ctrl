package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fruitcake Elemental — Creature — Elemental {1}{G}{G}, 7/7 (Holiday Hijinks, S82 gap7 batch f044,
// #6479):
//
//	"Fruitcake Elemental is indestructible.
//	 At the end of your turn, Fruitcake Elemental deals 7 damage to you.
//	 {3}: Target player gains control of Fruitcake Elemental."
//
// The damage is dealt by the Elemental to its controller as the trigger resolves (the controller
// at the end of their turn, "you"). The control change has no stated duration (CR 611.2a), so it
// lasts until someone else takes it, and is pinned to the Elemental as the object it is now.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2fa739c6-c1c4-4e08-bbe3-43bfee94d0c3",
		Name:            "Fruitcake Elemental",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"indestructible"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Fruitcake Elemental — deals 7 damage to you",
				func(g *game.Game, item *game.StackItem) error {
					return g.DealDamageToPlayerForEffect(item.SourceCardID, item.Controller, 7)
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}: Target player gains control of Fruitcake Elemental.",
			Cost:    effects.ManaCost("{3}"),
			Targets: effects.TargetPlayer("target player"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				player, ok := effects.FirstLegalPlayerTarget(ctx)
				if !ok {
					return nil
				}
				return effects.GainControl{
					Target:     ctx.Source(),
					Controller: player,
					Duration:   game.IndefiniteDuration(),
					Label:      "Fruitcake Elemental — gain control",
				}.Apply(ctx)
			},
		}},
	})
}
