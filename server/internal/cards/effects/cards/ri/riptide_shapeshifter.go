package cardsri

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Riptide Shapeshifter — Creature — Shapeshifter {3}{U}{U}, 3/3 (Onslaught, S82, #5610):
//
//	"{2}{U}{U}, Sacrifice this creature: Choose a creature type. Reveal
//	 cards from the top of your library until you reveal a creature card of
//	 that type. Put that card onto the battlefield and shuffle the rest into
//	 your library."
//
// The type is chosen as the ability resolves (#2382), after the sacrifice.
// The reveal stops on the first creature card of the type (a changeling is
// of every type); a library without one is revealed entire and shuffled,
// nothing entering. The revealed cards stay in the library, so "shuffle the
// rest into your library" is a shuffle once the card has entered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "49f292ab-0533-436b-a309-8bc795b66e5c",
		Name:         "Riptide Shapeshifter",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{U}{U}, Sacrifice this creature: Choose a creature type. Reveal cards from the top of your library until you reveal a creature card of that type. Put that card onto the battlefield and shuffle the rest into your library.",
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker},
			Cost:    effects.Plus(effects.ManaCost("{2}{U}{U}"), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				effects.ChooseCreatureTypeTail(g, item.Controller, item.SourceCardID, "Riptide Shapeshifter — choose a creature type",
					effects.NewContext(g, item).ItemTail(riptideShapeshifterTypeChosen))
				return nil
			},
		}},
	})
}

// riptideShapeshifterTypeChosen reveals until a creature card of the type,
// puts it onto the battlefield, and shuffles. An on-disk key: never
// renamed, never reused.
var riptideShapeshifterTypeChosen = effects.CreatureTypeChosen("then/s82-old-d049-riptide-shapeshifter-reveal", func(ctx *effects.Context, t string, _ game.TailOutcome) error {
	player := ctx.Controller()
	run, hit := effects.RevealUntil(ctx, player, func(c game.Card) bool { return c.IsCreature() && c.HasSubtype(t) },
		"Riptide Shapeshifter — reveal until a creature card of the chosen type")
	return effects.PutFromLibraryOntoBattlefield{
		Player:   player,
		Cards:    run,
		Match:    func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return hit != uuid.Nil && c.InstanceID == hit },
		All:      true,
		ThenTail: riptideShapeshifterShuffle,
	}.Apply(ctx)
})

// riptideShapeshifterShuffle is "shuffle the rest into your library". An
// on-disk key.
var riptideShapeshifterShuffle = effects.PutFromLibraryTail("put-from-library/s82-old-d049-shuffle-the-rest",
	func(ctx *effects.Context, res effects.PutFromLibraryResult) error {
		return ctx.Game.ShuffleLibraryForEffect(res.Player)
	})
