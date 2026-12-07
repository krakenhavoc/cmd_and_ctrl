package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hadran, Naya Sunseeder — Legendary Creature — Cat Warrior {1}{R}{G}, 2/2 (Unknown Event playtest, S8-14 #6479):
//
//	"Rulebreaker — If Hadran, Naya Sunseeder is your Commander, you may include creature cards of power 4 or greater
//	 of any color in your deck regardless of color identity.
//	 {T}: Add one mana of any color.
//	 Whenever a creature with power 4 or greater enters the battlefield under your control, draw a card."
//
// The Rulebreaker line is a deck-construction rule (CR 903.3a), read off the
// oracle text by the lobby's deck checker (internal/deck,
// commander_deck_rules.go): a creature card whose printed power is a number of
// 4 or more; in the game it does nothing. The draw is Garruk's Uprising's
// trigger, the power read as the creature enters.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "02ffacbf-8d1d-4e87-b11a-0e2a46c0cba6",
		Name:         "Hadran, Naya Sunseeder",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{
			effects.SamiAnyColorMana(effects.ManaAbilityCost{Tap: true}, "{T}: Add one mana of any color"),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventETB, effects.GarrukCurseBreakerBigEntered, "Hadran — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
