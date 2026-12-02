package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gempalm Avenger — Creature — Human Soldier {5}{W}, 3/5 (Legions, S82 OLD gap
// batch d033, #5609):
//
//	"Cycling {2}{W} ({2}{W}, Discard this card: Draw a card.)
//	 When you cycle this card, Soldier creatures get +1/+1 and gain first strike
//	 until end of turn."
//
// The cycle trigger fires from the graveyard (CR 702.29c). It affects every
// Soldier creature on the battlefield, any player's, as it resolves (CR 611.2c),
// so a Soldier that enters afterwards is not pumped.
//
// No simplification.
func init() {
	const label = "Gempalm Avenger — cycled: Soldier creatures get +1/+1 and gain first strike until end of turn"
	effects.Register(effects.Spec{
		OracleID:     "cb9e6860-591f-4758-aaa3-14efa0a775f5",
		Name:         "Gempalm Avenger",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Cycling("{2}{W}")},
		Triggered: []game.TriggeredAbility{
			effects.InGraveyard(effects.On(game.EventCycle, effects.Self, label, effects.Do(
				effects.BoostUntilEOT{Match: effects.OfCreatureType("Soldier"), Power: 1, Toughness: 1, Label: label},
				effects.GrantKeywordUntilEOT{Match: effects.OfCreatureType("Soldier"), Keywords: []string{"first strike"}, Label: label},
			))),
		},
	})
}
