package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Falko, Showoff Pilot — Legendary Creature — Bird Pilot {U}{R}{W}, 3/3
// (Unknown Event playtest, S82 seam S8-09, #6479):
//
//	"As long as a Spacecraft or Vehicle you control dealt combat damage to
//	 an opponent this turn, cards in your hand have spectacle. Their
//	 spectacle cost is equal to their mana cost minus {2}. (You may cast a
//	 spell for its spectacle cost rather than its mana cost if an opponent
//	 lost life this turn.)
//	 Whenever you cast a spell for its spectacle cost, put a +1/+1 counter
//	 on Falko."
//
// The static is a granted alternative cost (ADR 0118 §3) limited to casts
// from the hand, priced at each card's own mana cost less {2} generic
// (coloured symbols kept, never below {0}, CR 118.7a), on while the turn's
// combat-damage tally shows a Vehicle or Spacecraft Falko's controller
// controlled dealing combat damage to an opponent, and, as spectacle itself
// says (CR 702.137a), only if an opponent lost life this turn. A land is
// never offered it. The trigger reads the cast spell's claimed alternative
// cost: the granted spectacle or a card's own printed spectacle.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "29aa8814-3c4b-4bee-ad50-e9cb3461628a",
		Name:         "Falko, Showoff Pilot",
		Completeness: effects.CompletenessFull,
		GrantedAlternativeCosts: []game.GrantedAlternativeCost{
			effects.SpectacleForCardsInYourHandWhile(2,
				"As long as a Spacecraft or Vehicle you control dealt combat damage to an opponent this turn, cards in your hand",
				effects.AVehicleOrSpacecraftYouControlHitAnOpponentThisTurn),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.CastForItsSpectacleCost, "Falko, Showoff Pilot — put a +1/+1 counter on Falko",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}
