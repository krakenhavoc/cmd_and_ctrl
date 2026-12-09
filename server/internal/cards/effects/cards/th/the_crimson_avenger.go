package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Crimson Avenger — Legendary Creature — Human Wizard {3}{R}{R}, 3/2
// (Unknown Event):
//
//	"Flash
//	 When The Crimson Avenger enters the battlefield, choose target spell an
//	 opponent controls. Reveal cards from the top of your library until you
//	 reveal a card that shares a mana value with it. Cast that card without
//	 paying its mana cost. Then shuffle your library."
//
// The mana value is the targeted spell's as the trigger resolves (X counted
// on the stack); a spell that left the stack makes the trigger's only target
// illegal and it does nothing (CR 608.2b). The cast is an instruction
// (CR 608.2g), offered as a Must during the resolution; a land card, or a
// card with no legal cast, is not cast. The shuffle happens either way
// (S8-27, #6479).
func init() {
	enters := effects.Targeting(
		effects.WhenThisEnters("The Crimson Avenger — reveal until a card that shares a mana value with target spell, cast it free",
			func(g *game.Game, item *game.StackItem) error {
				return effects.RevealUntilSharesManaValueMustCastFreeThenShuffle(effects.NewContext(g, item), item.Controller,
					effects.FirstTargetManaValue(g, item), "The Crimson Avenger")
			}),
		effects.TargetSpell("target spell an opponent controls", effects.OpponentControls()))
	effects.Register(effects.Spec{
		OracleID:        "9a460790-2261-4ffa-b35d-5c3363b5845d",
		Name:            "The Crimson Avenger",
		Purpose:         game.Purpose{Answers: game.AnswerMakesBlocker},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Triggered:       []game.TriggeredAbility{enters},
	})
}
