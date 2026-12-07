package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Eladamri — Vanguard (Vanguard series, hand -1, life +15):
//
//	"{0}: The next 1 damage that would be dealt to target creature you control
//	 is dealt to you instead."
//
// An activated ability of a vanguard, activated from its owner's command zone
// (CR 902.7, ADR 0232): Vassal's Duty's one-point charged redirection (CR
// 615.7, 614.9) from a creature its owner controls to its owner, with no
// mana cost, so it can be activated as often as its owner has priority, each
// time for one more point. A target gone by resolution gets no shield (CR
// 608.2b). No simplification.
func init() {
	row := effects.RedirectRow("{0}: The next 1 damage that would be dealt to target creature you control is dealt to you instead.",
		effects.ManaCost("{0}"), effects.TargetCreature("target creature you control", effects.YouControl()),
		effects.RedirectDamage{Protect: effects.ShieldTheTarget, Amount: 1, To: effects.RedirectToYou})
	row.Zones = effects.VanguardZone
	effects.Register(effects.Spec{
		OracleID:     "d66efdde-c3e1-4195-85cb-2facf58b33f7",
		Name:         "Eladamri",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{row},
	})
}
