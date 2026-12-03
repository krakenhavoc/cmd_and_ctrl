package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nettling Host — Creature — Phyrexian Horror {2}{W}, 3/3 (Alchemy):
//
//	"Toxic 2
//	 Corrupted — Exile Nettling Host from your graveyard: Conjure a card
//	 named Nettlecyst into your hand. Activate only if an opponent has three
//	 or more poison counters."
//
// Toxic 2 is a printed keyword (CR 702.164). The ability works from the
// graveyard with the exile as its cost (Fleshless Gladiator's corrupted
// gate, checked as it is activated, CR 602.5b); Nettlecyst is a real
// conjured card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "56e05866-a441-4487-a5c8-cf62b78c9012",
		Name:            "Nettling Host",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"toxic 2"},
		Activated: []effects.ActivatedAbility{{
			Label:     "Corrupted — Exile Nettling Host from your graveyard: Conjure a card named Nettlecyst into your hand. Activate only if an opponent has three or more poison counters.",
			Purpose:   game.Purpose{Answers: game.AnswerValue},
			Cost:      effects.ExileThis(),
			Zones:     []game.ZoneKind{game.ZoneGraveyard},
			Condition: effects.CorruptedAnd(nil),
			Effect: effects.Do(effects.CheckConjure("Nettling Host",
				effects.Conjure{Names: []string{"Nettlecyst"}, Zone: game.ZoneHand})),
		}},
	})
}
