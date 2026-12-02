package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Narcissism — Enchantment {2}{G} (Torment, #5612):
//
//	"{G}, Discard a card: Target creature gets +2/+2 until end of turn.
//	 {G}, Sacrifice this enchantment: Target creature gets +2/+2 until end
//	 of turn."
//
// Two activated abilities with one effect; the discard or the sacrifice
// is paid at announce (CR 602.2b) and the target, if still legal as the
// ability resolves (CR 608.2b), gets +2/+2 until end of turn.
//
// No simplification.
func init() {
	row := func(label string, cost game.AbilityCost) effects.ActivatedAbility {
		return effects.ActivatedAbility{
			Label:   label,
			Cost:    cost,
			Targets: effects.TargetCreature("target creature"),
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 2, 2)),
			Effect:  effects.PumpAndGrantFirstTarget(2, 2, "Narcissism — +2/+2 until end of turn"),
		}
	}
	effects.Register(effects.Spec{
		OracleID:     "59cd56d2-42f3-44de-b1b8-a5f9105dcaa8",
		Name:         "Narcissism",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			row("{G}, Discard a card: Target creature gets +2/+2 until end of turn.", effects.Plus(effects.ManaCost("{G}"), effects.DiscardACard())),
			row("{G}, Sacrifice this enchantment: Target creature gets +2/+2 until end of turn.", effects.Plus(effects.ManaCost("{G}"), effects.SacrificeThis())),
		},
	})
}
