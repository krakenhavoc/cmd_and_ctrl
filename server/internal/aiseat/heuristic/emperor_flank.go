package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// emperor_flank.go — which general an emperor arms (CR 804.2, 809.3c;
// Config.EmperorDeployByNeed, judged122, #9792).
//
// An emperor sits between its two generals, and each general has one
// opponent beside it. deployMove picks the creature to send; it used to
// send it to whichever general the moves listed first, so one general
// got every creature and the other none. In judged122's 18 Emperor games
// the 220 deploys all went to seats 0 and 3, and the unarmed general was
// the first player out in 12 of them (the armed one in 3), leaving its
// emperor beside the opponent that killed it. Now the creature goes to the general whose opponents
// beside it bring the most power against its own board, the lower life
// on a tie, and the first listed after that.

// flankNeed is how badly the general at seat gi needs another creature:
// the power of the creatures its opponents seated beside it control,
// less the power of its own.
func flankNeed(v *protocol.GameView, gi int, power map[string]int) int {
	need := -power[v.Seats[gi].ID]
	for i := range v.Seats {
		s := &v.Seats[i]
		if i == gi || s.Eliminated || s.Team == v.Seats[gi].Team || !seatedNextTo(v, v.Seats[gi].ID, s.ID) {
			continue
		}
		need += power[s.ID]
	}
	return need
}

// neediestFlank is the deploy move of the same creature as in.Moves[best]
// whose target general needs it most (flankNeed, then the lower life),
// or best itself when no other general is offered.
func neediestFlank(in aiseat.Input, best int) int {
	v := &in.View
	src := decode[deployParams](in.Moves[best].Params).SourceCardID
	power := map[string]int{}
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if isCreature(c) && c.Power > 0 {
			power[c.Controller] += c.Power
		}
	}
	pick, pickNeed, pickLife := best, 0, 0
	first := true
	for i := range in.Moves {
		if !isDeployMove(in.Moves[i]) {
			continue
		}
		p := decode[deployParams](in.Moves[i].Params)
		if p.SourceCardID != src || len(p.Targets) != 1 {
			continue
		}
		gi := seatIndex(v, p.Targets[0].ID)
		if gi < 0 || v.Seats[gi].Eliminated || !hasAdjacentOpponent(v, gi) {
			continue
		}
		need, life := flankNeed(v, gi, power), v.Seats[gi].Life
		if first || need > pickNeed || (need == pickNeed && life < pickLife) {
			pick, pickNeed, pickLife, first = i, need, life, false
		}
	}
	return pick
}
