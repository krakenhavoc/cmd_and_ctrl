package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// gang_without_survivor.go is Config.GangWithoutSurvivor (#9786): the
// wide swing's model of the defender (wideGangs, attack_wide_gang.go)
// sees a gang in which every blocker dies to the attacker alone.
//
// anchoredGang (race_gang.go) builds its gang round a blocker that lives through the
// attacker's damage, and two blockers that each die to it were never
// looked for. An attacker deals its damage once (CR 510.1), so a 2/4
// blocked by three 2/2 tokens kills one of them and takes 4. In seed
// 14310102 (data143, turn 5) Aminatou, Veil Piercer, the bot's
// commander, joined a flier's attack as "a swing of 2 at a seat with
// fewer blockers, 6 through" into four untapped 2/2 Squirrels, and died
// to the triple block. Nine commanders in 64 games died or were blocked
// by gangs this way after joining a swing (#9786).
//
// With the switch on, when no single blocker kills the attacker, the
// cheapest group of two or more that does (gangJoinUnder from nothing,
// as the single attacker's price reads it, combat.go) is a candidate
// too, and anchoredGang keeps whichever gang costs the defender less.
// Only the wide swing asks for it. In the race's model (gangTheBest)
// the same gang sent a whole board of Soldiers past their blockers
// (TestRaceLeavesTheSoldiersTheirBlockersEatHome) and missed two more
// suite positions, so the race keeps its anchored gangs.

// gangWithoutSurvivor is the cheapest gang of two or more of could that
// kills a for less than worth with no blocker living through a's damage
// alone, by index into blockers, and what it costs the defender. Nil
// when no single blocker kills a, or when there is no such gang.
func (st *state) gangWithoutSurvivor(a *protocol.CardView, blockers []*protocol.CardView, could []int, worth float64) ([]int, float64) {
	cands := make([]*protocol.CardView, 0, len(could))
	for _, bi := range could {
		if gangKills(a, []*protocol.CardView{blockers[bi]}) {
			// One blocker alone is the one-to-one matching's.
			return nil, 0
		}
		cands = append(cands, blockers[bi])
	}
	join, ok := st.gangJoinUnder(a, nil, cands, worth)
	if !ok || len(join) < 2 {
		return nil, 0
	}
	gang := make([]int, len(join))
	have := make([]*protocol.CardView, len(join))
	for i, j := range join {
		gang[i], have[i] = could[j], cands[j]
	}
	return gang, st.lossValue(a, have)
}
