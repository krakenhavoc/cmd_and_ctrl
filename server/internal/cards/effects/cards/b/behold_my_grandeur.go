package cardsb

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Behold My Grandeur — Scheme (Archenemy: Nicol Bolas, GAP7 batch f222, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, add {U}{B}{R}.
//	 When you set this scheme in motion, if you control six or more lands, you
//	 may search your library for a card with mana value 6 or greater, reveal it,
//	 put it into your hand, then shuffle."
//
// Two printed triggers, two registered triggers. The mana goes to the
// archenemy's pool as the first resolves, in the precombat main phase it was
// set in motion in. The second has an intervening "if" (CR 603.4) on the lands
// the archenemy controls, checked as the scheme is set in motion and again as
// the ability resolves; the search may find nothing (CR 701.23b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e59e0318-85ef-4e58-92d8-c0be1d0b6072",
		Name:         "Behold My Grandeur",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("Behold My Grandeur — add {U}{B}{R}",
				func(g *game.Game, item *game.StackItem) error {
					return effects.AddMana{Player: item.Controller, Produced: "{U}{B}{R}"}.Apply(effects.NewContext(g, item))
				}),
			effects.TriggerWithPurpose(effects.InterveningIfYou("you control six or more lands", func(g *game.Game, you uuid.UUID) bool {
				return effects.B03LandsControlled(g, you) >= 6
			}, effects.WhenYouSetThisSchemeInMotion("Behold My Grandeur — if you control six or more lands, you may search your library for a card with mana value 6 or greater",
				func(g *game.Game, item *game.StackItem) error {
					return effects.SearchLibrary{
						Player:    item.Controller,
						Predicate: func(c game.Card) bool { return c.ManaValue() >= 6 },
						Dest:      game.ZoneHand,
						Limit:     1,
						Reveal:    true,
						Shuffle:   true,
						Reason:    "Behold My Grandeur — a card with mana value 6 or greater",
					}.Apply(effects.NewContext(g, item))
				})), game.Purpose{Tutors: 1}),
		},
	})
}
