package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Floating-Dream Zubera — Creature — Zubera Spirit {1}{U}, 1/2 (Champions of
// Kamigawa, #5603):
//
//	"When this creature dies, draw a card for each Zubera that died this
//	 turn."
//
// The count is the turn's tally of creatures that died with the creature type
// Zubera, under any controller (DiedWithSubtypeThisTurn, read on the types the
// creature had as it died, CR 603.10a), taken as the ability resolves, so this
// Zubera and each one that died earlier in the turn count (CR 608.2h).
//
// No simplification.
func init() {
	const label = "Floating-Dream Zubera — draw a card for each Zubera that died this turn"
	effects.Register(effects.Spec{
		OracleID:     "3d2e9712-d546-40ac-a5ea-2dd7b7d9e0c1",
		Name:         "Floating-Dream Zubera",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies(label, func(g *game.Game, item *game.StackItem) error {
				// "Zubera" is a word of this card's text (CR 612.2).
				zubera := g.TextReaderForEffect(item).TextSubtype("Zubera")
				n := 0
				for _, p := range g.Seats {
					if p != nil {
						n += g.DiedWithSubtypeThisTurn(p.ID, zubera)
					}
				}
				return effects.DrawCards{Player: item.Controller, N: n}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}
