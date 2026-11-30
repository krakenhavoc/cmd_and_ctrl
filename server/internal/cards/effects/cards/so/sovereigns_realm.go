package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sovereign's Realm — Conspiracy (Conspiracy: Take the Crown, #5540):
//
//	"(Start the game with this conspiracy face up in the command zone.)
//	 Your starting deck can't have basic land cards and your starting hand
//	 size is five.
//	 Exile a card from your hand: This turn, you may play basic lands from
//	 outside the game.
//	 Basic lands you control have "{T}: Add one mana of any color.""
//
// The owner's decision (ADR 0227's 2026-11-30 amendment), clause by clause:
//
//   - "Your starting deck can't have basic land cards" is checked against the
//     submitted deck by the lobby's deck checker (internal/deck), as any
//     deck-construction rule is.
//   - "your starting hand size is five" is the deal's and every mulligan's
//     hand size (CR 103.5, game/conspiracy_pregame.go).
//   - The activated ability functions from the command zone (CR 315.5) and is
//     activated as an emblem's is (#5868). "Outside the game" is the player's
//     sideboard (ADR 0191): the ability grants a standing, until-end-of-turn
//     permission to play basic land cards from it, each one a land drop
//     (CR 305.2).
//   - The mana grant is Chromatic Lantern's layer-6 grant, to basic lands.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c100a597-8186-4b07-b34a-e1eca2146838",
		Name:         "Sovereign's Realm",
		Completeness: effects.CompletenessFull,
		Pregame:      &game.ConspiracyPregame{StartingHandSize: 5},
		Activated: []effects.ActivatedAbility{{
			Label: "Exile a card from your hand: This turn, you may play basic lands from outside the game.",
			// CR 315.5: it functions from the command zone.
			Zones:   []game.ZoneKind{game.ZoneCommand},
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ExileFromHand(1, "a card", nil),
			Effect:  effects.PlayBasicLandsFromOutsideTheGameThisTurn("Sovereign's Realm"),
		}},
		Grants: []effects.AbilityGrant{effects.AnyColorManaGrant(sovereignsRealmGrant)},
		Static: []game.StaticAbility{effects.Labelled(effects.GrantAbilities(effects.BasicLandsYouControl, sovereignsRealmGrant),
			"Basic lands you control have \"{T}: Add one mana of any color.\"")},
	})
}

// sovereignsRealmGrant is the granted bundle's key. An on-disk key.
const sovereignsRealmGrant = "sovereigns-realm/any-color"
