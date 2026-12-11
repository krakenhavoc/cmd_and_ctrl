package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Snapstone Wielder — Legendary Creature — Human Gamer {W}{U}{B}{R}{G}, 5/5
// (Unknown Event playtest, S82 GAP12, #6479):
//
//	"If The Snapstone Wielder is your commander and your deck contains no land
//	 cards, your starting hand size is four and for the rest of the game, at
//	 the beginning of your upkeep, you get a mana counter. During each of your
//	 turns, you can spend mana of any color equal to the number of mana
//	 counters you have. (You want mana on opponent's turns, you're on your
//	 own. Who needs instant-speed interaction?)
//	 Whenever The Snapstone Wielder enters or attacks, cast a random nonland
//	 Magic card without paying its mana cost. If it has targets, choose the
//	 targets at random."
//
// The first paragraph is a commander's start-of-game rule
// (game.ConspiracyPregame.CommanderNoLandCards): it applies when the Wielder
// is its owner's commander in the command zone as the game begins and no card
// of the deck is a land card. The starting hand size (CR 103.5) is then four,
// for the opening hand and every mulligan; the maximum hand size is not
// touched. As the hand is dealt the owner is given, for the rest of the game,
// an upkeep trigger that gives them a mana counter (CR 122.1) and the pool of
// owner answer Q35 (docs/rulings/un-readings.md): during each of their turns
// they may add one mana of any color, up to the number of mana counters they
// have, as a player mana ability; what is left is lost as the turn ends and
// the counters stay (game/mana_counter_pool.go).
//
// The second is one triggered ability with two conditions. Resolving, it
// draws a nonland card from the C2 catalog (the owner's answer to Q2) and its
// controller casts it at once from outside the game without paying its mana
// cost, every choice of the announcement (face, modes, the targets, a
// division) made at random and X being 0 (CR 107.3b)
// (game/cast_random_choices.go). A card that can't be cast stays outside the
// game.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "405df512-6739-4ad7-a3e4-43196545ce43",
		Name:         "The Snapstone Wielder",
		Completeness: effects.CompletenessFull,
		Pregame:      &game.ConspiracyPregame{CommanderNoLandCards: true, StartingHandSize: 4, ManaCounterUpkeep: true},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks("The Snapstone Wielder — cast a random nonland card", theSnapstoneWielderCast),
		},
	})
}

// theSnapstoneWielderCast casts a random nonland catalog card, every choice
// at random.
func theSnapstoneWielderCast(g *game.Game, item *game.StackItem) error {
	g.CastRandomCatalogCardChoosingAtRandomForEffect(item.Controller, item.SourceCardID, "The Snapstone Wielder",
		game.CatalogCardFilter{NonLand: true})
	return nil
}
