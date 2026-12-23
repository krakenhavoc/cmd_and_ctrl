package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stormcloud Djinn — Creature — Djinn {4}{U}, 3/3 (Time Spiral, #5596):
//
//	"Flying
//	 This creature can block only creatures with flying.
//	 {R}{R}: This creature gets +2/+0 until end of turn and deals 1 damage to
//	 you."
//
// The block restriction is Zeppelin's (NemBlocksOnlyFlyers, judged as blockers
// are declared, CR 509.1b). The ability does both things in printed order: the
// pump on the Djinn, then 1 damage to the ability's controller from the Djinn,
// as it last existed if it has left (CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e0209690-71f1-41f3-860a-a0737edaf1f9",
		Name:            "Stormcloud Djinn",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		BlockRules:      effects.NemBlocksOnlyFlyers(effects.OnSelf()),
		Activated: []effects.ActivatedAbility{{
			Label: "{R}{R}: This creature gets +2/+0 until end of turn and deals 1 damage to you.",
			// passaudit9 (#7277): the body, so smart auto-pass reads a pump that
			// raises only this creature's power (#7194).
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 2}},
			Cost:    effects.ManaCost("{R}{R}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if err := (effects.BoostUntilEOT{Target: ctx.Source(), Power: 2, Label: "Stormcloud Djinn — +2/+0 until end of turn"}).Apply(ctx); err != nil {
					return err
				}
				return effects.DealDamage{Source: ctx.Source(), Target: ctx.Controller(), Amount: 1}.Apply(ctx)
			},
		}},
	})
}
