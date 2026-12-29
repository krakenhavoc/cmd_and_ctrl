package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hedron Crab — Creature — Crab {U}, 0/2 (EDHREC rank 1422):
//
//	"Landfall — Whenever a land you control enters, target player
//	 mills three cards."
//
// The mill deck's one-drop. A targeted landfall trigger: the
// condition is Tireless Provisioner's (any land entering under the
// controller's control — played, fetched or returned), the target is
// a real target clause the engine prompts for when the trigger goes
// on the stack, and the mill is the ordinary primitive, so an empty
// library is the SBA's problem and not the Crab's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7216f974-3c84-40ef-b904-82019900c204",
		Name:         "Hedron Crab",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{MillPlan: true},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventETB},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B13LandYouControlEntered(ev, source, g)
			},
			// #9992: a land you control, declared for the trigger-order check.
			EntryWatch: game.EntryWatch{Land: true, YourControl: true},
			Targets:    effects.TargetPlayer("target player"),
			// #7614: declared, so a bot plays the Crab before its land.
			Purpose: game.Purpose{LandfallPayoff: &game.LandfallPayoff{MillsOthers: 3}},
			Key:     "Hedron Crab — target player mills three cards",
			Effect: func(g *game.Game, item *game.StackItem) error {
				if len(item.Targets) == 0 || item.Targets[0].Kind != game.TargetPlayer {
					return nil
				}
				return effects.MillCards{Player: item.Targets[0].ID, N: 3}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
