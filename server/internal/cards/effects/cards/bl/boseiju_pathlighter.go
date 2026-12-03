package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Boseiju Pathlighter — Creature — Human Rogue {2}{G}, 3/2 (Alchemy:
// Kamigawa, Arena; S82 gap7 batch f211, #6479):
//
//	"When this creature enters, draft a card from Boseiju Pathlighter's
//	 spellbook."
//
// The draft is the S7-18 seam (spellbooks.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "92add7ef-7083-42f4-a4e7-c8648806b809",
		Name:         "Boseiju Pathlighter",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Boseiju Pathlighter — draft a card from Boseiju Pathlighter's spellbook",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Boseiju Pathlighter")})),
		},
	})
}
