package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hasran Ogress — Creature — Ogre {B}{B}, 3/2 (Arabian Nights, S82 OLD batch 893, #5641):
//
//	"Whenever this creature attacks, it deals 3 damage to you unless you pay {2}."
//
// The attack trigger asks its controller as it resolves (CR 118.12); declining, or being short,
// has the Ogress deal 3 damage to them.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a57d4a9d-4ac5-4a68-adb9-a73754034d7c",
		Name:         "Hasran Ogress",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Hasran Ogress — 3 damage to you unless you pay {2}",
				func(g *game.Game, item *game.StackItem) error {
					return effects.PayUnless{
						Chooser:  item.Controller,
						Cost:     "{2}",
						Question: "Hasran Ogress — pay {2} or take 3 damage?",
						Else:     hasranOgressDamage,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var hasranOgressDamage = effects.PayUnlessElse("pay-unless/hasran-ogress-damage", func(ctx *effects.Context, r game.PayUnlessAnswer) error {
	return effects.DealDamage{Source: r.Source, Target: r.Chooser, Amount: 3}.Apply(ctx)
})
