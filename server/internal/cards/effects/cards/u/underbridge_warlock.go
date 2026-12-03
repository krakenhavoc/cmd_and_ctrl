package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Underbridge Warlock — Creature — Ogre Warlock {3}{B}{B}, 5/4 (Alchemy:
// Wilds of Eldraine, S82 GAP7 f101, #6479):
//
//	"Deathtouch
//	 When Underbridge Warlock enters, you get a one-time boon with 'At the
//	 beginning of your end step, if three or more creatures died this turn,
//	 each opponent loses 5 life and you gain 5 life.'
//	 At the beginning of your end step, if you have a boon, you mill three
//	 cards, draw a card, and lose 2 life."
//
// The boon is EmblemSpec{Boon: true} (ADR 0099 amendment 2026-11-24): its
// one trigger has an intervening "if" (CR 603.4) on the table-wide tally of
// creatures that died this turn, and the boon is used up the first time the
// trigger triggers. The Warlock's own end-step ability checks "you have a
// boon" as it triggers and again as it resolves (PlayerHasBoonForEffect), so
// it does nothing for a player with none. A boon and the Warlock's trigger
// at the same end step are two triggers the controller orders.
//
// No simplification.
func init() {
	const boonLabel = "Underbridge Warlock boon — each opponent loses 5 life and you gain 5 life"
	effects.Register(effects.Spec{
		OracleID:        "aacc4245-25f7-4eff-894a-322132eb9c32",
		Name:            "Underbridge Warlock",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Underbridge Warlock — you get a one-time boon", effects.Do(effects.CreateEmblem{})),
			effects.InterveningIfYou("you have a boon", effects.Gap7F101YouHaveABoon,
				effects.AtYourEndStep("Underbridge Warlock — you mill three cards, draw a card, and lose 2 life",
					effects.Do(effects.MillCards{N: 3}, effects.DrawCards{N: 1}, effects.GainLife{Amount: -2}))),
		},
		Emblem: &effects.EmblemSpec{
			Label:     "Underbridge Warlock boon",
			Text:      "At the beginning of your end step, if three or more creatures died this turn, each opponent loses 5 life and you gain 5 life.",
			Boon:      true,
			Triggered: []game.TriggeredAbility{effects.Gap7F101BoonDrain(boonLabel)},
		},
	})
}
