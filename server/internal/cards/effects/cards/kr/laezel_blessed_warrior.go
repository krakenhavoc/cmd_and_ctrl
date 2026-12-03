package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lae'zel, Blessed Warrior — Legendary Creature — Gith Warrior {3}{W}{W}, 3/6
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f140, #6479), a specialized
// Lae'zel, Githyanki Warrior (S7-07):
//
//	"Double strike
//	 When this creature enters or specializes, seek a nonland permanent card
//	 with mana value 3 or less."
//
// One ability with two conditions. The seek (S7-03) reads the card in the
// library: not a land, not an instant or a sorcery, mana value 3 or less.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c93db66e-7096-4085-84f2-990b46b1747b",
		Name:            "Lae'zel, Blessed Warrior",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike"},
		Purpose:         game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrSpecializes("Lae'zel, Blessed Warrior — seek a nonland permanent card with mana value 3 or less", effects.SeekNonlandPermanentMVAtMost3),
		},
	})
}
