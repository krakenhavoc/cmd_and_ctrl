package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Witty Demon — Creature — Demon {1}{B}{B}, 4/3 (Mystery Booster 2 playtest, S8-14 #6479):
//
//	"Flying
//	 When Witty Demon enters, if your starting library had at least 13 cards over the minimum, search your library
//	 for a card and put that card into your hand, then shuffle your library. Otherwise, Witty Demon deals 4 damage
//	 to you."
//
// Owner answer Q22 (a): the minimum is the format's deck size (100 in Commander,
// CR 903.5a) less what a face-up conspiracy takes off it, and the starting
// library's minimum is that less the commanders; the commanders come off both,
// so the excess is the starting deck's over the deck minimum
// (game.StartingLibraryOverMinimumOf). In Commander the condition holds only
// with a deck-size waiver (Whtz, the Bibliophile; The Covert Blue Mage). It
// is a fact of the game's start, so asking it as the trigger resolves is
// asking it once. The damage is dealt by Witty Demon (last known information
// if it has left, CR 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3fb1b853-62ef-47ac-86d1-d6fe6f7f6963",
		Name:            "Witty Demon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.WhenThisEnters("Witty Demon — search your library for a card, or Witty Demon deals 4 damage to you",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if g.StartingLibraryOverMinimumOf(item.Controller) >= 13 {
						return effects.SearchLibrary{
							Player:  item.Controller,
							Dest:    game.ZoneHand,
							Limit:   1,
							Shuffle: true,
							Source:  item.SourceCardID,
							Reason:  "Witty Demon — search your library for a card",
						}.Apply(ctx)
					}
					return effects.DealDamage{Source: item.SourceCardID, Target: item.Controller, Amount: 4}.Apply(ctx)
				}), game.Purpose{Tutors: 1}),
		},
	})
}
