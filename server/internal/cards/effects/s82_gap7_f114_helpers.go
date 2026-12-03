package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f114_helpers.go — S82 GAP7 batch f114 (#6479): perpetual
// changes beyond a keyword (seam S7-04).

// Gap7F114ValiantFarewellLeaves schedules Valiant Farewell's "When that
// creature leaves the battlefield this turn, you get a boon …": a delayed
// trigger (CR 603.7) that watches the creature `id` for the rest of the
// turn and triggers once, giving the spell's controller the boon the
// spell's card declares (EmblemSpec{Boon: true}).
func Gap7F114ValiantFarewellLeaves(ctx *Context, id uuid.UUID) {
	g := ctx.Game
	d := g.UntilEndOfTurnDuration()
	g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
		Controller:   ctx.Controller(),
		SourceCardID: ctx.Source(),
		Label:        "Valiant Farewell — you get a boon",
		On:           []game.EventKind{game.EventLTB},
		Condition:    theListedObjectLeftCondition,
		Cards:        []uuid.UUID{id},
		Duration:     &d,
		Body:         gap7F114ValiantFarewellBoonBody,
	})
}

// gap7F114ValiantFarewellBoonBody gives the trigger's controller the boon
// Valiant Farewell's card declares. An on-disk key: never renamed, never
// reused.
var gap7F114ValiantFarewellBoonBody = game.SimpleDelayedBody("boon/valiant-farewell", func(g *game.Game, item *game.StackItem) error {
	return g.CreateEmblemForEffect(item.Controller, item.SourceCardID)
})
