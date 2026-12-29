package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// equip_move.go — #2449: an equip that only moves an Equipment between
// the bot's own creatures buys what the new host gains, and no more.
//
// The flat activation price (ActivateBase plus OwnPermanentTarget for
// the creature it points at) presumes the ability does something for
// the bot. The first equip of an Equipment does. Moving it again does
// not, of itself: the Equipment leaves one of the bot's creatures to
// join another, and the board gains only the difference between the
// two hosts. Priced flat, a free equip (Lightning Greaves' Equip {0})
// beat passing from either side, so the bot moved it back and forth
// for ever, the CR 732 breaker named it, and the runner held on it
// with the table stopped (#810's hold).
//
// The rule: a move between two of the bot's own creatures is worth
// taking only when the new host, as it stands, is worth more than the
// current host is WITH the Equipment. Re-equipping the creature it is
// already on does nothing at all (CR 701.3b).
//
// Comparing the new host without the Equipment against the old host
// with it is what makes the rule settle. The wire carries each
// creature's current power, toughness and keywords, so the old host's
// value includes whatever the Equipment gives it and the new host's
// does not. A move needs v(new) > v(old with it), and the move back
// would need v(old) > v(new with it). For any Equipment that does not
// make its host worth less, both cannot hold, and along any chain of
// moves the hosts' values strictly rise, so the Equipment comes to
// rest. That is the guarantee #2449 needs; picking the best host is
// ADR 0126's "Equipment's best host", which stays out of scope. The
// haste case the issue names (moving Greaves onto a summoning-sick
// creature before combat) is not modelled: the bot keeps the Equipment
// where it is unless the new host is plainly the better creature.
//
// The first equip of an unattached Equipment, and moving one off a
// creature the bot no longer controls, are not lateral moves and keep
// the flat price.

// idleEquipMove prices an equip that gains nothing: below passing,
// which scores 0, like zeroXActivation and for the same reason: a
// repeatable move that buys nothing is a loop, and the CR 732 breaker
// stops a table that feeds one (ADR 0055).
const idleEquipMove = -1.0

// idleEquip reports whether this activation of src is an equip that
// moves src between two of the bot's own creatures, or onto the one it
// is already on, without the new host being the better creature.
// With PriceReconfigure, it also covers reconfigure attaches and holds
// the unattach half until its body-for-boost trade can be priced.
func (st *state) idleEquip(cfg Config, src *protocol.CardView, cp activateParams) bool {
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || (!row.Equip && !(cfg.PriceReconfigure && row.Reconfigure)) {
		return false
	}
	// An unattach has no target. Its returned body and the boost lost
	// by the host are not declared on the row, so a flat activation
	// bonus would pay to detach and then attach again (#4321). Hold it
	// until that trade can be priced. Ordinary equips are unaffected.
	if row.Reconfigure && cfg.PriceReconfigure && len(cp.Targets) == 0 {
		return true
	}
	host := st.attach.hostOf(src)
	if host == nil || host.Controller != st.me || !isCreature(host) {
		return false
	}
	var target *protocol.CardView
	for _, t := range cp.Targets {
		if t.Kind == "player" {
			continue
		}
		target = st.bf[t.ID]
		break
	}
	if target == nil {
		return false
	}
	if target.InstanceID == host.InstanceID {
		// CR 701.3b: attaching an Equipment to the object it is
		// already attached to does nothing.
		return true
	}
	if target.Controller != st.me {
		return false
	}
	if cfg.EquipKeepsFreshHaste && st.hostNeedsHaste(src, host, target) {
		return true
	}
	// #7833: off a creature that keeps it onto one that stops being a
	// creature when this turn ends, where it falls off (CR 301.5c).
	if cfg.AttachHostsLastTheTurn && target.CreatureThisTurnOnly && !host.CreatureThisTurnOnly {
		return true
	}
	if st.triggerHoldsHost(cfg, src, host, target) {
		return true
	}
	return st.w.CreatureValue(target) <= st.w.CreatureValue(host)
}

// hostNeedsHaste is Config.EquipKeepsFreshHaste (#3615 judged33): before
// the bot's attack, a haste Equipment (Swiftfoot Boots, Lightning
// Greaves) on a creature that entered this turn is what lets that
// creature attack. Moving it to a creature that did not enter this turn
// gives that creature nothing it needs for the attack and takes the
// attack away from the host, so the move is idle.
//
// Without it the two rules disagreed and the bot looped: in
// judged-cfe6fd3e-2720-s3 (seed 860907, turn 45) Boots went from Archmage
// Emeritus, cast that turn, to Liberator, Urza's Battlethopter (a bigger
// creature, so the #2449 comparison let it through), then back to the
// now summoning-sick Emeritus by equip_haste.go's #7150 rule, five
// equips at {1} each, spending the mana Dovin's Veto needed.
//
// A target that also entered this turn is left to the value comparison,
// as equip_haste.go leaves it.
func (st *state) hostNeedsHaste(src, host, target *protocol.CardView) bool {
	if !st.myTurn || (st.step != "precombat_main" && st.step != "begin_combat") || !grantsHaste(src) {
		return false
	}
	if !st.enteredThisTurn(host.InstanceID) || st.enteredThisTurn(target.InstanceID) {
		return false
	}
	return couldAttack(host)
}

// equipRestsOn reports whether idleEquip would leave src on h once a first
// equip put it there with grant g (#7864, Config.FirstEquipAtRest): no
// other of hosts is a move it would take. h with the grant is g.with(h),
// the body the move rule would compare. The haste hold (hostNeedsHaste)
// is read as idleEquip reads it, with a summoning-sick host taken as one
// that entered this turn.
func (st *state) equipRestsOn(cfg Config, src *protocol.CardView, g attachGrant, h *protocol.CardView, hosts []*protocol.CardView) bool {
	up := g.with(h)
	if grantsHaste(src) {
		up.SummoningSick = false
	}
	if cfg.EquipKeepsFreshHaste && st.myTurn && (st.step == "precombat_main" || st.step == "begin_combat") &&
		grantsHaste(src) && (st.enteredThisTurn(h.InstanceID) || h.SummoningSick) && couldAttack(up) {
		return true
	}
	return st.equipMovesTo(cfg, src, g, h, hosts) == nil
}

// equipMovesTo is the creature among hosts that idleEquip would move src
// onto from h, once a first equip put it there with grant g: the one worth
// most of those the move rule lets it go to, nil when there is none. The
// haste hold is equipRestsOn's.
func (st *state) equipMovesTo(cfg Config, src *protocol.CardView, g attachGrant, h *protocol.CardView, hosts []*protocol.CardView) *protocol.CardView {
	up := g.with(h)
	if grantsHaste(src) {
		up.SummoningSick = false
	}
	v := st.w.CreatureValue(up)
	var to *protocol.CardView
	best := v
	for _, y := range hosts {
		if y.InstanceID == h.InstanceID {
			continue
		}
		// #9313: idleEquip's #7833 check, which refuses the move onto a
		// creature for this turn only.
		if cfg.FirstEquipCountsTheMove && cfg.AttachHostsLastTheTurn && y.CreatureThisTurnOnly && !h.CreatureThisTurnOnly {
			continue
		}
		if yv := st.w.CreatureValue(y); yv > best && !st.triggerHoldsHost(cfg, src, up, g.with(y)) {
			to, best = y, yv
		}
	}
	return to
}

// triggerHoldsHost is the host-trigger half of Config.FirstEquipAtRest
// (#7864; the rows #7669 reads): before the bot's attack,
// an Equipment whose row waits on its host's attack or combat damage
// (Mage Slayer, Sword of the Animist) stays on a host that can still fire
// it this turn rather than move onto one that can't (a creature cast this
// turn). Without it the first equip, which credits the firing, put Mage
// Slayer on the 3/3 that can attack and the move rule took it off again
// onto the summoning-sick 5/5 in the next window, paying the equip twice
// and losing the trigger. host and target are as they would stand with
// src on them.
func (st *state) triggerHoldsHost(cfg Config, src, host, target *protocol.CardView) bool {
	if !cfg.FirstEquipAtRest || !st.myTurn {
		return false
	}
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind != "triggered" || (r.HostTrigger != "attacks" && r.HostTrigger != "combat_damage") {
			continue
		}
		t := hostTrigger{hit: r.HostTrigger == "combat_damage"}
		if st.firesThisTurn(t, host) && !st.firesThisTurn(t, target) {
			return true
		}
	}
	return false
}
