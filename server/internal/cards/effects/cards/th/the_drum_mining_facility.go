package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Drum, Mining Facility — Plane — Earth (Doctor Who, S82 #5473):
//
//	"Whenever you roll the planar die, creatures you control get +1/+1
//	 and gain haste until end of turn.
//	 Whenever chaos ensues, end the turn."
//
// A plane (ADR 0216 §6). The first ability watches every roll of the
// planar die by the planar controller, whatever face it shows (the
// engine stamps a face on every planar roll; an ordinary die has none).
// The pump is a one-shot effect, so it affects the creatures there as it
// resolves (CR 611.2c). Chaos ending the turn is the shared "end the
// turn" (CR 724.1), the last instruction.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9f7e1607-34b5-4332-81e3-391fb49cd6ad",
		Name:         "The Drum, Mining Facility",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventRollDie, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return ev.PlanarFace != "" && ev.Actor == source.Controller
			}, "The Drum, Mining Facility — creatures you control get +1/+1 and gain haste until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					return effects.UntilEndOfTurn(effects.NewContext(g, item), uuid.Nil, effects.And(effects.Creature(), effects.YouControl()),
						"The Drum, Mining Facility — +1/+1 and haste", game.ModifyPTMod(1, 1), game.AddKeywordsMod("haste"))
				}),
			effects.WheneverChaosEnsues("The Drum, Mining Facility — end the turn", effects.Do(effects.EndTheTurn{})),
		},
	})
}
