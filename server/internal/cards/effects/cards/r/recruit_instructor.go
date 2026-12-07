package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Recruit Instructor — Creature — Mouse Warrior {R}{W}, 1/1 (Alchemy:
// Bloomburrow, Arena; S82 gap7 batch f207, #6479):
//
//	"Whenever Recruit Instructor attacks, draft a card from Recruit
//	 Instructor's spellbook.
//	 Valiant — Whenever Recruit Instructor becomes the target of a spell or
//	 ability you control for the first time each turn, create a 1/1 white
//	 Mouse creature token."
//
// The attack trigger drafts through the S7-18 seam (spellbooks.go); valiant
// is the catalog's trigger (valiant.go) over the Mouse token.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "48bd3ae8-02b8-48d5-8d68-2689e595d0ef",
		Name:         "Recruit Instructor",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Recruit Instructor — draft a card from Recruit Instructor's spellbook",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Recruit Instructor")})),
			effects.Valiant("Recruit Instructor — Valiant: create a 1/1 white Mouse creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 white Mouse"), N: 1})),
		},
	})
}
