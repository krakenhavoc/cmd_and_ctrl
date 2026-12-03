package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Veteran Charger — Creature — Centaur Soldier {2}{G}, 2/2 (Alchemy:
// Jumpstart 2021, S82 GAP7 f117, #6479):
//
//	"When Veteran Charger enters the battlefield, choose a creature card in
//	 your hand. It perpetually gets +2/+2."
//
// A choice, not a target: the controller picks one creature card in their
// hand as the ability resolves, and the pick stays hidden. The change is
// the card's own (S7-04), so it is bigger in the hand, on the stack and
// wherever it goes. A hand with no creature card asks nothing.
//
// No simplification.
func init() {
	const label = "Veteran Charger — choose a creature card in your hand; it perpetually gets +2/+2"
	effects.Register(effects.Spec{
		OracleID:     "28a92014-c911-4e64-9072-7f7d9c3d7544",
		Name:         "Veteran Charger",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters(label, effects.Gap7F117ChooseInHand("choose-cards/gap7-f117-veteran-charger-pump", label,
				func(c game.Card) bool { return c.IsCreature() },
				func(g *game.Game, id uuid.UUID) error {
					return g.PerpetuallyModifyForEffect(id, "Veteran Charger", game.ModifyPTMod(2, 2))
				})),
		},
	})
}
