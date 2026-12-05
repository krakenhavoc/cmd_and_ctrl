package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Faithful Disciple — Creature — Human Cleric {1}{W}, 2/2 (Alchemy:
// Innistrad, Arena; S82 gap7 batch f210, #6479):
//
//	"Vigilance
//	 When Faithful Disciple dies, draft a card from Faithful Disciple's
//	 spellbook."
//
// The draft is the S7-18 seam (spellbooks.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e5391540-78e3-4ca8-a207-37c606722065",
		Name:            "Faithful Disciple",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Faithful Disciple — draft a card from Faithful Disciple's spellbook",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Faithful Disciple")})),
		},
	})
}
