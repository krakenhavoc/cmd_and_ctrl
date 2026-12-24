package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_first_strike_gang.go is Config.RaceFirstStrikeGang (#3615 bot62):
// the race's model of the defender sees first strikers that destroy an
// attacker together before it deals any damage.
//
// RaceFindsGangKill (race_gang.go, #7545) builds each gang round a blocker
// that lives through blocking the attacker alone, and says so: two that
// each die to it are not looked for. First strikers are the case where
// that misses a free kill. Each of them dies to the attacker alone, but
// together their first-strike damage destroys it before it deals any (CR
// 510.4), so none of them dies. In seed 6262400, turn 21, the bot (mono-
// green-stompy) raced boros-voltron on 29 with "28 now + 8 next turn".
// The model left Annoyed Altisaur (6/5, trample) unblocked. Knight of the
// White Orchid (2/2) and Thalia, Heretic Cathar (3/2), both first strikers,
// double-blocked it and killed it for nothing.
//
// With the switch on, anchoredGang also tries the cheapest first strikers
// able to block the attacker, cheapest first, until together they destroy
// it first (diesFirst). The gang competes with the anchored ones on
// lossValue, which reads the first-strike kill (assignable), and
// gangTheBest keeps it only when the defender is better off with it.

// firstStrikeGang is the cheapest first strikers, by index into blockers,
// that destroy a before it deals damage, out of could (the blockers that
// may block it). Nil when a strikes first itself, or they can't.
func (p *Policy) firstStrikeGang(st *state, a *protocol.CardView, blockers []*protocol.CardView, could []int, menace bool) []int {
	if firstStrikes(a) {
		return nil
	}
	var fs []int
	for _, bi := range could {
		if firstStrikes(blockers[bi]) {
			fs = append(fs, bi)
		}
	}
	if len(fs) < 2 {
		// One that kills it alone also lives alone: anchoredGang has it.
		return nil
	}
	slices.SortStableFunc(fs, func(x, y int) int {
		vx, vy := st.w.CombatValue(blockers[x]), st.w.CombatValue(blockers[y])
		switch {
		case vx < vy:
			return -1
		case vx > vy:
			return 1
		}
		return 0
	})
	var gang []int
	var have []*protocol.CardView
	for _, bi := range fs {
		gang, have = append(gang, bi), append(have, blockers[bi])
		if diesFirst(a, have) {
			if menace && len(gang) < 2 {
				continue
			}
			return gang
		}
	}
	return nil
}
