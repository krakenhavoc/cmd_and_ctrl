package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mr. Wiggles, Helpful Butterfly — Legendary Creature — Insect {2}{G}, 1/1 (Unknown Event playtest):
//
//	"Mono Eminence — As the game begins, if Mr. Wiggles is your commander and your deck's color identity is monogreen,
//	 at the beginning of your first upkeep, search your library for a Forest card, put it onto the battlefield tapped, then shuffle.
//	 Flying
//	 Partner (You can have two commanders if both have partner.)"
//
// A commander starts the game in the command zone (CR 903.6), so "as the game begins, if it is your commander" is
// the trigger watching from the command zone (an eminence trigger, ADR 0216 §6) at the first upkeep of your first
// turn, gated on a monogreen deck identity (effects.DeckColorIdentityIs, CR 903.4). A Wiggles that is not your
// commander starts in the library and never watches. Intervening "if" (CR 603.4): asked as the upkeep begins and
// again as the ability resolves.
//
// No simplification.
func init() {
	t := effects.InterveningIfYou("it is your first upkeep, Mr. Wiggles is in the command zone and your deck's color identity is monogreen",
		mrWigglesCondition,
		effects.AtYourUpkeep("Mr. Wiggles — search your library for a Forest card, put it onto the battlefield tapped, then shuffle",
			func(g *game.Game, item *game.StackItem) error {
				return effects.SearchLibrary{
					Player:        item.Controller,
					Predicate:     effects.IsLandWithSubtype("Forest"),
					Dest:          game.ZoneBattlefield,
					Limit:         1,
					Shuffle:       true,
					TappedOnEntry: true,
					Reason:        "Mr. Wiggles — a Forest card",
				}.Apply(effects.NewContext(g, item))
			}))
	t.Zones = []game.ZoneKind{game.ZoneCommand}
	effects.Register(effects.Spec{
		OracleID:        "551121ed-38bd-428d-b813-b395a67e111c",
		Name:            "Mr. Wiggles, Helpful Butterfly",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "partner"},
		Purpose:         game.Purpose{Lands: 1},
		Triggered:       []game.TriggeredAbility{t},
	})
}

// mrWigglesCondition is the three halves of the clause, read for the controller.
func mrWigglesCondition(g *game.Game, you uuid.UUID) bool {
	return g.TurnsBegunFor(you) == 1 && effects.DeckColorIdentityIs(g, you, "G")
}
