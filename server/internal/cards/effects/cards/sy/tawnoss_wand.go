package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tawnos's Wand — Artifact {4} (Antiquities, S82 OLD batch 884, #5640):
//
//	"{2}, {T}: Target creature with power 2 or less can't be blocked this turn."
//
// Sneaking Guide's ability: the power limit is a targeting restriction (a target
// whose power has risen above 2 by resolution is illegal, CR 608.2b), and the
// effect is a block restriction until end of turn (CR 509.1b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2138533a-d33c-477a-9765-7369d1ec30b0",
		Name:         "Tawnos's Wand",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}: Target creature with power 2 or less can't be blocked this turn.",
			Purpose: effects.ForTargets(effects.CantBeBlockedUntilEOT(0, 0, 0)),
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature with power 2 or less", effects.PowerLE(2)),
			Effect:  effects.OldB095TargetCantBeBlocked("Tawnos's Wand — can't be blocked this turn"),
		}},
	})
}
