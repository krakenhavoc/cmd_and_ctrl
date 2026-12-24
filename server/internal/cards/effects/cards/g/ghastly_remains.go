package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ghastly Remains — Creature — Zombie {B}{B}{B}, 0/0 (Legions, S82 OLD gap batch
// d033, #5609):
//
//	"Amplify 1 (As this creature enters, put a +1/+1 counter on it for each
//	 Zombie card you reveal in your hand.)
//	 At the beginning of your upkeep, if this card is in your graveyard, you may
//	 pay {B}{B}{B}. If you do, return it to your hand."
//
// Amplify 1 over Zombie cards (a 0/0 with nothing revealed dies as a
// state-based action). The upkeep trigger works only from the graveyard (CR
// 113.6, 108.4: "your" is the card's owner); the payment is made on resolution
// and the card must still be the same object in the graveyard (CR 400.7).
//
// No simplification.
func init() {
	const label = "Ghastly Remains — you may pay {B}{B}{B} to return this card to your hand"
	effects.Register(effects.Spec{
		OracleID:     "0eafe734-19f2-492d-bfc2-d0c75ece45b2",
		Name:         "Ghastly Remains",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.Amplify("Ghastly Remains", 1, "Zombie")},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.InGraveyard(effects.AtYourUpkeep(label, func(g *game.Game, item *game.StackItem) error {
				return effects.MayPayForGraveyardReturnToHand(g, item, "{B}{B}{B}", "Ghastly Remains — pay {B}{B}{B} to return it to your hand?")
			})), effects.ReturnsSelfToHand("{B}{B}{B}", 0)),
		},
	})
}
