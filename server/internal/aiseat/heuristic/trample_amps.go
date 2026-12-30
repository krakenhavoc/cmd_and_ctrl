package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trample_amps.go is Config.TrampleAssignsBeforeAmps (#10229): a blocked
// trampler's overflow under its controller's damage amplifiers.
//
// Seed 35810309, turn 30 (round 8), otc table (bot358's attack audit):
// heuristic3 had cast Angrath's Marauders and sent six tramplers at
// heuristic2 on 17, "all-in for the kill". heuristic2 blocked Gonti,
// Canny Acquisitor (5/5) with Rumbleweed (8/8) and Void Attendant with a
// Beast, and went to 3. The kill check had amplified Gonti to 10 before
// trampleBound read it, so 10 less Rumbleweed's 8 went over: 2, and the
// Beast's block 1 more, exactly 17. The engine assigns lethal damage out
// of the trampler's own power, before anything changes what is dealt
// (the reading toughAbsorb cites), so Gonti assigned all 5 to the 8/8,
// the Marauders doubled it to 10 there, and nothing trampled over.
//
// So each blocker's absorb is counted in the trampler's own power, and
// only the overflow is amplified: with p its power and a the absorb,
// the blocker stops amp(p) − amp(p − a) of what amp(p) would have
// dealt, and all of it when a ≥ p. A pure multiplier m makes that m·a.
// Off, the amplified power less the absorb goes over, as before.

// trampleAmpScale is the scale trampleBoundTeam applies to a trampler's
// absorb, for attackers before ampAttackers amplifies them (extra as it
// is given there): nil with the switch off, or when no trampler's power
// changes.
func trampleAmpScale(st *state, attackers []*protocol.CardView, extra []*protocol.DamageBonusView) func(t *protocol.CardView, absorb int) int {
	if st == nil || !st.trampleAmpAbsorb || !st.damageAmps || len(attackers) == 0 {
		return nil
	}
	type raw struct {
		c    *protocol.CardView
		amps []*protocol.DamageBonusView
	}
	var byID map[string]raw
	byCtrl := map[string][]*protocol.DamageBonusView{}
	for _, a := range attackers {
		if !hasKeyword(a, "trample") || hasKeyword(a, "double strike") || a.Power <= 0 {
			continue
		}
		amps, ok := byCtrl[a.Controller]
		if !ok {
			// ampAttackers' choice of amplifiers, as it makes it.
			amps = st.ampsOf(a.Controller)
			if a.Controller == st.me && len(extra) > 0 {
				amps = append(slices.Clip(amps), extra...)
			}
			amps = damageOnlyAmps(amps)
			byCtrl[a.Controller] = amps
		}
		if len(amps) == 0 || st.ampDamageOf(a, a.Power, amps) == a.Power {
			continue
		}
		if byID == nil {
			byID = map[string]raw{}
		}
		byID[a.InstanceID] = raw{a, amps}
	}
	if byID == nil {
		return nil
	}
	return func(t *protocol.CardView, absorb int) int {
		r, ok := byID[t.InstanceID]
		if !ok {
			return absorb
		}
		p := r.c.Power
		if absorb >= p {
			return t.Power
		}
		return t.Power - st.ampDamageOf(r.c, p-absorb, r.amps)
	}
}
