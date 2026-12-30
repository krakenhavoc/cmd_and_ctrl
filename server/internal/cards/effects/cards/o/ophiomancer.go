package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ophiomancer — Creature — Human Shaman {2}{B}, 2/2 (EDHREC rank 645):
//
//	"At the beginning of each upkeep, if you control no Snakes,
//	 create a 1/1 black Snake creature token with deathtouch."
//
// A deathtouch blocker every turn, and a sacrifice-fodder engine
// with any outlet: sacrifice the Snake on your turn, get a new one on
// each opponent's upkeep. "EACH upkeep" — no controller gate on the
// event.
//
// The intervening-if (CR 603.4) is checked BOTH times: in AppliesTo,
// so no trigger goes on the stack while a Snake is out, and again at
// resolution, so a Snake that arrives in response (an opponent's
// Ophiomancer trigger resolving first, a token copy) stops the
// second one. Most intervening-if cards in the catalog check only at
// trigger time; this one can afford the re-check because the condition
// is a board read with no target.
//
// The resolution is declared to the trigger-order check (#9311): a read of
// the board, then the token. Beside another Snake maker the batch still
// asks.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "55eca80c-dcd8-4c2f-aa0f-fb0aec7b80f7",
		Name:         "Ophiomancer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginUpkeep, func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return !effects.B05ControlsSubtype(g, source.Controller, source.TextSubtype("Snake"))
			}, "Ophiomancer — create a 1/1 Snake with deathtouch", effects.Do(effects.If{
				// CR 603.4: the condition is re-checked on resolution.
				Cond: effects.CondBoard{Name: "you control no Snakes", Test: func(ctx *effects.Context) bool {
					return !effects.B05ControlsSubtype(ctx.Game, ctx.Controller(), ctx.Game.TextReaderForEffect(ctx.Item).TextSubtype("Snake"))
				}},
				Then: []effects.Applier{effects.CreateToken{Template: effects.TokenCard("1/1 black Snake with deathtouch"), N: 1}},
			})),
		},
	})
}
