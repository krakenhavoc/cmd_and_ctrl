package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cursebound Witch — Creature — Human Warlock {B}, 1/2 (Alchemy: Innistrad,
// Arena; S82 gap7 batch f210, #6479):
//
//	"When Cursebound Witch dies, draft a card from Cursebound Witch's
//	 spellbook."
//
// The draft is the S7-18 seam (spellbooks.go): three different cards of
// the checked-in list at random, the controller keeps one, conjured into
// their hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "263d9b81-22ac-443a-a43a-3363652d554d",
		Name:         "Cursebound Witch",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Cursebound Witch — draft a card from Cursebound Witch's spellbook",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Cursebound Witch")})),
		},
	})
}
