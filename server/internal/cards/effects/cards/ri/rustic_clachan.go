package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rustic Clachan — Land (Duel Decks: Elspeth vs. Tezzeret, S82 OLD gap batch
// c019, #5578):
//
//	"As this land enters, you may reveal a Kithkin card from your hand. If you
//	 don't, this land enters tapped.
//	 {T}: Add {W}.
//	 Reinforce 1—{1}{W} ({1}{W}, Discard this card: Put a +1/+1 counter on
//	 target creature.)"
//
// Wanderwine Hub's reveal-land entry over Kithkin cards (a changeling card
// counts), a white tap for mana, and Mosquito Guard's reinforce row, which
// works only while the card is in its owner's hand.
//
// No simplification.
func init() {
	const name = "Rustic Clachan"
	effects.Register(effects.Spec{
		OracleID:     "cde68428-0033-4ede-92f1-ab91de0a41fb",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.EntersTappedUnlessYouRevealFromHand(name, "a Kithkin card", effects.LrwB1CardOfType("Kithkin")),
		},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W}",
			Label:    "Add {W}",
		}},
		Activated: []effects.ActivatedAbility{
			effects.MorReinforce(1, "{1}{W}", "Reinforce 1—{1}{W} ({1}{W}, Discard this card: Put a +1/+1 counter on target creature.)"),
		},
	})
}
