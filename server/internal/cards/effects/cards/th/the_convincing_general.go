package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Convincing General — Legendary Creature — Shapeshifter {W}{U}{B}{R}{G}, 5/5 (Unknown Event playtest, S82 seam
// S10-02, #6479):
//
//	"Changeling (This card is every creature type.)
//	 As the game begins, if this creature is your commander, choose two creature types. For the rest of the game,
//	 treat those two types like they're the same among your creatures and creature cards everywhere.
//	 {3}, {T}: Choose a creature type. Draw a card for each creature you control of that type."
//
// The second paragraph is a commander's start-of-game rule
// (game.ConspiracyPregame.CommanderTypeEquivalence): before the opening hands
// are drawn, the owner of a General that is their commander in the command
// zone chooses a creature type and then a different one, and from then on,
// wherever the General goes, each creature that player controls and each
// creature card they own in any zone that has one of the two types also has
// the other (game/type_equivalence.go). Every creature-type check reads it,
// on and off the battlefield. A General that is not its owner's commander
// asks nothing.
//
// The activated ability's type is chosen as it resolves (#2382), and the
// count is the creatures its controller controls then, each of the chosen
// type through the layered view: a changeling counts for every type, and so
// does a creature of a type the controller's record makes equivalent.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5dd4e011-c5e7-488f-a592-d72dfe00a493",
		Name:            "The Convincing General",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"changeling"},
		Pregame:         &game.ConspiracyPregame{CommanderTypeEquivalence: true},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, {T}: Choose a creature type. Draw a card for each creature you control of that type.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				effects.ChooseCreatureTypeTail(g, item.Controller, item.SourceCardID, "The Convincing General — choose a creature type",
					effects.NewContext(g, item).ItemTail(convincingGeneralTypeChosen))
				return nil
			},
		}},
	})
}

// convincingGeneralTypeChosen draws a card for each creature of the chosen
// type the ability's controller controls. An on-disk key: never renamed,
// never reused.
var convincingGeneralTypeChosen = effects.CreatureTypeChosen("then/s82-seam10-02-convincing-general-draw", func(ctx *effects.Context, t string, _ game.TailOutcome) error {
	controller := ctx.Controller()
	return effects.DrawCards{Player: controller, N: len(effects.CreaturesOfTypeYouControl(ctx.Game, controller, t))}.Apply(ctx)
})
