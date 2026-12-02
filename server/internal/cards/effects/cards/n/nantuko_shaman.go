package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nantuko Shaman — Creature — Insect Shaman {2}{G}, 3/2 (Time Spiral, #5596):
//
//	"When this creature enters, if you control no tapped lands, draw a card.
//	 Suspend 1—{2}{G}{G}"
//
// Suspend 1 is the keyword's two numbers (CR 702.62a). The enters trigger has
// an intervening "if" (CR 603.4): it is checked as the creature enters and
// again as the ability resolves, so a land that became tapped in between stops
// the draw, and a creature that was suspended and cast from exile (a free cast
// with haste) is checked the same way.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "3871cad2-e793-4c41-ac79-f84cbc2634a5",
		Name:           "Nantuko Shaman",
		Completeness:   effects.CompletenessFull,
		SpecialActions: []game.SpecialAction{effects.Suspend(1, "{2}{G}{G}")},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfYou("you control no tapped lands", youControlNoTappedLands,
				effects.WhenThisEnters("Nantuko Shaman — if you control no tapped lands, draw a card", effects.Do(effects.DrawCards{N: 1}))),
		},
	})
}

// youControlNoTappedLands is the "if you control no tapped lands" test.
func youControlNoTappedLands(g *game.Game, you uuid.UUID) bool {
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == you && c.Tapped && c.IsLand() {
			return false
		}
	}
	return true
}
