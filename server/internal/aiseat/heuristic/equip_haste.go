package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// equip_haste.go is Config.EquipHasteToFresh (#7150): an equip of the
// bot's own haste Equipment (Lightning Greaves, Swiftfoot Boots) onto a
// summoning-sick creature of its own, in its precombat main phase, is
// priced by the attack the creature then makes this turn (attackGivenUp,
// the number animate_attack.go and crew_attack.go price an attack by).
//
// judged-c442010a-1551-s2: Greaves' equip {0} could move from Ureni (cast
// on an earlier turn, so it attacks without the haste) to the
// summoning-sick Teval, a 6/6 flying lifelink attacker. equip_move.go's
// idleEquip read the move as Greaves going to a smaller creature and
// priced it below passing.
//
// A host that entered this turn needs the haste itself, so the move is
// left to idleEquip, and so is a pick with haste of its own. With
// Config.PriceAttachHosts (#7205) a first equip is left to
// attach_host.go, so the two do not price one equip two ways.

// grantsHaste reports whether c's static rows give the creature it is
// attached to haste ("Equipped creature has hexproof and haste.",
// "Attached creature has haste and shroud.").
func grantsHaste(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "static" {
			continue
		}
		l := strings.ToLower(r.Label)
		if (strings.HasPrefix(l, "equipped creature has") || strings.HasPrefix(l, "attached creature has")) && strings.Contains(l, "haste") {
			return true
		}
	}
	return false
}

// equipHasteValue prices an equip of src onto a summoning-sick creature.
// False when the Config, the row, the window or the pick does not price
// one.
func (p *Policy) equipHasteValue(st *state, src *protocol.CardView, cp activateParams) (float64, bool) {
	if !p.cfg.EquipHasteToFresh || src == nil || src.Controller != st.me || !st.myTurn {
		return 0, false
	}
	if st.step != "precombat_main" && st.step != "begin_combat" {
		return 0, false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || !row.Equip || !grantsHaste(src) {
		return 0, false
	}
	var pick *protocol.CardView
	for _, t := range cp.Targets {
		if t.Kind != "player" {
			pick = st.bf[t.ID]
			break
		}
	}
	if pick == nil || pick.Controller != st.me || !isCreature(pick) || !pick.SummoningSick || hasKeyword(pick, "haste") {
		return 0, false
	}
	host := st.attach.hostOf(src)
	if host != nil {
		if host.InstanceID == pick.InstanceID || st.enteredThisTurn(host.InstanceID) {
			return 0, false
		}
	}
	// #7205: with Config.PriceAttachHosts a first equip (src on none of
	// the bot's creatures) is ranked by what the grant adds to each host
	// (attach_host.go), which counts this haste's attack and also what
	// the host already has; this price is for a move off a host.
	if p.cfg.PriceAttachHosts && (host == nil || host.Controller != st.me || !isCreature(host)) {
		return 0, false
	}
	hasted := *pick
	hasted.SummoningSick = false
	hasted.Abilities = append(append([]string(nil), pick.Abilities...), "haste")
	if !couldAttack(&hasted) {
		return 0, false
	}
	return p.attackGivenUp(st, &hasted), true
}
