package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lukamina, Bear Form — Legendary Creature — Bear Druid {2}{G}{G}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f141, #6479), a specialized
// Lukamina, Moon Druid (S7-07):
//
//	"Trample
//	 Other creatures you control get +1/+1 and have trample.
//	 When Lukamina, Bear Form dies, it unspecializes. If it unspecializes this
//	 way, return it to the battlefield tapped."
//
// The anthem is "other creatures you control" (Ulvenwald Behemoth's). The dies
// trigger unspecializes the card in the graveyard (UnspecializeForEffect) and,
// only if it did, returns it tapped.
func init() {
	others := effects.TribeFilter{Others: true, YoursOnly: true}
	effects.Register(effects.Spec{
		OracleID:        "f5f80c00-464b-4758-897a-b0c5ebfc7488",
		Name:            "Lukamina, Bear Form",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Static: []game.StaticAbility{
			effects.TribalAnthem(others, 1, 1),
			effects.TribalKeywordGrant(others, "trample"),
		},
		Triggered: []game.TriggeredAbility{effects.LukaminaDies("Lukamina, Bear Form")},
	})
}
