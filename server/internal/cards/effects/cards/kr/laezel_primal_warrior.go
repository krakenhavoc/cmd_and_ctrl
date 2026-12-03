package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lae'zel, Primal Warrior — Legendary Creature — Gith Warrior {3}{G}{W}, 3/6
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f140, #6479), a specialized
// Lae'zel, Githyanki Warrior (S7-07):
//
//	"Double strike
//	 When this creature enters or specializes, other creatures you control and
//	 creature cards in your hand perpetually get +1/+1."
//
// Each creature you control other than this one, and each creature card in the
// hand, as the ability resolves, gets a perpetual +1/+1 on its card (S7-04).
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a3ad8244-c0cc-468b-aa1a-4fb87bc7a4dc",
		Name:            "Lae'zel, Primal Warrior",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"double strike"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrSpecializes("Lae'zel, Primal Warrior — other creatures you control and creature cards in your hand perpetually get +1/+1", effects.LaezelPrimalPump),
		},
	})
}
