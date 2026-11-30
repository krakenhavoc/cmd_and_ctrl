package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Safe Haven — Land (The Dark, S82 OLD b863, #5638):
//
//	"{2}, {T}: Exile target creature you control.
//	 At the beginning of your upkeep, you may sacrifice this land. If you do,
//	 return each card exiled with this land to the battlefield under its owner's
//	 control."
//
// The two abilities are linked (CR 607.2a): the exile stamps each creature as
// "exiled with" this land object (ExileTarget.Linked), and the upkeep ability
// reads that link off this object, so a land that left and came back has no
// claim on them (CR 400.7). The "may" is asked as the trigger resolves; if the
// land really leaves, every card still in exile with it returns at once under
// its owner's control (Mirror of Life Trapping's return), a token not at all
// (CR 111.8). The link is read before the sacrifice, from the land as it stood.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8f7f4061-8998-40e9-b980-c63f27e7a5cd",
		Name:         "Safe Haven",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}: Exile target creature you control.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature you control", effects.YouControl()),
			Effect:  effects.MeasureOfAManExile,
		}},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.AtYourUpkeep("Safe Haven — sacrifice it, then return each card exiled with it to the battlefield under its owner's control",
				func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					ctx := effects.NewContext(g, item)
					return effects.SacrificePermanent{Target: ctx.Source(), ThenTail: ctx.ItemTail(safeHavenReturn)}.Apply(ctx)
				}),
				"Safe Haven — sacrifice it to return the exiled cards?"),
		},
	})
}

// safeHavenReturn is "if you do, return each card exiled with this land to the
// battlefield under its owner's control": told the land when it really left,
// it reads the link off the land as it last stood and returns every card still
// in exile with it at once. An on-disk key: never renamed, never reused.
var safeHavenReturn = effects.CardTail("tail/s82-old-b863-safe-haven-return", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range ctx.Game.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		ids = append(ids, c.InstanceID)
	}
	if len(ids) == 0 {
		return nil
	}
	return effects.ReturnFromExileTogether{Targets: ids}.Apply(ctx)
})
