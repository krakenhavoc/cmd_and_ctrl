package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ob Nixilis, the Fallen — Legendary Creature — Demon {3}{B}{B}, 3/3
// (EDHREC rank 1956):
//
//	"Landfall — Whenever a land you control enters, you may have
//	 target player lose 3 life. If you do, put three +1/+1 counters
//	 on Ob Nixilis."
//
// The landfall drain that grows. An optional, targeted landfall
// trigger: the "may" is the prompt, the target is picked when the
// trigger goes on the stack, and "if you do" is read at resolution
// — a target who left the game loses nothing and the counters do
// not come. The counters need Ob Nixilis still on the battlefield;
// a trigger that resolves after he has died still drains the
// player, as printed, and puts counters on nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "154104b7-4125-4276-8bc7-9a6edfe48cb9",
		Name:         "Ob Nixilis, the Fallen",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventETB},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := effects.EnteredUnderYourControl(ev, source, g, false)
				return ok && c.IsLand()
			},
			OptionalPrompt: &game.TriggerOptionalPrompt{Question: "Ob Nixilis, the Fallen — have target player lose 3 life? (He gets three +1/+1 counters.)"},
			Targets:        effects.TargetPlayer("target player"),
			Key:            "Ob Nixilis, the Fallen — target player loses 3 life, three +1/+1 counters",
			// One player's life loss has no field, so only the counters are
			// declared (#7632).
			Purpose: game.Purpose{LandfallPayoff: &game.LandfallPayoff{Counters: 3}},
			// #9986: two footprinted steps, so a batch beside it asks only
			// when the order can show (ADR 0018). The counters wait for a
			// prompt the life loss asks (CR 608.2c, #4155): Do runs them
			// after it. A single target that is no longer legal stops the
			// whole ability (CR 608.2b), so there are no counters either.
			Effect: effects.Do(
				effects.TargetPlayerLosesLife{N: 3},
				effects.CounterOnThis{Kind: game.CounterPlusOne, N: 3},
			),
		}},
	})
}
