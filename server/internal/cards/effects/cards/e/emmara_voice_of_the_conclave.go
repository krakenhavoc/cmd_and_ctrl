package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Emmara, Voice of the Conclave — Legendary Creature — Elf Cleric
// {1}{G}{W}, 2/3 (Alchemy: Murders at Karlov Manor, Arena; S82 gap7 batch
// f211, #6479):
//
//	"Convoke
//	 When Emmara, Voice of the Conclave enters, draft a card from Emmara,
//	 Voice of the Conclave's spellbook."
//
// Convoke is the catalog's tap cost (CR 702.51); the draft is the S7-18
// seam (spellbooks.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "257191d7-6216-4353-bb34-0587c91bae2a",
		Name:         "Emmara, Voice of the Conclave",
		Completeness: effects.CompletenessFull,
		TapCost:      effects.Convoke(),
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Emmara, Voice of the Conclave — draft a card from Emmara, Voice of the Conclave's spellbook",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Emmara, Voice of the Conclave")})),
		},
	})
}
