package heuristic

import (
	"fmt"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_punisher_kill.go — #6922's done-when item 2
// (Config.PunisherKill): the all-in kill is made under an opponent's
// attack-count trigger when it can be.
//
// attackPunisherGate (attack_punisher.go) keeps home the attacker that
// sets off Aurelia, the Law Above's five-attacker trigger when it is
// spare in a kill already made, but sends it when the kill still needs
// it. The push declares its attackers one at a time in its own order,
// and an attacker the seat's blocker meets adds nothing, so every
// attacker ties at the first pick: at a seat on 9 with one 2/2 blocker,
// a 1/1 went first and four 3/3s after it, and the fifth attacker set
// off Aurelia (3 damage to the bot, 3 life and a card to her
// controller) for a kill the four 3/3s made alone.
//
// With the switch on, when the push's pick is an attack at the push
// seat and an opponent's attack-count trigger that costs the bot
// something (giftsValue) is still ahead, the bot looks for the smallest
// set of its undeclared attackers that, with those already at the
// seat, kills it through its best blocks (lethalCombat) and stays under
// the threshold. When the pick is in no such set, the biggest attacker
// of the first set found is sent in its place. A kill that needs the
// threshold, or no kill within it, leaves the pick alone, and the gate
// prices it as before.

// punisherKillCandidates caps the attackers searched: a kill under a
// five-attacker threshold takes at most four, so C(12, 4) sets.
const punisherKillCandidates = 12

// punisherThresholds are the attacker counts above n, up to limit, at
// which an opponent's attack-count trigger fires at a cost to the bot,
// ascending, and the firing cards' names.
func (p *Policy) punisherThresholds(st *state, n, limit int) ([]int, []string) {
	var ts []int
	var names []string
	for t := n + 1; t <= limit; t++ {
		gifts, nm := st.attackPunishGifts(t)
		if len(gifts) > 0 && -p.giftsValue(st, gifts, nil) > 0 {
			ts = append(ts, t)
			for _, x := range nm {
				if !slices.Contains(names, x) {
					names = append(names, x)
				}
			}
		}
	}
	return ts, names
}

// punisherKillPick returns the attack that makes d's push kill under an
// opponent's attack-count threshold, and true, when d's attacker is not
// part of any such kill and another attacker is.
func (p *Policy) punisherKillPick(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.PunisherKill || !p.cfg.AttackPunishers || d.Index < 0 || d.Index >= len(moves) ||
		!plainAttack(moves[d.Index]) || !strings.HasPrefix(d.Reason, "attack: all-in for the kill") {
		return d, false
	}
	ap := decode[attackParams](moves[d.Index].Params)
	def := st.evals[ap.Target]
	if def == nil || def.CantLoseLife || def.Life <= 0 || st.bf[ap.Attacker] == nil {
		return d, false
	}
	moveOf, cands := punisherCands(st, moves, ap.Target)
	n := st.myAttackers()
	ts, names := p.punisherThresholds(st, n, n+len(cands))
	if len(ts) == 0 {
		return d, false
	}
	if len(cands) > punisherKillCandidates {
		slices.SortStableFunc(cands, func(a, b *protocol.CardView) int { return combatPower(b) - combatPower(a) })
		cands = cands[:punisherKillCandidates]
	}
	first, k := firstPunisherKill(st, def, cands, ts[len(ts)-1]-n)
	if first == nil {
		return d, false
	}
	kills := punisherKills(st, def, cands)
	// Any kill that crosses no more thresholds than that one is as good.
	t := 0
	for _, x := range ts {
		if x > n+k {
			t = x
			break
		}
	}
	for size := k; size < t-n && size <= len(cands); size++ {
		mine := false
		combos(len(cands), size, func(idx []int) bool {
			if slices.ContainsFunc(idx, func(j int) bool { return cands[j].InstanceID == ap.Attacker }) && kills(idx) {
				mine = true
				return false
			}
			return true
		})
		if mine {
			return d, false
		}
	}
	pick := cands[first[0]]
	for _, j := range first[1:] {
		if combatPower(cands[j]) > combatPower(pick) {
			pick = cands[j]
		}
	}
	if pick.InstanceID == ap.Attacker {
		return d, false
	}
	return aiseat.Decision{
		Index:  moveOf[pick.InstanceID],
		Reason: fmt.Sprintf("attack: all-in for the kill with %d attacker(s), under %v's %s", n+k, names, ordinal(t)),
	}, true
}

// punisherCands is the bot's undeclared attackers that may attack seat
// target, in move order, and the move that sends each.
func punisherCands(st *state, moves []legal.Move, target string) (map[string]int, []*protocol.CardView) {
	moveOf := map[string]int{}
	var cands []*protocol.CardView
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		a := decode[attackParams](moves[i].Params)
		if a.Target != target {
			continue
		}
		if _, ok := moveOf[a.Attacker]; ok {
			continue
		}
		if c := st.bf[a.Attacker]; c != nil {
			moveOf[a.Attacker] = i
			cands = append(cands, c)
		}
	}
	return moveOf, cands
}

// punisherKills reports whether the attackers at index idx of cands,
// with those already at def, kill it through its best blocks.
func punisherKills(st *state, def *SeatEval, cands []*protocol.CardView) func(idx []int) bool {
	committed := committedAttackers(st, def)
	blockers := defenderBlockers(st, def.ID)
	return func(idx []int) bool {
		all := committed[:len(committed):len(committed)]
		for _, j := range idx {
			all = append(all, cands[j])
		}
		return lethalCombat(st, def.ID, all, blockers) >= def.Life
	}
}

// firstPunisherKill is the first of the fewest of cands that kill def
// (punisherKills), fewer than below of them, and how many that is. Nil
// when there is none. cands is searched as given: callers cap it.
func firstPunisherKill(st *state, def *SeatEval, cands []*protocol.CardView, below int) ([]int, int) {
	kills := punisherKills(st, def, cands)
	for k := 1; k < below && k <= len(cands); k++ {
		var first []int
		combos(len(cands), k, func(idx []int) bool {
			if kills(idx) {
				first = slices.Clone(idx)
				return false
			}
			return true
		})
		if first != nil {
			return first, k
		}
	}
	return nil, 0
}

// combos calls f with each k-subset of 0..n-1 in lexicographic order,
// until f returns false.
func combos(n, k int, f func([]int) bool) {
	idx := make([]int, k)
	for i := range idx {
		idx[i] = i
	}
	for {
		if !f(idx) {
			return
		}
		i := k - 1
		for i >= 0 && idx[i] == n-k+i {
			i--
		}
		if i < 0 {
			return
		}
		idx[i]++
		for j := i + 1; j < k; j++ {
			idx[j] = idx[j-1] + 1
		}
	}
}
