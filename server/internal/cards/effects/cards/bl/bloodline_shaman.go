package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bloodline Shaman — Creature — Elf Wizard Shaman {1}{G}, 1/1 (Onslaught, #5610):
//
//	"{T}: Choose a creature type. Reveal the top card of your library. If that
//	 card is a creature card of the chosen type, put it into your hand.
//	 Otherwise, put it into your graveyard."
//
// The type is chosen as the ability resolves, as Bloodline Bidding does, then
// the top card is revealed (Call of the Wild's reveal): a creature card of that
// type goes to the hand, anything else to the graveyard as an ordinary move.
// A changeling is of every type. An empty library does nothing. Its {T} cost
// means summoning sickness applies (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a9c2bf1b-2d5e-42c5-bc76-8429aaae161c",
		Name:         "Bloodline Shaman",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Choose a creature type. Reveal the top card of your library. If that card is a creature card of the chosen type, put it into your hand. Otherwise, put it into your graveyard.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				effects.ChooseCreatureTypeTail(g, item.Controller, item.SourceCardID, "Bloodline Shaman — choose a creature type",
					effects.NewContext(g, item).ItemTail(bloodlineShamanTypeChosen))
				return nil
			},
		}},
	})
}

// bloodlineShamanTypeChosen reveals the top card and routes it by the chosen
// type. An on-disk key.
var bloodlineShamanTypeChosen = effects.CreatureTypeChosen("then/bloodline-shaman-type-chosen", func(ctx *effects.Context, t string, _ game.TailOutcome) error {
	return effects.OldD039RevealTopTakeCreatureOfTypeElseGraveyard(ctx, t, "Bloodline Shaman — revealed from the top of the library")
})
