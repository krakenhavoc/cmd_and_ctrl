package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spike, Tournament Grinder — Legendary Creature — Human Gamer
// {2}{B/P}{B/P} 1/1 (Unfinity, ulst):
//
//	"({B/P} can be paid with either {B} or 2 life.)
//	 {B/P}{B/P}{B/P}{B/P}: Reveal a card you own from outside the game
//	 that has been banned or restricted in a Constructed format and put
//	 it into your hand."
//
// The wish shape (TakeFromOutside, ADR 0191 / ADR 0198) as an activated
// ability at instant speed: from the sideboard when the deck seated one,
// otherwise from the card database. "Has been banned or restricted" is
// the checked-in history of every Wizards banned and restricted
// announcement (cards.EverBannedOrRestricted, owner answer Q33 (a)), so a
// card banned once and unbanned since (Bloodbraid Elf) counts, and one
// never banned (Llanowar Elves) does not. "Reveal a card" has no "may":
// the pick is required when anything matches, and with nothing that
// matches nothing is asked (CR 608.2c). Each {B/P} is payable with 2 life
// (CR 107.4f, ActivateAbilityParams.PhyrexianLife).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "004b2032-0d29-4361-b9c8-a3c0c7b63e2c",
		Name:         "Spike, Tournament Grinder",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{B/P}{B/P}{B/P}{B/P}: Reveal a card you own from outside the game that has been banned or restricted in a Constructed format and put it into your hand.",
			Cost:    effects.ManaCost("{B/P}{B/P}{B/P}{B/P}"),
			Purpose: game.Purpose{Answers: game.AnswerValue, Tutors: 1},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.TakeFromOutside{
					Pick:     spikeTournamentGrinderTake,
					Question: "Spike, Tournament Grinder — reveal a card you own from outside the game that has been banned or restricted in a Constructed format",
					Required: true,
				}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

// spikeTournamentGrinderTake is the ability's keyed pick (#4256): a card
// whose oracle ID the banned and restricted history lists. It reveals.
var spikeTournamentGrinderTake = effects.RegisterOutsideTake("choose-cards/spike-tournament-grinder-take",
	func(c game.Card) bool { return cards.EverBannedOrRestricted(c.OracleID) }, true)
