package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Chorus of the Conclave — Legendary Creature — Dryad {4}{G}{G}{W}{W}, 3/8
// (Commander, #5574):
//
//	"Forestwalk (This creature can't be blocked as long as defending
//	 player controls a Forest.)
//	 As an additional cost to cast creature spells, you may pay any
//	 amount of mana. If you do, that creature enters with that many
//	 additional +1/+1 counters on it."
//
// The second ability is PayAnyAmountForCountersOnCreatureSpells
// (granted_any_amount_counters.go): each creature spell its controller
// casts offers a {1} that may be paid any number of times (CR 601.2b),
// and the creature enters with one more +1/+1 counter per {1} paid (CR
// 614.1c), even if Chorus has left the battlefield by then.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:             "e4e6ffab-3f0c-43f8-b1c3-b59c7fcb095d",
		Name:                 "Chorus of the Conclave",
		Completeness:         effects.CompletenessFull,
		PrintedKeywords:      []string{"forestwalk"},
		GrantedOptionalCosts: []game.GrantedOptionalCost{effects.PayAnyAmountForCountersOnCreatureSpells("Chorus of the Conclave")},
	})
}
