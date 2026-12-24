package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mode_team_pump.go — #7155: a spell's announced mode that pumps the
// team until end of turn, priced by what the pump does now.
//
// Return of the Wildspeaker's second mode ("Non-Human creatures you
// control get +3/+3 until end of turn") declared only the `pump` answer,
// so the cast kept the mana-value proxy, 1.80, on any board: in 24
// curated games it was cast with no creature at all, and in an
// opponent's main phase over one tapped Wurmcoil Engine. finisher.go
// reads a team pump on the card (Overrun), not on a mode.
//
// The mode now declares the pump (Purpose.TeamPump with
// TeamPumpExceptSubtype "Human"), and with Config.PriceModeTeamPumps a
// cast whose announced modes are that pump and nothing else priced is
// worth, in place of the proxy, what an activated team pump is worth
// (team_pump.go): the attack it adds to each creature it reaches that
// can still swing this turn, each block it changes, LethalBonus for the
// kill, CombatGrant while one of them is in combat, and
// Config.HoldTeamPumps' wait for the blocks. With no creature it reaches
// that can attack or block this turn it is worth nothing, and the card
// stays in hand.

// modeTeamPumpCastValue prices a cast of `card` whose announced modes
// declare a team pump. False when the Config, the card or the modes do
// not, which keeps the cast's other prices.
func (p *Policy) modeTeamPumpCastValue(st *state, card *protocol.CardView, cp castParams) (float64, bool) {
	if !p.cfg.PriceModeTeamPumps || card == nil || card.Modes == nil || len(cp.Modes) == 0 {
		return 0, false
	}
	var pv *protocol.PurposeView
	for _, m := range cp.Modes {
		if m < 0 || m >= len(card.Modes.Options) {
			return 0, false
		}
		mp := card.Modes.Options[m].Purpose
		if mp == nil || mp.TeamPump == nil || mp.TeamPumpPerCreature {
			// A mode priced some other way keeps the cast's old price.
			return 0, false
		}
		rest := *mp
		rest.TeamPump, rest.TeamPumpMinPower, rest.TeamPumpSubtype, rest.TeamPumpExceptSubtype = nil, 0, "", ""
		if rest.Priced() {
			return 0, false
		}
		if pv == nil {
			pv = mp
			continue
		}
		// #7786: a second pump mode beside the first (Akroma's Will's
		// two bullets) is one pump, when the switch says so and both
		// reach the same creatures.
		merged, ok := p.combinedModePump(pv, mp)
		if !ok {
			return 0, false
		}
		pv = merged
	}
	if pv == nil {
		return 0, false
	}
	pump := pv.TeamPump
	v, lethal, combat, saved := 0.0, false, false, 0.0
	for _, c := range st.teamPumpReached(pv) {
		gain, kills := p.pumpAttackGain(st, c, pump)
		if kills {
			gain -= p.cfg.LethalBonus
			lethal = true
		}
		v += gain + st.blockGain(c, pump)
		combat = combat || inCombatNow(st, c)
		if p.cfg.CombineModeTeamPumps && len(cp.Modes) > 1 {
			// #7786: the proxy this replaces cast Akroma's Will into a
			// Wrath; its indestructible still saves what the stack would
			// destroy (grant_save.go), whatever the step.
			if sv, ok := p.grantSave(st, c, pump); ok {
				saved += sv
			}
		}
	}
	if saved > 0 {
		return v + saved, true
	}
	reach := func(c *protocol.CardView) bool { return pumpReaches(pv, c) }
	if hv, ok := p.heldTeamPumpReach(st, pump, lethal, reach); ok {
		return hv, true
	}
	if lethal {
		v += p.cfg.LethalBonus
	}
	if combat && v > 0 {
		v += p.cfg.CombatGrant
	}
	return v, true
}

// combinedModePump is a and b, two announced modes' team pumps, as one
// (Config.CombineModeTeamPumps, #7786): power and toughness summed,
// keywords joined. False when the switch is off or the two reach
// different creatures, which keeps the cast's old price.
func (p *Policy) combinedModePump(a, b *protocol.PurposeView) (*protocol.PurposeView, bool) {
	if !p.cfg.CombineModeTeamPumps || a.TeamPumpMinPower != b.TeamPumpMinPower ||
		a.TeamPumpSubtype != b.TeamPumpSubtype || a.TeamPumpExceptSubtype != b.TeamPumpExceptSubtype ||
		a.TeamPump.CantBlock || b.TeamPump.CantBlock || len(a.TeamPump.OneOf) > 0 || len(b.TeamPump.OneOf) > 0 {
		return nil, false
	}
	pump := &protocol.PumpView{
		Power:         a.TeamPump.Power + b.TeamPump.Power,
		Toughness:     a.TeamPump.Toughness + b.TeamPump.Toughness,
		Keywords:      slices.Clone(a.TeamPump.Keywords),
		CantBeBlocked: a.TeamPump.CantBeBlocked || b.TeamPump.CantBeBlocked,
	}
	for _, k := range b.TeamPump.Keywords {
		if !slices.Contains(pump.Keywords, k) {
			pump.Keywords = append(pump.Keywords, k)
		}
	}
	out := *a
	out.TeamPump = pump
	return &out, true
}

// teamPumpReached is teamPumped for a purpose whose pump reaches only
// some of the bot's creatures: at least TeamPumpMinPower, of
// TeamPumpSubtype, or without TeamPumpExceptSubtype.
func (st *state) teamPumpReached(pv *protocol.PurposeView) []*protocol.CardView {
	var out []*protocol.CardView
	for _, c := range st.teamPumped(pv.TeamPump) {
		if !pumpReaches(pv, c) {
			continue
		}
		out = append(out, c)
	}
	return out
}

// pumpReaches reports whether a declared team pump's limits let it reach c.
func pumpReaches(pv *protocol.PurposeView, c *protocol.CardView) bool {
	if pv.TeamPumpMinPower > 0 && c.Power < pv.TeamPumpMinPower {
		return false
	}
	if pv.TeamPumpSubtype != "" && !hasSubtypeWord(c, strings.ToLower(pv.TeamPumpSubtype)) {
		return false
	}
	if pv.TeamPumpExceptSubtype != "" && hasSubtypeWord(c, strings.ToLower(pv.TeamPumpExceptSubtype)) {
		return false
	}
	return true
}

// limitedTeamPump reports whether a declared team pump reaches only some
// of its controller's creatures by subtype. The kill search pumps every
// creature alike, which would price such a pump stronger than printed,
// so it leaves one out.
func limitedTeamPump(pv *protocol.PurposeView) bool {
	return pv.TeamPumpSubtype != "" || pv.TeamPumpExceptSubtype != ""
}
