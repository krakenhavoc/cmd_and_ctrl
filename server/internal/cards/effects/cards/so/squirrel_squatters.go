package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Squirrel Squatters — Creature — Squirrel {3}{G}{G}, 4/4 (Unfinity):
//
//	"When this creature enters, open an Attraction. (Put the top card of
//	 your Attraction deck onto the battlefield.)
//	 Whenever this creature attacks, create a 1/1 green Squirrel
//	 creature token that's tapped and attacking for each Attraction
//	 you've visited this turn."
//
// The count is read as the ability resolves (CR 608.2b): each Attraction
// once however many times it was visited (AttractionsVisitedThisTurn).
// Its controller chooses what each token attacks, and the tokens were never
// declared as attackers (CR 508.4).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7af6b952-9e53-4f5d-ba6f-d31b42e91bbe",
		Name:         "Squirrel Squatters",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOpenAnAttraction("Squirrel Squatters"),
			effects.WheneverThisAttacks("Squirrel Squatters — create a tapped and attacking Squirrel for each Attraction you've visited this turn",
				func(g *game.Game, item *game.StackItem) error {
					return effects.TappedAttackingTokensOfYourChoice(effects.NewContext(g, item), "Squirrel Squatters",
						effects.TokenCard("1/1 green Squirrel"), effects.AttractionsVisitedThisTurn(g, item.Controller))
				}),
		},
	})
}
