package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// emperor.go — the bot at an Emperor table (ADR 0250, #8523,
// Config.EmperorAware).
//
// CR 809.5a–b: a team wins if its emperor wins and loses if its emperor
// loses. A general is the emperor's guard: losing one is a setback,
// losing the emperor is the game. So:
//
//   - every emperor's strength counts EmperorWeight times in ScoreEval,
//     the bot's own team's emperor on the bot's side and the other team's
//     against it, so a trade that hurts the opposing emperor (or spares
//     the bot's) is worth more than the same trade on a general; and the
//     opposing emperor ranks first in the threat model.
//   - CR 809.3c lets a player attack only an opponent next to them, and
//     an emperor starts between its two generals, so it can't attack at
//     all. CR 804.2 gives every creature "{T}: Target teammate gains
//     control of this creature. Activate only as a sorcery." The emperor
//     hands its creatures to a general who has an opponent beside them;
//     nobody else deploys, and the bot never deploys otherwise (a creature
//     passed back and forth is a tapped creature twice).
//   - an emperor never concedes while a teammate is still in the game,
//     since its loss is its team's (CR 809.5b); and a seat is judged
//     hopeless only if an opponent seated next to it has creatures, the
//     only one that can attack it (CR 809.3c, concede.go).
//
// The team predicate itself is teams.go's (PlayerView.Team). Everything
// here reads protocol.GameView; nothing imports internal/game (AGENTS.md
// §5).

// EmperorWeight is how much more an emperor's strength counts than a
// general's (CR 809.5a–b: the team's fate is its emperor's).
const EmperorWeight = 2.0

// deployRefPrefix is the deploy ability's row ref: the bundle game
// files as game.DeployCreaturesGrantKey ("rules/deploy-creatures"),
// spelled as a granted-ability ref (ADR 0093 Decision 5).
const deployRefPrefix = "grant:rules/deploy-creatures:"

// deployParams is the part of an activate move the deploy filter reads.
type deployParams struct {
	SourceCardID string      `json:"source_card_id"`
	Ref          string      `json:"ref"`
	Targets      []targetRef `json:"targets"`
}

// isDeployMove reports whether m activates a creature's CR 804.2 deploy
// ability.
func isDeployMove(m legal.Move) bool {
	if m.Kind != legal.KindActivate {
		return false
	}
	return strings.HasPrefix(decode[deployParams](m.Params).Ref, deployRefPrefix)
}

// emperorTable reports whether the view is an Emperor table: some seat
// has a limited range of influence.
func emperorTable(v *protocol.GameView) bool {
	for i := range v.Seats {
		if v.Seats[i].RangeOfInfluence > 0 {
			return true
		}
	}
	return false
}

// hasAdjacentOpponent reports whether seat i has an opponent seated
// immediately next to it among the players still in the game: the one
// CR 809.3c lets it attack.
func hasAdjacentOpponent(v *protocol.GameView, i int) bool {
	var ring []int
	for k := range v.Seats {
		if !v.Seats[k].Eliminated {
			ring = append(ring, k)
		}
	}
	at := -1
	for k, s := range ring {
		if s == i {
			at = k
		}
	}
	if at < 0 || len(ring) < 2 {
		return false
	}
	me := v.Seats[i].Team
	for _, d := range []int{-1, 1} {
		n := ring[(at+d+len(ring))%len(ring)]
		if t := v.Seats[n].Team; n != i && (me == 0 || t != me) {
			return true
		}
	}
	return false
}

// deployMove is the deploy the bot makes now, or -1: the strongest
// creature of a bot that has no opponent beside it, to a teammate who
// has one (the emperor arming a general). It reads the moves the engine
// offers, so timing (sorcery speed), the {T} cost and the target's range
// are already the engine's. byNeed (Config.EmperorDeployByNeed,
// emperor_flank.go) sends that creature to the general who needs it most;
// without it the first general the moves list gets it. lasting
// (Config.EmperorDeployLasting, emperor_deploy_lasting.go) leaves a
// creature for this turn only at home, an engine of its controller's
// own spells (#10395, emperor_deploy_engine.go), and a creature that
// taps for mana (#10438, emperor_deploy_mana.go).
func deployMove(in aiseat.Input, byNeed, lasting bool) int {
	v := &in.View
	me := in.Seat.String()
	mi := -1
	for i := range v.Seats {
		if v.Seats[i].ID == me {
			mi = i
		}
	}
	if mi < 0 || hasAdjacentOpponent(v, mi) {
		return -1
	}
	front := map[string]bool{}
	for i := range v.Seats {
		s := &v.Seats[i]
		if s.ID != me && s.Team != 0 && s.Team == v.Seats[mi].Team && !s.Eliminated && hasAdjacentOpponent(v, i) {
			front[s.ID] = true
		}
	}
	if len(front) == 0 {
		return -1
	}
	power := map[string]int{}
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if lasting && c.CreatureThisTurnOnly {
			continue
		}
		// #10395 (emperor_deploy_engine.go): nor an engine of its
		// controller's own spells.
		if lasting && castEngine(c) {
			continue
		}
		// #10438 (emperor_deploy_mana.go): nor a creature that taps for
		// the emperor's mana.
		if lasting && tapsForMana(c) {
			continue
		}
		power[c.InstanceID] = c.Power
	}
	best, bestPower := -1, 0
	for i := range in.Moves {
		if !isDeployMove(in.Moves[i]) {
			continue
		}
		p := decode[deployParams](in.Moves[i].Params)
		if len(p.Targets) != 1 || !front[p.Targets[0].ID] {
			continue
		}
		// A creature with no power is no use at the front; it stays home.
		if pw := power[p.SourceCardID]; pw > bestPower {
			best, bestPower = i, pw
		}
	}
	if best >= 0 && byNeed {
		best = neediestFlank(in, best)
	}
	return best
}

// withoutDeployMoves is in without its deploy moves, and the map from
// the kept moves' indices back to in.Moves' (nil when none was dropped).
func withoutDeployMoves(in aiseat.Input) (aiseat.Input, []int) {
	kept := make([]legal.Move, 0, len(in.Moves))
	idx := make([]int, 0, len(in.Moves))
	for i := range in.Moves {
		if isDeployMove(in.Moves[i]) {
			continue
		}
		kept = append(kept, in.Moves[i])
		idx = append(idx, i)
	}
	if len(kept) == len(in.Moves) || len(kept) == 0 {
		return in, nil
	}
	in.Moves = kept
	return in, idx
}

// withEmperors is evals with each emperor's entry copied and marked
// Emperor, so ScoreEval and Threat weigh it (the map and the other
// entries are shared with the caller's).
func withEmperors(evals map[string]*SeatEval, v *protocol.GameView) map[string]*SeatEval {
	emperors := map[string]bool{}
	for i := range v.Seats {
		if v.Seats[i].Emperor {
			emperors[v.Seats[i].ID] = true
		}
	}
	if len(emperors) == 0 {
		return evals
	}
	out := make(map[string]*SeatEval, len(evals))
	for id, e := range evals {
		if e != nil && emperors[id] {
			cp := *e
			cp.Emperor = true
			e = &cp
		}
		out[id] = e
	}
	return out
}

// emperorScale is how much e's strength and threat count: EmperorWeight
// for an emperor, its Star weight at a Star table (star.go), 1
// otherwise.
func emperorScale(e *SeatEval) float64 {
	if e != nil && e.Emperor {
		return EmperorWeight
	}
	if e != nil && e.StarWeight > 0 {
		return e.StarWeight
	}
	return 1
}

// seatIndex is the index in v.Seats of the player with this ID, or -1.
func seatIndex(v *protocol.GameView, id string) int {
	for i := range v.Seats {
		if v.Seats[i].ID == id {
			return i
		}
	}
	return -1
}

// seatedNextTo reports whether player b sits immediately next to player
// a among the players still in the game (CR 809.3c's neighbour).
func seatedNextTo(v *protocol.GameView, a, b string) bool {
	var ring []int
	for k := range v.Seats {
		if !v.Seats[k].Eliminated {
			ring = append(ring, k)
		}
	}
	ai, bi := seatIndex(v, a), seatIndex(v, b)
	if ai < 0 || bi < 0 || ai == bi {
		return false
	}
	for k, s := range ring {
		if s != ai {
			continue
		}
		n := len(ring)
		return ring[(k+1)%n] == bi || ring[(k+n-1)%n] == bi
	}
	return false
}

// emperorConcedeTakesTeam reports whether the bot `me` is an emperor
// with a teammate still in the game: its concession is its team's loss
// (CR 809.5b), which takes that teammate's game away too.
func emperorConcedeTakesTeam(v *protocol.GameView, me string) bool {
	mi := seatIndex(v, me)
	if mi < 0 || !v.Seats[mi].Emperor || v.Seats[mi].Team == 0 {
		return false
	}
	for i := range v.Seats {
		s := &v.Seats[i]
		if i != mi && s.Team == v.Seats[mi].Team && !s.Eliminated {
			return true
		}
	}
	return false
}
