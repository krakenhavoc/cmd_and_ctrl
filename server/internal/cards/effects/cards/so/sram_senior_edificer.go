package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sram, Senior Edificer — Legendary Creature — Dwarf Advisor {1}{W},
// 2/2 (EDHREC rank 442):
//
//	"Whenever you cast an Aura, Equipment, or Vehicle spell, draw a
//	 card."
//
// The Voltron deck's card draw, and a card whose payoff is ahead of
// its subject: attachments themselves are #280 (S33), but CASTING
// an Aura or Equipment is an ordinary cast event today, and the
// trigger reads the spell's subtypes as it is on the stack, so a
// creature card cast for its bestow cost is an Aura spell (CR 702.103b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7e00b0cd-d212-4604-ba07-da21f4fe00b0",
		Name:         "Sram, Senior Edificer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.AnySubtype("Aura", "Equipment", "Vehicle"),
				"Sram, Senior Edificer — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
