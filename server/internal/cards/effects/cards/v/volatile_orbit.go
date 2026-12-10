package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Volatile Orbit — Enchantment {R}{G} (Alchemy: Edge of Eternities, Arena; S82
// gap7 batch f209, #6479):
//
//	"When this enchantment enters, if you control a Planet, this enchantment
//	 deals 4 damage to any target.
//	 {1}{R}{G}, Sacrifice this enchantment: Conjure a card of your choice from
//	 the Planets Spellbook onto the battlefield tapped with eight charge
//	 counters on it. Activate only as a sorcery."
//
// The first is an intervening "if" (CR 603.4): no target is chosen without a
// Planet (a layered subtype read), and it is asked again as the ability
// resolves. The second offers the whole spellbook (S7-18, spellbooks.go,
// ConjureFromSpellbookOfYourChoice); the card enters tapped WITH eight charge
// counters (CR 122.6), placed as it enters, not after.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "171166dd-a2c5-4219-b6b8-fa3c9efdbece",
		Name:         "Volatile Orbit",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(
				effects.InterveningIfYou("you control a Planet", effects.ControlsA("Planet"),
					effects.WhenThisEnters("Volatile Orbit — 4 damage to any target", effects.SourceDealsDamageToEachLegalTarget(4))),
				effects.TargetAny()), effects.ForTargets(effects.DamageToTarget(0, 4))),
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "{1}{R}{G}, Sacrifice this enchantment: Conjure a card of your choice from the Planets Spellbook onto the battlefield tapped with eight charge counters on it. Activate only as a sorcery.",
			Cost:         effects.Plus(effects.ManaCost("{1}{R}{G}"), effects.SacrificeThis()),
			SorcerySpeed: true,
			Effect: effects.Do(effects.ConjureFromSpellbookOfYourChoice{
				Book: effects.CheckSpellbook("Volatile Orbit"), Zone: game.ZoneBattlefield, Tapped: true, CounterKind: game.CounterCharge, CounterN: 8,
			}),
		}},
	})
}
