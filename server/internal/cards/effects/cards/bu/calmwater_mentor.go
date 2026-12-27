package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Calmwater Mentor — Creature — Seal Monk {2}{W}{W}, 3/2
// (NAU, S82 gap batch e002, #6479):
//
//	"When this creature enters, you may search your library for up to two
//	 creature cards with power 2 or less, reveal them, put them into your
//	 hand, then shuffle."
//
// Imperial Recruiter's tutor with a limit of two and the "you may" prompt.
// The power check reads the card in the library, a `*` by its own ability
// (CR 208.2a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "eebefab5-1a8f-40d1-989f-0267a101d39d",
		Name:         "Calmwater Mentor",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Calmwater Mentor — search for up to two creature cards with power 2 or less", func(g *game.Game, item *game.StackItem) error {
				return effects.SearchLibrary{
					Player:    item.Controller,
					Predicate: func(c game.Card) bool { return c.IsCreature() && g.PowerAnywhereForEffect(c) <= 2 },
					Dest:      game.ZoneHand,
					Limit:     2,
					Optional:  true,
					Reveal:    true,
					Shuffle:   true,
					Reason:    "Calmwater Mentor — up to two creature cards with power 2 or less",
				}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}
