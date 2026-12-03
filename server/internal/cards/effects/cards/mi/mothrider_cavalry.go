package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mothrider Cavalry — Creature — Human Samurai {2}{W}{W}, 2/2 (Alchemy: Kamigawa
// Dynasty, S82 GAP7 f098, #6479):
//
//	"This spell costs {2} less to cast if you have no other creature cards in
//	 hand or if the only other creature cards in your hand are named Mothrider
//	 Cavalry.
//	 Flying
//	 Other creatures you control get +1/+1."
//
// The discount is a self cost modifier read as the cost is determined (CR
// 601.2f): the spell itself is no longer in the hand, so "other creature cards"
// are the creature cards left there, all of which must be named Mothrider
// Cavalry (none is also fine). The anthem is the shared tribal anthem over
// "other creatures you control".
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7fd0fe87-81d6-48b8-8d04-a233ed446d0f",
		Name:            "Mothrider Cavalry",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLess(2, "This spell costs {2} less to cast if you have no other creature cards in hand or if the only other creature cards in your hand are named Mothrider Cavalry.",
				func(q game.CostQuery) bool {
					if q.Game == nil {
						return false
					}
					p := q.Game.PlayerByIDForEffect(q.Controller)
					if p == nil {
						return false
					}
					for _, c := range p.Hand.Cards {
						if c.InstanceID != q.Card.InstanceID && c.IsCreature() && c.Name != "Mothrider Cavalry" {
							return false
						}
					}
					return true
				}),
		},
		Static: []game.StaticAbility{
			effects.TribalAnthem(effects.TribeFilter{Others: true, YoursOnly: true}, 1, 1),
		},
	})
}
