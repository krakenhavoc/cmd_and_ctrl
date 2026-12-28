package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// restrict_rows.go is #9466's Config.RestrictRowStopsCombat: "target
// creature can't attack or block this turn" is worth the block or the attack
// it stops, not the creature removed.
//
// Endbringer's "{C}, {T}" row declares a harm until end of turn with no
// amount, which temporaryHarmValue reads as removal of its pick. So the bot
// tapped its 5/5 in its own main phase, turn after turn, at creatures of
// seats it did not attack (+5.3 to +17.8). idle_restrict.go (#8010) refuses
// the row only once the turn's blocks are declared.
//
// With the switch on an opposing pick of such a row is worth what a tap of it
// would stop (tap_targets.go, #6968), in the same windows:
//
//   - the bot's own turn: the attack the bot's planner makes with the pick
//     unable to block, over the best one it has without that. "Can't attack"
//     is worth nothing then. A creature the row's own cost taps is left out
//     of the attack, and so are blockers the bot's rows on the stack
//     already stop.
//   - another seat's turn, before its attackers: a share of the creature
//     (tapAttackShare), if that player's side controls it and it can attack.
//     Whom it would attack isn't known yet.
//   - otherwise nothing, and the row is below passing.
//
// At a Two-Headed Giant table the active side is both its players
// (st.isActive). The attack on the bot's own turn is the bot's creatures
// alone, as in the rest of cant_block.go.
//
// The wire doesn't say which half of the restriction a card prints, so
// Netter en-Dal's "can't attack this turn" is read as this one.

// restrictOnlyRow reports whether row declares only a "can't attack or block
// this turn" restriction on its targets.
func restrictOnlyRow(row *protocol.ActivatedAbilityView) bool {
	if row == nil {
		return false
	}
	pv := row.Purpose
	if pv == nil || pv.Answers == nil || len(*pv.Answers) != 1 || (*pv.Answers)[0] != "restrict" || pv.Targets == nil || len(*pv.Targets) == 0 {
		return false
	}
	rest := *pv
	rest.Targets, rest.Answers = nil, nil
	if rest.Priced() {
		return false
	}
	for _, e := range *pv.Targets {
		e.Slot = 0
		if !bareHarmEntry(e) {
			return false
		}
	}
	return true
}

// restrictRowValue is what a restriction row of src with these picks stops
// now. ok is false with the switch off, for every other row, and for a pick
// of the bot's own side, which keeps its price as a harm.
func (p *Policy) restrictRowValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, targets []targetRef) (float64, bool) {
	if !p.cfg.RestrictRowStopsCombat || len(targets) == 0 || !restrictOnlyRow(row) {
		return 0, false
	}
	var picks []*protocol.CardView
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil || c.Controller == st.me || st.mateCard(c) {
			return 0, false
		}
		picks = append(picks, c)
	}
	if !st.myTurn {
		v := 0.0
		for _, c := range picks {
			if st.tapStopsAttack(c) && !hasRestriction(c, "cant_attack") {
				v += tapAttackShare * st.w.CreatureValue(c) * p.cfg.RemovalConfidence
			}
		}
		return v, true
	}
	var blockers []*protocol.CardView
	for _, c := range picks {
		if !c.Tapped && !hasRestriction(c, "cant_block") {
			blockers = append(blockers, c)
		}
	}
	// Before is the board once the bot's own restrictions on the stack have
	// resolved, with src tapped for this one.
	locked := st.pendingRestricts()
	tapped := src != nil && row.TapCost && src.AttackingTarget == ""
	if len(blockers) == 0 || (len(locked) == 0 && !tapped) {
		return p.openedAttack(st, blockers, true), true
	}
	cards := copyCards(st)
	for i := range cards {
		c := &cards[i]
		if tapped && c.InstanceID == src.InstanceID {
			c.Tapped = true
		}
		if locked[c.InstanceID] {
			c.Restrictions = append(slices.Clone(c.Restrictions), "cant_block")
		}
	}
	ns := p.forecastState(st, cards)
	for i, c := range blockers {
		blockers[i] = ns.bf[c.InstanceID]
	}
	return p.openedAttack(ns, blockers, true), true
}

// pendingRestricts is the permanents the bot's own restriction rows on the
// stack target.
func (st *state) pendingRestricts() map[string]bool {
	var out map[string]bool
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		src := st.bf[it.SourceCardID]
		if it.Kind != "activated" || it.Controller != st.me || src == nil {
			continue
		}
		for j := range src.ActivatedAbilities {
			row := &src.ActivatedAbilities[j]
			if row.Label != it.Label || !restrictOnlyRow(row) {
				continue
			}
			for _, t := range it.Targets {
				if out == nil {
					out = map[string]bool{}
				}
				out[t.ID] = true
			}
		}
	}
	return out
}
