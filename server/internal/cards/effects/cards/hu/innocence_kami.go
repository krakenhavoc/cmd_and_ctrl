package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Innocence Kami — Creature — Spirit {3}{W}{W}, 2/3 (Champions of Kamigawa,
// #5603):
//
//	"{W}, {T}: Tap target creature.
//	 Whenever you cast a Spirit or Arcane spell, untap this creature."
//
// The tap ability is a plain {W}, {T} row on a creature (CR 302.6's summoning
// sickness applies). The cast trigger is the ki cycle's (ChkB1SpiritOrArcane)
// and untaps the Kami as it resolves, only if it is still that permanent
// (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dc9b963e-eae7-4919-a5a9-16aad04e4b22",
		Name:         "Innocence Kami",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}, {T}: Tap target creature.",
			Purpose: effects.TapsCreature(),
			Cost:    effects.Plus(effects.ManaCost("{W}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.TapTheFirstLegalTarget,
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.ChkB1SpiritOrArcane(), "Innocence Kami — untap this creature", effects.UntapThisPermanentEffect),
		},
	})
}
