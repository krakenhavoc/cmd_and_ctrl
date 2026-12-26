package heuristic

import (
	"fmt"
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lethal_assign.go is Config.AssignSeparateKills (#3615 judged99): when
// the attackers no blocker can stop kill two or more seats this turn,
// they are declared as the assignment that kills the most seats.
//
// decideAttack prices one attacker at a time, and every attack that
// kills its seat on its own earns LethalBonus, so the first window sends
// whichever pair prices best. In judged99's seed 9990105, round 7, the
// bot had three Vampire Demons, 29, 28 and 25 power, with flying, and
// three opponents on 20, 27 and 29 with no untapped creature. Its first
// attacker was the 29 at the seat on 27 ("lethal, unblockable"), after
// which nothing it had left could kill the seat on 29, and the last
// Demon joined the seat on 20 as margin. 29 at the seat on 29, 28 at 27
// and 25 at 20 wins the game in that combat.
//
// assignedKill looks only at attacks nothing can block: an attacker none
// of the seat's untapped creatures could block (couldBlock, and menace
// against a lone blocker). Their damage adds up, so a seat dies when what
// is sent at it, plus what the attackers already declared put through
// (committedPower), reaches its life. It searches every assignment of
// those attackers, biggest first, keeps the one with the most kills, and
// on a tie the one that uses the fewest attackers and then the least
// power, which leaves the most at home. With two or more kills it sends
// the biggest attacker the assignment puts at the seat with the most
// life left, the hardest kill. Each later window searches again from
// what is declared; once at most one kill is left, the ordinary push
// (lethal_push.go) finishes it.
//
// Off (the baseline and `heuristic-without:AssignSeparateKills`) every
// attacker is priced alone, as before.

// assignSearchLimit caps the assignments assignedKill visits, so a wide
// board stays cheap. A search cut short keeps the best found so far.
const assignSearchLimit = 20000

// assignedKill returns the next attack of the assignment above, false
// when the switch is off or the assignment kills fewer than two seats.
func (p *Policy) assignedKill(st *state, moves []legal.Move, secured map[string]bool) (aiseat.Decision, bool) {
	if !p.cfg.AssignSeparateKills {
		return aiseat.Decision{}, false
	}
	type seat struct {
		id   string
		need int
	}
	var seats []seat
	for _, o := range st.opps {
		if o.Eliminated || o.Life <= 0 || o.CantLoseLife || o.NoDamage || secured[o.ID] || committedKill(st, o) {
			continue
		}
		seats = append(seats, seat{o.ID, o.Life - committedPower(st, o)})
	}
	if len(seats) < 2 {
		return aiseat.Decision{}, false
	}
	// dmg[a][s] is attacker a's damage at seat s where nothing there can
	// block it, and move[a][s] the move that sends it.
	type attacker struct {
		card *protocol.CardView
		dmg  []int
		move []int
		top  int
	}
	var atks []*attacker
	byID := map[string]*attacker{}
	for i := range moves {
		if !plainAttack(moves[i]) || attackTaxValue(moves[i]) > 0 {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		c := st.bf[ap.Attacker]
		if c == nil || combatPower(c) <= 0 {
			continue
		}
		s := -1
		for j := range seats {
			if seats[j].id == ap.Target {
				s = j
			}
		}
		if s < 0 {
			continue
		}
		a := byID[ap.Attacker]
		if a == nil {
			a = &attacker{card: c, dmg: make([]int, len(seats)), move: make([]int, len(seats))}
			for j := range a.move {
				a.move[j] = -1
			}
			byID[ap.Attacker] = a
			atks = append(atks, a)
		}
		var blockers []*protocol.CardView
		for _, b := range defenderBlockers(st, ap.Target) {
			if couldBlock(st, ap.Target, c, b) {
				blockers = append(blockers, b)
			}
		}
		if len(p.blockersForMenace(c, blockers)) > 0 {
			continue
		}
		if d := lethalCombat(st, ap.Target, []*protocol.CardView{c}, nil); d > 0 {
			a.dmg[s], a.move[s] = d, i
			a.top = max(a.top, d)
		}
	}
	sort.SliceStable(atks, func(i, j int) bool { return atks[i].top > atks[j].top })
	for len(atks) > 0 && atks[len(atks)-1].top == 0 {
		atks = atks[:len(atks)-1]
	}
	if len(atks) == 0 {
		return aiseat.Decision{}, false
	}

	// Depth-first over each attacker's seat (or home), biggest first.
	left := make([]int, len(seats))
	for j := range seats {
		left[j] = seats[j].need
	}
	cur := make([]int, len(atks))
	best := make([]int, len(atks))
	bestKills, bestUsed, bestPower := -1, 0, 0
	visits := 0
	var walk func(k, used, power int)
	walk = func(k, used, power int) {
		visits++
		if k == len(atks) {
			kills := 0
			for j := range left {
				if left[j] <= 0 {
					kills++
				}
			}
			if kills > bestKills || kills == bestKills && (used < bestUsed || used == bestUsed && power < bestPower) {
				bestKills, bestUsed, bestPower = kills, used, power
				copy(best, cur)
			}
			return
		}
		if visits > assignSearchLimit {
			return
		}
		for j := range seats {
			if atks[k].dmg[j] == 0 || left[j] <= 0 {
				continue
			}
			cur[k] = j
			left[j] -= atks[k].dmg[j]
			walk(k+1, used+1, power+atks[k].dmg[j])
			left[j] += atks[k].dmg[j]
		}
		cur[k] = -1
		walk(k+1, used, power)
	}
	walk(0, 0, 0)
	if bestKills < 2 {
		return aiseat.Decision{}, false
	}
	// The hardest kill first, its biggest attacker (atks is by size).
	sent := make([]int, len(seats))
	for k, j := range best {
		if j >= 0 {
			sent[j] += atks[k].dmg[j]
		}
	}
	pick, at := -1, -1
	for k, j := range best {
		if j < 0 || sent[j] < seats[j].need {
			continue
		}
		if at < 0 || seats[j].need > seats[at].need {
			pick, at = k, j
		}
	}
	if pick < 0 {
		return aiseat.Decision{}, false
	}
	return aiseat.Decision{
		Index:  atks[pick].move[at],
		Reason: fmt.Sprintf("attack: one of %d kills this swing, each past every blocker", bestKills),
	}, true
}
