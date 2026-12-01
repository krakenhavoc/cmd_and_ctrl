package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Force of Nature — Creature — Elemental {2}{G}{G}{G}{G}, 8/8 (Limited Edition Alpha, S82 OLD b900, #5642):
//
//	"Trample
//	 At the beginning of your upkeep, this creature deals 8 damage to you
//	 unless you pay {G}{G}{G}{G}."
//
// Minion of Tevesh Szat's upkeep payment (UpkeepPayUnless) with the damage as
// the unpaid branch.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e3c4c27d-f263-4c69-a4fe-2928136ff68b",
		Name:            "Force of Nature",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Force of Nature — 8 damage to you unless you pay {G}{G}{G}{G}",
				func(g *game.Game, item *game.StackItem) error {
					return effects.UpkeepPayUnless{
						Chooser:  item.Controller,
						Cost:     "{G}{G}{G}{G}",
						Question: "Force of Nature — pay {G}{G}{G}{G} or take 8 damage?",
						Else:     forceOfNatureDamage,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var forceOfNatureDamage = effects.PayUnlessElse("pay-unless/old-b900-force-of-nature-damage", func(ctx *effects.Context, r game.PayUnlessAnswer) error {
	return effects.DealDamage{Source: r.Source, Target: r.Chooser, Amount: 8}.Apply(ctx)
})
