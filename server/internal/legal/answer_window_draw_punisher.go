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
// have a triggered row declared Fires opponent_draw, by instance ID, each
// with its drawPunisherHealth, or nil when there are none.
func opposingDrawPunishers(g *game.Game, seat uuid.UUID) map[uuid.UUID]int {
	if g.Battlefield == nil {
		return nil
	}
	var out map[uuid.UUID]int
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if !g.IsOpponent(seat, c.Controller) || !firesOnOpponentDraw(c) {
			continue
		}
		if out == nil {
			out = map[uuid.UUID]int{}
		}
		out[c.InstanceID] = drawPunisherHealth(c)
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

// drawPunisherHealth is the damage that would remove c (#7752): a
// creature's toughness less the damage marked on it, a planeswalker's
// loyalty. 0 when damage can't be read: an indestructible creature, a
// toughness the engine doesn't know, any other permanent.
func drawPunisherHealth(c *game.Card) int {
	switch {
	case c.IsCreature():
		if !c.ToughnessIsKnown() || game.IsIndestructible(c) {
			return 0
		}
		return max(c.CurrentToughness()-c.DamageMarked, 1)
	case c.IsPlaneswalker():
		return max(c.Counters[game.CounterLoyalty], 1)
	}
	return 0
}

// pickedUnder is the clauses a move's targets were picked under: the
// arguments of game.AnnouncedClauses.
type pickedUnder struct {
	spec     *game.TargetSpec
	modeSpec *game.ModeSpec
	modes    []int
}

// drawPunisherVerdict is the match: true for a move with no verdict that
// targets one of w.drawPunishers, else v. A target clause whose declared
// purpose only deals a fixed amount of damage (damageOnlyClause) matches
// only when that damage would remove the punisher (#7752): Lightning
// Strike's 3 doesn't kill Sheoldred, the Apocalypse, whose row fires on
// the draw all the same. A damage clause the reading can't size (X, per
// tapped, the cast's mana value) still matches. A target picked under a
// clause of the announcement `an` declared Beneficial never matches:
// Kiora's Follower untapping it leaves it where it is.
func (w *answerWindow) drawPunisherVerdict(targets []game.TargetRef, slots *game.TargetPurposes, an pickedUnder, v *bool) *bool {
	if v != nil || len(w.drawPunishers) == 0 {
		return v
	}
	for _, r := range targets {
		if r.Kind != game.TargetCard {
			continue
		}
		health, ok := w.drawPunishers[r.ID]
		if !ok {
			continue
		}
		if dmg := fixedDamageOnly(slots, r.Slot); dmg > 0 && health > 0 && dmg < health {
			continue
		}
		if game.AnnouncedTargetBeneficial(an.spec, an.modeSpec, an.modes, r) {
			continue
		}
		yes := true
		return &yes
	}
	return v
}

// fixedDamageOnly is the damage the declared clause at `slot` deals its
// pick when that is all it does and its amount is printed
// (damageOnlyClause, with no X, per-tapped or mana-value amount), else 0.
func fixedDamageOnly(slots *game.TargetPurposes, slot int) int {
	if !damageOnlyClause(slots, slot) {
		return 0
	}
	for _, t := range slots.List() {
		if t.Slot == slot && !t.DamageIsX && t.DamagePerTapped == 0 && !t.DamageIsCastMV {
			return t.Damage
		}
	}
	return 0
}
