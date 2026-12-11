package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// vigeanIntuitionTypes are the card types the prompt offers, in the order the
// card prints them: the Comprehensive Rules' nine.
var vigeanIntuitionTypes = []string{"Artifact", "Battle", "Creature", "Enchantment", "Instant", "Kindred", "Land", "Planeswalker", "Sorcery"}

// Vigean Intuition — Instant {3}{G}{U} (Dissension, S82 gap batch d076, #5598):
//
//	"Choose a card type, then reveal the top four cards of your library. Put all
//	 cards of the chosen type revealed this way into your hand and the rest into
//	 your graveyard. (Artifact, battle, creature, enchantment, instant, kindred,
//	 land, planeswalker, and sorcery are card types.)"
//
// Winding Way's body with the pick widened to the nine card types: the type is
// asked first, the top four are revealed to the table, every card of the chosen
// type goes to the hand (a card with several types counts for each one it has)
// and the rest are put into the graveyard, not milled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0be157fa-b2d3-415e-acb0-173fd1603fde",
		Name:         "Vigean Intuition",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			options := make([]game.ChoiceOption, 0, len(vigeanIntuitionTypes))
			for _, name := range vigeanIntuitionTypes {
				options = append(options, game.ChoiceOption{Label: name})
			}
			ctx.Game.QueueOptionPickForEffect(game.OptionPickPrompt{
				Chooser:  item.Controller,
				Source:   ctx.Source(),
				Question: "Vigean Intuition — choose a card type",
				Options:  options,
				ThenKey:  vigeanIntuitionChosen,
			})
			return nil
		},
	})
}

// vigeanIntuitionChosen reveals the top four and takes every card of the chosen
// type. An on-disk key: never renamed, never reused.
var vigeanIntuitionChosen = game.RegisterOptionPickThen("option-pick/gap5-d076-vigean-intuition-type", func(g *game.Game, r game.OptionPicked) error {
	if r.Option == nil {
		return nil
	}
	chosen := lowerCardType(r.Option.Label)
	return effects.Cmdr2B15RevealTopTakeAllMatching(g, r.Chooser, r.Source, 4,
		"Vigean Intuition — reveal the top four cards, "+r.Option.Label+" cards to your hand and the rest to your graveyard",
		func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.HasCardType(chosen) })
})

// lowerCardType is a card type as Card.HasCardType reads it.
func lowerCardType(label string) string {
	b := []byte(label)
	for i, ch := range b {
		if ch >= 'A' && ch <= 'Z' {
			b[i] = ch + ('a' - 'A')
		}
	}
	return string(b)
}
