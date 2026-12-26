package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hellkite Charger — Creature — Dragon {4}{R}{R}, 5/5:
//
//	"Flying, haste
//	 Whenever this creature attacks, you may pay {5}{R}{R}. If you do,
//	 untap all attacking creatures and after this phase, there is an
//	 additional combat phase."
//
// The payment is MayPay held in the step it was asked in (InThisStep),
// so the answer is given before the combat it is about can end: "after
// this phase" is the combat in progress, and an answer that arrived in
// the next main phase would add the combat after the wrong phase. The
// additional combat has no main phase before it (ADR 0059 sub-PR 2b,
// #753). It attacks again in the added combat and asks again, which is
// how the card goes infinite with enough mana.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d4f28a4b-d821-4132-bdec-4c528318f8e2",
		Name:            "Hellkite Charger",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "haste"},
		Triggered: []game.TriggeredAbility{
			// #8300: the combat it adds is the attackers', untapped.
			effects.TriggerWithPurpose(effects.WheneverThisAttacks("Hellkite Charger — pay {5}{R}{R} for an additional combat", func(g *game.Game, item *game.StackItem) error {
				return effects.MayPay{
					Chooser:    item.Controller,
					Cost:       "{5}{R}{R}",
					Question:   "Hellkite Charger — pay {5}{R}{R} to untap all attacking creatures and get an additional combat phase?",
					Then:       HellkiteChargerExtraCombat,
					InThisStep: true,
				}.Apply(effects.NewContext(g, item))
			}), game.Purpose{ExtraCombat: 1, ExtraCombatAttackers: game.ExtraCombatAttacked}),
		},
	})
}

// hellkiteChargerExtraCombat is the paid half, keyed (#4264): the step
// anchor and the key leave the prompt without a closure, so a table
// waiting on the payer is a restore point.
var HellkiteChargerExtraCombat = effects.PayUnlessBranches("pay-unless/hellkite-charger-extra-combat",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		return effects.UntapAttackersThenExtraCombat(ctx)
	}, nil)
