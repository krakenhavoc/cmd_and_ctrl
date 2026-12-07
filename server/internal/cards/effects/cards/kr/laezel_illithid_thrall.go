package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lae'zel, Illithid Thrall — Legendary Creature — Gith Horror Warrior
// {3}{W}{U}, 3/6 (Alchemy Horizons: Baldur's Gate; S82 GAP8 batch g060, seam
// S8-34, #6479), the blue specialization of Lae'zel, Githyanki Warrior
// (S7-07):
//
//	"Double strike
//	 When this creature enters or specializes, conjure a duplicate of a
//	 random creature card from an opponent's library into your hand. It
//	 perpetually gains prismatic."
//
// One ability with two conditions (Lae'zel, Blessed Warrior's shape). "An
// opponent" is chosen by the controller as it resolves; the creature card
// is picked on the keyed random stream and duplicated (S7-13) with
// prismatic (S8-34).
func init() {
	effects.Register(effects.Spec{
		OracleID:        "042790ef-217e-4f61-aa3b-e5c2fd521a96",
		Name:            "Lae'zel, Illithid Thrall",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrSpecializes("Lae'zel, Illithid Thrall — conjure a duplicate of a random creature card from an opponent's library",
				effects.Do(effects.ConjureRandomFromAnOpponentsLibraryWithPrismatic{
					Question: "Lae'zel, Illithid Thrall — choose an opponent whose library a random creature card is duplicated from",
					Creature: true,
				})),
		},
	})
}
