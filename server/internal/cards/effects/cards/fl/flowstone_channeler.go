package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Flowstone Channeler — Creature — Human Spellshaper {2}{R}, 2/2 (Time Spiral,
// S82 OLD gap batch d095, #5596):
//
//	"{1}{R}, {T}, Discard a card: Target creature gets +1/-1 and gains haste
//	 until end of turn."
//
// The discard is a cost paid as the ability is activated, with the mana and the
// tap. The +1/-1 and the haste are two until-end-of-turn effects on the same
// target, which is judged again as the ability resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "91818ad0-b22a-423c-bed6-a285f2f8c9d4",
		Name:         "Flowstone Channeler",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{R}, {T}, Discard a card: Target creature gets +1/-1 and gains haste until end of turn.",
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "haste")),
			Cost:    effects.Plus(effects.ManaCost("{1}{R}"), effects.TapCost(), effects.DiscardACard()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.NeoB07TargetGetsUntilEOT("Flowstone Channeler", 1, -1, "haste"),
		}},
	})
}
