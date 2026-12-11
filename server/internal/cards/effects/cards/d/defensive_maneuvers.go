package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Defensive Maneuvers — Instant {3}{W} (Onslaught):
//
//	"Creatures of the creature type of your choice get +0/+4 until end of
//	 turn."
//
// Tribal Unity's shape without the X: the type is chosen on resolution and
// every creature of it, anyone's, gets the boost (a changeling has every
// type, CR 702.73a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "812701c3-c9b7-4877-bf2e-c37e0f551c45",
		Name:         "Defensive Maneuvers",
		Purpose:      game.Purpose{Answers: game.AnswerPump},
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			effects.ChooseCreatureTypeTail(ctx.Game, item.Controller, item.SourceCardID, "Defensive Maneuvers — choose a creature type",
				ctx.ItemTail(defensiveManeuversTypeChosen))
			return nil
		},
	})
}

var defensiveManeuversTypeChosen = effects.CreatureTypeChosen("then/defensive-maneuvers-type-chosen", func(ctx *effects.Context, t string, _ game.TailOutcome) error {
	return effects.BoostUntilEOT{
		Match:     effects.OfCreatureType(t),
		Power:     0,
		Toughness: 4,
		Label:     "Defensive Maneuvers — +0/+4",
	}.Apply(ctx)
})
