package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kami of the Painted Road — Creature — Spirit {4}{W}, 3/3 (Champions of
// Kamigawa, #5603):
//
//	"Whenever you cast a Spirit or Arcane spell, this creature gains
//	 protection from the color of your choice until end of turn."
//
// The ki cycle's cast trigger with Mother of Runes' colour pick, on the Kami
// itself: the colour is asked as the trigger resolves (ChooseProtectionColorFor,
// the one place a colour pick becomes a protection token), and a Kami that has
// left, or come back as a new object, gets nothing (CR 400.7). The protection
// ends in the cleanup step (CR 514.2).
//
// No simplification.
func init() {
	const label = "Kami of the Painted Road — gains protection from the color of your choice until end of turn"
	effects.Register(effects.Spec{
		OracleID:     "1335c655-35f5-4561-8e12-d79124e52ce6",
		Name:         "Kami of the Painted Road",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.ChkB1SpiritOrArcane(), label, func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				effects.ChooseProtectionColorFor(effects.NewContext(g, item), item.Controller, item.SourceCardID, "Kami of the Painted Road", "Kami of the Painted Road — choose a color")
				return nil
			}),
		},
	})
}
