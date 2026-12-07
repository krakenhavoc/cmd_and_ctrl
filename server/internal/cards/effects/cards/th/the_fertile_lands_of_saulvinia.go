package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Fertile Lands of Saulvinia — Plane — Antausia (March of the Machine
// Commander, S82 GAP8 seam S8-07, #6479):
//
//	"Whenever a player taps a land for mana, that player adds one mana of
//	 any type that land produced.
//	 Whenever chaos ensues, reveal cards from the top of your planar deck
//	 until you reveal a plane card. Chaos ensues on that plane. Then put all
//	 cards revealed this way on the bottom of your planar deck in any order."
//
// A plane (ADR 0216 §6). The first ability is Mana Flare's triggered mana
// ability (CR 605.1b), working from the command zone (CR 901.7). The chaos
// ability reveals until a plane card (phenomena are revealed and go to the
// bottom too) and makes chaos ensue for that one plane (CR 311.7's last
// case): its chaos ability triggers from the planar deck, controlled by the
// planar controller, and goes on the stack after this ability has resolved.
// The revealed cards then go to the bottom in the order the planar
// controller picks.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2f3e71b6-0fd6-4ac5-a265-faaabe21177b",
		Name:         "The Fertile Lands of Saulvinia",
		Completeness: effects.CompletenessFull,
		ManaTriggers: []game.ManaTrigger{
			effects.WheneverAPlayerTapsALandForMana(
				"The Fertile Lands of Saulvinia — add one mana of any type that land produced",
				effects.AddsOneManaOfAnyTypeProduced()),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("The Fertile Lands of Saulvinia — reveal until a plane card; chaos ensues on that plane",
				effects.RevealUntilAPlaneChaosEnsuesOnItThenBottom),
		},
	})
}
