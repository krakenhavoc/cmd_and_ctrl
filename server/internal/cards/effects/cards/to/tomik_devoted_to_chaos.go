package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tomik, Devoted to Chaos — Legendary Creature — Human Advisor {2}{W}, 3/1
// (Mystery Booster playtest, S82 GAP7 batch f238, seam S7-22, #6479):
//
//	"Law and Ardor — If Tomik, Devoted to Chaos is your commander, a Ral
//	 card can also be your commander.
//	 Flying, lifelink
//	 Ral planeswalkers' loyalty abilities you activate cost an additional +1
//	 to activate."
//
// Law and Ardor is a deck-construction rule (CR 903.3a): the deck checker
// pairs Tomik with a Ral card as the second commander
// (deck/commander_variants.go). The static is Carth the Lion's loyalty-cost
// addition (Spec.LoyaltyCostAdd, CR 606.5) limited to planeswalkers with the
// Ral subtype (Spec.LoyaltyCostAddSubtype, S7-22): a Ral's −1 is a 0 and its
// +1 a +2, and every other planeswalker's abilities are unchanged.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:              "e116a689-23c4-484e-8df4-4d4041d70b87",
		Name:                  "Tomik, Devoted to Chaos",
		Completeness:          effects.CompletenessFull,
		PrintedKeywords:       []string{"flying", "lifelink"},
		LoyaltyCostAdd:        1,
		LoyaltyCostAddSubtype: "Ral",
	})
}
