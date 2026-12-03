package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fear of Fear Itself — Enchantment Creature — Nightmare {2}{B}{B}, 4/4 (Unknown
// Event, S82 gap7 batch f057, #6479):
//
//	"{2}: Target creature gains fear until end of turn. (It can't be blocked
//	 except by artifact creatures and/or black creatures.)"
//
// Bane's Invoker's activated grant with the engine's fear keyword.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a8ab0a68-5b08-4b03-b8e1-ef145447079d",
		Name:         "Fear of Fear Itself",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}: Target creature gains fear until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "fear")),
			Cost:    effects.ManaCost("{2}"),
			Targets: effects.TargetCreature("target creature"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"fear"}, Label: "Fear of Fear Itself — fear"}.Apply(ctx)
			},
		}},
	})
}
