package legal

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_draw_punisher.go is #7590, ADR 0009's amendment of
// 2026-12-23: in the seat's own upkeep, a cast or activation with no
// verdict of its own (an undeclared row, or one that declares remove)
// matches when it targets a permanent an opponent controls whose
// triggered row declares Fires opponent_draw (#6626): Sheoldred, the
// Apocalypse's "they lose 2 life", Smothering Tithe's Treasure, Orcish
// Bowmasters' ping.
//
// The upkeep is the last priority before the seat's draw step, and the
// draw there is a turn-based action taken before anyone gets priority
// (CR 504.1, 504.2), so the row fires on that draw unless its permanent
// is gone first. Removing it in the draw step does not stop the trigger,
// which is already waiting to go on the stack (CR 603.2, 603.3, 113.7a). The heuristic seat casts
// that removal in its own upkeep for this reason (removesDrawPunisher,
// #6626); smart auto-pass, which passes an empty upkeep of the seat's own
// for a move with no verdict, passed the play away for a player.
//
// A move that carries a verdict keeps it (Q2), and so does every other
// window: an opponent's upkeep (the draw it guards is that player's,
// not the seat's), the seat's own draw step, and a permanent of the
// seat's own. With the seat's own trigger on top of the stack, #7434's
// own-top hold still applies over this, since the seat gets priority in
// the upkeep again once it resolves (CR 117.3b).

// opposingDrawPunishers is the permanents seat's opponents control that
// have a triggered row declared Fires opponent_draw, by instance ID, or
// nil when there are none.
func opposingDrawPunishers(g *game.Game, seat uuid.UUID) map[uuid.UUID]bool {
	if g.Battlefield == nil {
		return nil
	}
	var out map[uuid.UUID]bool
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == seat || !firesOnOpponentDraw(c) {
			continue
		}
		if out == nil {
			out = map[uuid.UUID]bool{}
		}
		out[c.InstanceID] = true
	}
	return out
}

// firesOnOpponentDraw reports whether c, on the battlefield, has a
// triggered row declared to fire on each card an opponent of its
// controller draws: the rows the view shows (AbilityRowsOnBattlefieldPtr),
// so a face-down permanent has none. A row that declares
// SparesDrawStepDraw (Orcish Bowmasters, #7747) is left out: the draw
// the upkeep guards is the first card of the seat's draw step, which
// does not fire it. An extra draw-step draw from a trigger (Howling
// Mine) leaves the seat priority with that trigger on the stack first.
func firesOnOpponentDraw(c *game.Card) bool {
	for _, r := range game.AbilityRowsOnBattlefieldPtr(c) {
		if r.Kind == game.AbilityRowTriggered && r.Purpose.Fires == game.FiresOpponentDraw && !r.Purpose.SparesDrawStepDraw {
			return true
		}
	}
	return false
}

// drawPunisherVerdict is the match: true for a move with no verdict that
// targets one of w.drawPunishers, else v.
func (w *answerWindow) drawPunisherVerdict(targets []game.TargetRef, v *bool) *bool {
	if v != nil || len(w.drawPunishers) == 0 {
		return v
	}
	for _, r := range targets {
		if r.Kind == game.TargetCard && w.drawPunishers[r.ID] {
			yes := true
			return &yes
		}
	}
	return v
}
