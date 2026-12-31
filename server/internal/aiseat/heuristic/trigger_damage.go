package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_damage.go is Config.PriceTriggerDamage (#9418): the target of the
// bot's own "it deals that much damage" trigger is priced by how much that
// is.
//
// Boros Reckoner's prompt said "any target" and no amount, so its pick was
// priced as removal. Dealt 2, the Reckoner sent them at a Brightcap Badger
// 3/4, which lived, over a Nissa, Who Shakes the World on 1 loyalty.
//
// The prompt now carries the damage (PendingChoiceView.TriggerDamage), and
// each pick is priced as that much damage is: a creature at removal only if
// it dies, a planeswalker by the loyalty it loses, a player by the life.
// The amount is on the prompt and not on a row, so it is read as well for a
// source that died to the damage, or for a Sliver that no longer has the
// ability it was granted.
//
// With it, reflected_damage.go's guess at the amount is not needed: it
// stays for a prompt that carries none.

// triggerDamageValue prices a pick_target answer for such a trigger. ok is
// false for any other prompt.
func (p *Policy) triggerDamageValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceTriggerDamage || ch == nil || ch.TriggerDamage <= 0 || len(targets) == 0 ||
		(ch.PickTarget != nil && ch.PickTarget.ChosenFor != "") {
		return 0, false
	}
	src := st.bf[ch.Source]
	if src == nil {
		src = st.departedSource(p.cfg, ch.Source)
	}
	if src != nil && src.Controller != "" && src.Controller != st.me {
		return 0, false
	}
	if src != nil && (!isCreature(src) || reflectsDamageOf(src) != "") {
		// The damaged creature deals it, not the Equipment or the
		// Wrathful Raptors that set it off, so their deathtouch and
		// colours say nothing.
		src = nil
	}
	if len(targets) == 1 && targets[0].Kind == "player" && targets[0].ID != st.me {
		// data180: the bot's own "that much damage" items already aimed at
		// the seat resolve first, each dealing at least 1. Seed 18011009 aimed
		// twenty Wrathful Raptors triggers at a seat on 1, and nineteen were
		// countered with the last opponent untouched. #10389: each deals
		// its own amount, so seed 19510603's 10 already at a seat on 5
		// sends the next 8 elsewhere.
		if e := st.evals[targets[0].ID]; e != nil && !e.Eliminated && e.Life > 0 &&
			st.pendingReflectsAt(p.cfg, ch.Source, targets[0].ID) >= e.Life {
			return 0, true
		}
	}
	if len(targets) == 1 && targets[0].Kind == "card" {
		// #10389: a permanent of a seat the bot's pending "that much
		// damage" already kills leaves the game with that player (CR
		// 800.4a), so damage to it does nothing. On seed 19510603 the 8 and
		// the 5 went at the dying seat's Drake and Mirko instead.
		if c := st.bf[targets[0].ID]; c != nil && c.Controller != st.me && !st.mate(c.Controller) {
			if e := st.evals[c.Controller]; e != nil && !e.Eliminated && e.Life > 0 &&
				st.pendingReflectsAt(p.cfg, ch.Source, c.Controller) >= e.Life {
				return 0, true
			}
		}
	}
	entry := &protocol.TargetPurposeView{Damage: ch.TriggerDamage}
	v, _ := p.pricedTargetsValue(st, targets, func(targetRef) *protocol.TargetPurposeView { return entry }, nil, src)
	return v, true
}

// pendingReflectsAt is the damage the bot's own triggered items, on the
// stack or announced in the pending batch, aim at seat as "that much
// damage": from source, or from any permanent whose trigger reflects
// damage (Wrathful Raptors and its copies). Each deals its EventDamage
// (#10231), the total its Dinosaur was dealt, and at least 1 when the
// view carries none (#10389: seed 19510603, round 11, counted a pending
// 10 as 1 against a seat on 5, and two more triggers were countered).
func (st *state) pendingReflectsAt(cfg Config, source, seat string) int {
	n := 0
	items := st.view.StackItems
	pending := st.view.PendingTriggers
	for i := range len(items) + len(pending) {
		it := (*protocol.StackItemView)(nil)
		if i < len(items) {
			it = &items[i]
		} else {
			it = &pending[i-len(items)]
		}
		if it.Controller != st.me || it.Kind != "triggered" ||
			!slices.ContainsFunc(it.Targets, func(r protocol.TargetRefView) bool { return r.Kind == "player" && r.ID == seat }) {
			continue
		}
		if it.SourceCardID == source {
			n += max(it.EventDamage, 1)
			continue
		}
		c := st.bf[it.SourceCardID]
		if c == nil {
			c = st.departedSource(cfg, it.SourceCardID)
		}
		if c != nil && reflectsDamageOf(c) != "" {
			n += max(it.EventDamage, 1)
		}
	}
	return n
}
