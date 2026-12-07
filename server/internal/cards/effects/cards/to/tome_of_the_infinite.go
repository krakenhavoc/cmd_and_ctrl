package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tome of the Infinite — Legendary Artifact — Book {2}{U} (Jumpstart:
// Historic Horizons; S82 GAP8 batch g061, seam S8-34, #6479):
//
//	"{U}, {T}: Conjure a random card from Tome of the Infinite's spellbook
//	 into your hand. It perpetually gains prismatic."
//
// The spellbook is the checked-in list (spellbooks.go, S7-18); one name is
// drawn on the keyed random stream and conjured, and prismatic (S8-34) is
// the conjure's keyed tail.
func init() {
	book := effects.CheckSpellbook("Tome of the Infinite")
	effects.Register(effects.Spec{
		OracleID:     "a8455d49-867d-4282-92d4-34c2bc7f69e4",
		Name:         "Tome of the Infinite",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}, {T}: Conjure a random card from Tome of the Infinite's spellbook into your hand. It perpetually gains prismatic.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{U}"), effects.TapCost()),
			Effect: effects.Do(effects.ConjureRandomFromSpellbook{
				Book: book, Zone: game.ZoneHand, ThenTail: effects.ThenPerpetuallyGainsPrismatic,
			}),
		}},
	})
}
