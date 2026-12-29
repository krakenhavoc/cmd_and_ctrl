package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// race_gang.go is Config.RaceFindsGangKill (#7545): the race's model of
// the defender sees a gang block that kills the attacker worth the most.
//
// blockToSurvive (race.go) matches the blockers that live through a
// block first, for the most damage stopped, and then joins spare ones to
// a block already made. Satya, Aetherflux Genius (3/5, the bot's
// commander) attacked beside others into a Tarmogoyf (4/5) and a 1/1
// Human. The model put the Tarmogoyf on another attacker, where it also
// lives, left Satya unblocked, and found no gang: the Human kills nothing
// alone. The attrition line read "0 of mine", and decideBlock put both on
// Satya.
//
// With the switch on, the attackers the model leaves alive are tried from
// the one worth most down (attackerWorth, the commander's tax included).
// For each, a blocker that lives through blocking it goes on it first, and
// the cheapest group of the others joins until it dies (gangJoin), for
// less than it is worth. The rest of the model then answers the rest of
// the swing. The first such answer the defender is better off with
// (defenceValue) is kept: at most one gang is found this way, since every
// swing the search tries pays for this look.
//
// The gang always has a blocker that lives through its block alone. Those
// are the ones the matching spends elsewhere; two that each die to the
// attacker are not looked for here. The wide swing's caller asks for them
// with dying (Config.GangWithoutSurvivor, gang_without_survivor.go).

// gangTheBest is d, or a better answer built round one gang block.
func (p *Policy) gangTheBest(st *state, def *SeatEval, swing, blockers []*protocol.CardView, d defence) defence {
	if d.guessed || len(blockers) == 0 {
		// A guess already counts every attacker dead.
		return d
	}
	now, priced := 0.0, false
	for _, ai := range st.byWorth(swing) {
		a := swing[ai]
		if d.blockedMine[a.InstanceID] && !d.survives(st, def.ID, a) {
			continue
		}
		gang := p.anchoredGang(st, def, a, blockers, p.cfg.RaceMenaceGangJoins, false)
		if gang == nil {
			continue
		}
		g := p.blockWith(st, def, swing, blockers, ai, gang)
		if g.guessed || (g.through >= def.Life && d.through < def.Life) {
			continue
		}
		if !priced {
			now, priced = p.defenceValue(st, def, swing, d), true
		}
		if p.defenceValue(st, def, swing, g) > now {
			g.turned, g.ganged = true, true
			return g
		}
	}
	return d
}

// anchoredSkipsRepeats is off only in the test that checks the skip
// changes no gang (#10073).
var anchoredSkipsRepeats = true

// anchoredGang is the cheapest group of blockers, by index, that kills a
// for less than it is worth with one of them living through a's damage
// alone, or with dying, also one in which none does
// (gang_without_survivor.go). Nil when there is none.
func (p *Policy) anchoredGang(st *state, def *SeatEval, a *protocol.CardView, blockers []*protocol.CardView, menaceJoins, dying bool) []int {
	var could []int
	for bi, b := range blockers {
		if couldBlock(st, def.ID, a, b) {
			could = append(could, bi)
		}
	}
	menace := hasKeyword(a, "menace") // CR 702.111b
	worth := st.attackerWorth(a)
	var best []int
	bestCost := 0.0
	for k, bi := range could {
		b := blockers[bi]
		if anchoredSkipsRepeats && k > 0 && sameBlocker(b, blockers[could[k-1]]) {
			// #10073: the one before it is the same blocker, so the
			// others line up the same and this one prices its gang the
			// same: no lower cost, no fewer blockers, never kept over it.
			continue
		}
		if blockerDies(a, b) {
			continue
		}
		have := []*protocol.CardView{b}
		gang := []int{bi}
		if !gangKills(a, have) {
			var cands []*protocol.CardView
			var at []int
			for _, ci := range could {
				if ci != bi {
					cands, at = append(cands, blockers[ci]), append(at, ci)
				}
			}
			join, ok := st.gangJoinUnder(a, have, cands, worth)
			if !ok {
				continue
			}
			for _, j := range join {
				gang, have = append(gang, at[j]), append(have, cands[j])
			}
		}
		if menace && len(gang) < 2 && menaceJoins {
			// #8490: one blocker kills it, but menace needs a second
			// (CR 702.111b): the one that costs least joins.
			if j := st.menaceJoin(a, have, blockers, could, bi); j >= 0 {
				gang, have = append(gang, j), append(have, blockers[j])
			}
		}
		if menace && len(gang) < 2 {
			continue
		}
		if cost := st.lossValue(a, have); best == nil || cost < bestCost || (cost == bestCost && len(gang) < len(best)) {
			best, bestCost = gang, cost
		}
	}
	// GangWithoutSurvivor (gang_without_survivor.go): a gang every
	// member of which dies to a alone.
	if dying {
		if gang, cost := st.gangWithoutSurvivor(a, blockers, could, worth); gang != nil && (best == nil || cost < bestCost) {
			best, bestCost = gang, cost
		}
	}
	// RaceFirstStrikeGang (race_first_strike_gang.go): first strikers
	// that kill a before it deals damage, though none lives alone.
	if p.cfg.RaceFirstStrikeGang {
		if gang := p.firstStrikeGang(st, a, blockers, could, menace); gang != nil {
			have := make([]*protocol.CardView, len(gang))
			for i, bi := range gang {
				have[i] = blockers[bi]
			}
			if cost := st.lossValue(a, have); best == nil || cost < bestCost {
				best = gang
			}
		}
	}
	return best
}

// defenceValue is what answer d is worth to the defender, on the scale
// decideBlock prices blocks: the attackers it kills, less the blockers it
// loses, less the life the damage left costs.
func (p *Policy) defenceValue(st *state, def *SeatEval, swing []*protocol.CardView, d defence) float64 {
	v := -st.w.LifeCostValue(def.Life, d.through)
	for _, a := range swing {
		if d.blockedMine[a.InstanceID] && !d.survives(st, def.ID, a) {
			v += st.attackerWorth(a)
		}
		for _, b := range d.blockedBy[a.InstanceID] {
			if d.deadDef[b.InstanceID] {
				v -= p.tradeBlockCost(st, def, b)
			}
		}
	}
	return v
}

// menaceJoin is the blocker out of could, other than bi, whose joining
// the block on menace attacker a costs the defender least (lossValue),
// or -1 when there is none (#8490, Config.MenaceGangJoins).
func (st *state) menaceJoin(a *protocol.CardView, have, blockers []*protocol.CardView, could []int, bi int) int {
	best, bestCost := -1, 0.0
	for _, ci := range could {
		if ci == bi {
			continue
		}
		cost := st.lossValue(a, append(slices.Clone(have), blockers[ci]))
		if best < 0 || cost < bestCost {
			best, bestCost = ci, cost
		}
	}
	return best
}
