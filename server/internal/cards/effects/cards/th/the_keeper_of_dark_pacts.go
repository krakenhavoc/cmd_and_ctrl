package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Keeper of Dark Pacts — Legendary Creature — Human Wizard {4}{B},
// 4/4 (Unknown Event, S82 GAP8 g055, S8-32, #6479):
//
//	"At the beginning of your upkeep, you lose 1 life and draw a card.
//	 Then, double the amount of life you lose and cards you draw for the
//	 rest of the game from this ability. (This is true even if this
//	 leaves the battlefield and returns.)"
//
// The amount is 2^n, where n is how many times this card's ability has
// resolved before: a game-long count kept on the card and the ability
// (Game.AbilityCountsEver), not on the object, so it survives the card
// leaving the battlefield and returning (the reminder text). Another
// Keeper, or a copy, is another card with its own count. The doubling
// is recorded after the loss and the draw, as printed ("Then").
//
// No simplification.
const keeperOfDarkPactsCount = "the-keeper-of-dark-pacts/doublings"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "e21cc22b-d7d0-435d-a87f-6aa8e0b96c9b",
		Name:         "The Keeper of Dark Pacts",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("The Keeper of Dark Pacts — lose life and draw cards, then double the amount", keeperOfDarkPactsUpkeep),
		},
	})
}

func keeperOfDarkPactsUpkeep(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	n := min(g.AbilityCountEver(item.SourceCardID, keeperOfDarkPactsCount), 30)
	amount := 1 << n
	if err := g.ChangePlayerLifeForEffect(item.SourceCardID, item.Controller, -amount); err != nil {
		return err
	}
	if err := (effects.DrawCards{Player: item.Controller, N: amount}).Apply(ctx); err != nil {
		return err
	}
	g.AddAbilityCountEverForEffect(item.SourceCardID, keeperOfDarkPactsCount, 1)
	return nil
}
