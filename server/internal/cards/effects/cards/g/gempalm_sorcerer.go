package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gempalm Sorcerer — Creature — Human Wizard Sorcerer {2}{U}, 2/2 (Legions, S82
// OLD gap batch d033, #5609):
//
//	"Cycling {2}{U} ({2}{U}, Discard this card: Draw a card.)
//	 When you cycle this card, Wizard creatures gain flying until end of turn."
//
// The cycle trigger fires from the graveyard (CR 702.29c) and grants flying to
// every Wizard creature on the battlefield, any player's, as it resolves.
//
// No simplification.
func init() {
	const label = "Gempalm Sorcerer — cycled: Wizard creatures gain flying until end of turn"
	effects.Register(effects.Spec{
		OracleID:     "c3162232-b713-44be-b2af-29d801279ab2",
		Name:         "Gempalm Sorcerer",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Cycling("{2}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.InGraveyard(effects.On(game.EventCycle, effects.Self, label,
				effects.Do(effects.GrantKeywordUntilEOT{Match: effects.OfCreatureType("Wizard"), Keywords: []string{"flying"}, Label: label}))),
		},
	})
}
