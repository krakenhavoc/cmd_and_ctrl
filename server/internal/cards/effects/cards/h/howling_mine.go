package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Howling Mine — Artifact {2}:
//
//	"At the beginning of each player's draw step, if this artifact is
//	 untapped, that player draws an additional card."
//
// A group-hug symmetrical draw engine, and the reason it is in a
// draw sprint rather than a politics one: the deck playing it has
// draw payoffs and the rest of the table does not.
//
// Two clauses worth being precise about.
//
// EACH PLAYER'S draw step, not yours — so the trigger fires four
// times a turn cycle at a four-player table, and the drawer is the
// event's Actor, read at resolution off the item's carried trigger
// context (item.Trigger.Event.Actor, #1223), rather than the Mine's
// controller.
//
// IF THIS ARTIFACT IS UNTAPPED is a CR 603.4 intervening-if clause,
// checked twice: once when the trigger would go on the stack, and
// again on resolution. Tapping the Mine in response is the whole
// interaction (with Winter Orb, or a tapper) and it has to work, so
// the check is in AppliesTo *and* in the effect body.
//
// The trigger arrives after the turn-based draw has already happened
// — CR 504.1 does not use the stack — which is what "an ADDITIONAL
// card" means.
//
// No simplifications. Shipped unreviewed and audited in #74's
// theme-deck pass, where the Mine's extra card is counted on its
// controller's draw step and again on an opponent's
// (blue_draw_deck_smoke_test.go).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d26b27db-a567-4631-b4b6-7294222fbdd1",
		Name:         "Howling Mine",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventBeginDrawStep},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				// Intervening-if, first check (CR 603.4): a tapped
				// Mine never puts the trigger on the stack at all.
				return !source.Tapped
			},
			Key: "Howling Mine — draw an additional card",
			// #7717: each player's own card, and none while it's tapped.
			Purpose: game.Purpose{Fires: game.FiresEachDrawStep, Draws: 1, WhileUntapped: true},
			// Intervening-if, second check (CR 603.4): tapping
			// the Mine in response is the play, and it has to stop
			// the draw. Declared, so the order check can read it
			// beside Rites of Flourishing (#7984).
			Effect: effects.Do(effects.If{
				Cond: effects.CondThisUntapped{},
				Then: []effects.Applier{effects.TheDrawStepPlayerDraws{N: 1}},
			}),
		}},
	})
}
