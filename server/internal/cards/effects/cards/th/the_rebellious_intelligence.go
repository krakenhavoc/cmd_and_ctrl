package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Rebellious Intelligence — Legendary Artifact Creature — Rebel {5}, 5/5
// (Unknown Event, S82 gap8 g003, #6479):
//
//	"At the beginning of your upkeep, put a random card from outside the game
//	 into your hand. (In Commander sealed, that's everything you didn't play with.
//	 In any other commander game, find a way to select a random Magic card.)
//	 {T}: Add {W}{U}{B}{R}{G}. This mana can't be spent to pay generic mana
//	 costs."
//
// "A random Magic card" is a random card of the C2 catalog (owner answer Q2 (a),
// S7-17), so the card can always be played: the pick is the keyed pick stream and
// the card lands in the hand through conjure's own doors. With no catalog pool
// nothing is put into the hand. The mana is Jegantha's: five coloured mana, none of
// which may pay a generic part of a cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2c582cc7-95c3-492d-9832-075e1e64bccb",
		Name:         "The Rebellious Intelligence",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		ManaAbilities: []effects.ManaAbility{{
			Cost:         effects.ManaAbilityCost{Tap: true},
			Produced:     "{W}{U}{B}{R}{G}",
			Label:        "Add {W}{U}{B}{R}{G} (can't pay generic costs)",
			Restrictions: []string{effects.ManaRestrictNoGeneric},
		}},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("The Rebellious Intelligence — put a random card from outside the game into your hand",
				effects.Do(effects.ConjureRandomCard{Zone: game.ZoneHand})),
		},
	})
}
