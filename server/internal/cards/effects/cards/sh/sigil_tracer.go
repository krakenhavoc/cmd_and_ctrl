package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sigil Tracer — Creature — Merfolk Wizard {1}{U}{U}, 2/2 (Morningtide, S82 OLD, #5592):
//
//	"{1}{U}, Tap two untapped Wizards you control: Copy target instant or
//	 sorcery spell. You may choose new targets for the copy."
//
// Aphetto Grifter's tap-two cost over Wizards beside a mana cost; the copy is
// Echo Mage's. The cost has no {T} symbol, so the Tracer may tap itself as one
// of the two and may be activated the turn it arrives (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "532ff38d-bf52-4e99-bf1c-254074e4d625",
		Name:         "Sigil Tracer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{1}{U}, Tap two untapped Wizards you control: Copy target instant or sorcery spell. You may choose new targets for the copy.",
			Cost:  effects.Plus(effects.ManaCost("{1}{U}"), effects.TapTwoUntapped("two untapped Wizards you control", "Wizard")),
			Targets: effects.TargetSpell("target instant or sorcery spell",
				effects.Or(effects.Instant(), effects.Sorcery())),
			Effect: effects.OldB381CopyTargetSpellTimes(1),
		}},
	})
}
