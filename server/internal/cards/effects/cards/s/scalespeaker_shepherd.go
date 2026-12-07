package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Scalespeaker Shepherd — Creature — Human Druid {2}{G}, 2/1 (Alchemy: Lost
// Caverns of Ixalan, Arena; S82 gap7 batch f209, #6479):
//
//	"When Scalespeaker Shepherd enters, draft a card from Scalespeaker
//	 Shepherd's spellbook.
//	 Dinosaur spells you cast cost {1} less to cast."
//
// The draft is the S7-18 seam (spellbooks.go); the discount is Kinjalli's
// Caller's, on the spell's creature types as it is on the stack (CR 601.2f).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f05ded1d-23f1-4451-b62f-5a19a2b9c75e",
		Name:         "Scalespeaker Shepherd",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Dinosaur spells you cast cost {1} less to cast.",
				effects.YourSpell(), effects.SpellOfCreatureType("Dinosaur")),
		},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Scalespeaker Shepherd — draft a card from Scalespeaker Shepherd's spellbook",
				effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Scalespeaker Shepherd")})),
		},
	})
}
