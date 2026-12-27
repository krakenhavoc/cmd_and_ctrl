package heuristic

import (
	"fmt"
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_walker_gang.go — Config.AttackWalkerGangs (#7332): attackers at
// one opposing planeswalker, priced together against the blockers its
// controller has.
//
// walkerAttackValue prices an attack at a planeswalker one attacker at a
// time: the loyalty it removes, less the defender's best block. One
// blocker then turns every attacker away, because a block keeps all of
// that attacker's loyalty. judged32 (seed 610200, round 6) had a token
// and Smirking Spelljacker go at a player with untapped blockers while
// Elspeth, Storm Slayer sat on 3 loyalty behind one Atraxa: Atraxa
// blocks one of two attackers, and the other kills Elspeth. judged34
// (seed 841204, round 5) left Kaito on 2 the same way.
//
// The defender can block as many attackers at the walker as it has
// creatures to spare (blockers less the bot's attackers already declared
// at it elsewhere), and it blocks the ones that hit hardest. So the
// attack kills the walker when the power left over after those blocks
// reaches its loyalty. With the switch:
//
//   - an attacker that completes such a kill with the attackers already
//     declared at the walker, or starts one that enough other creatures
//     offered an attack at the walker can finish, is priced at its even
//     share of the gang: the kill, less what the defender's blocks gain
//     it beyond the loyalty (the attacker each block kills, less the
//     blocker it loses);
//   - power already sent at the walker counts against its loyalty only
//     past the attackers the defender can block, so a second attacker
//     does not read the walker as already dead;
//   - and such a gang is sent before an attrition plan, which prices
//     only seats and would otherwise send the whole attack at a player
//     (judged32's window chose a three-exchange race at heuristic2), as
//     is the attacker that finishes a gang already started. A race that
//     wins inside two turns still comes first, and a walker that one
//     attacker kills alone, unblockable, is left to the ordinary price.

// walkerGang is the attack at w by the attackers already declared at it,
// atk, and need more of those offered (0 when it kills with atk alone
// added). size is how many attackers that is in all.
type walkerGang struct {
	need, size int
}

// gangUnblockedPower is the power of powers left after the defender blocks
// the `free` largest.
func gangUnblockedPower(powers []int, free int) int {
	ps := append([]int(nil), powers...)
	sort.Sort(sort.Reverse(sort.IntSlice(ps)))
	sum := 0
	for i, p := range ps {
		if i >= free {
			sum += p
		}
	}
	return sum
}

// declaredAtWalker is the power of each of the bot's attackers already
// declared at w, atk aside.
func declaredAtWalker(st *state, w, atk *protocol.CardView) []int {
	var out []int
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller == st.me && c.AttackingTarget == w.InstanceID && c.InstanceID != atk.InstanceID {
			out = append(out, max(combatPower(c), 0))
		}
	}
	return out
}

// gangLoyaltyLeft is w's loyalty less the power already declared at it
// that `free` blockers cannot stop.
func gangLoyaltyLeft(st *state, w, atk *protocol.CardView, free int) int {
	return w.Counters["loyalty"] - gangUnblockedPower(declaredAtWalker(st, w, atk), free)
}

// planWalkerGang reports whether atk with the attackers already declared
// at w, and if need be more of the creatures offered an attack at w,
// kills w past `free` blockers.
func (p *Policy) planWalkerGang(st *state, atk, w *protocol.CardView, free int) (walkerGang, bool) {
	loyalty := w.Counters["loyalty"]
	if loyalty <= 0 {
		return walkerGang{}, false
	}
	powers := append(declaredAtWalker(st, w, atk), max(combatPower(atk), 0))
	if len(powers) > free && gangUnblockedPower(powers, free) >= loyalty {
		return walkerGang{size: len(powers)}, true
	}
	// The creatures offered an attack at w and not declared yet, the
	// hardest hitters first.
	var more []int
	for id := range st.attackOffers[w.InstanceID] {
		c := st.bf[id]
		if c == nil || id == atk.InstanceID || c.AttackingTarget != "" || protectedFrom(w, c) {
			continue
		}
		if pw := combatPower(c); pw > 0 {
			more = append(more, pw)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(more)))
	for i, pw := range more {
		powers = append(powers, pw)
		if len(powers) > free && gangUnblockedPower(powers, free) >= loyalty {
			return walkerGang{need: i + 1, size: len(powers)}, true
		}
	}
	return walkerGang{}, false
}

// walkerGangValue prices atk's attack at w as part of a gang that kills
// it (planWalkerGang). kill is w's removal value at its full loyalty,
// blockers the defender's creatures that can block atk. The gang is
// worth the kill less what the defender's `free` blocks gain it beyond
// the loyalty (the attacker a block kills, less the blocker it loses,
// read from a block of atk), and atk takes an even share of that among
// the gang's attackers. ok is false when the switch is off or no gang
// kills w.
func (p *Policy) walkerGangValue(st *state, atk, w *protocol.CardView, blockers []*protocol.CardView, free int, kill float64) (float64, string, bool) {
	if !p.cfg.AttackWalkerGangs || hasKeyword(atk, "menace") {
		return 0, "", false
	}
	g, ok := p.planWalkerGang(st, atk, w, free)
	if !ok || g.size <= 0 {
		return 0, "", false
	}
	killed := max(st.w.CombatValue(atk), st.permanentValue(atk)) + p.commanderDeath(st, atk)
	worst := 0.0
	for _, b := range blockers {
		gain := 0.0
		blockerKills, attackerKills := st.soloExchange(atk, b, p.cfg.AttackStrikeOrder)
		if blockerKills {
			gain += killed
		}
		if attackerKills {
			gain -= st.w.CombatValue(b)
		}
		worst = max(worst, gain)
	}
	v := (kill - float64(min(free, g.size))*worst) / float64(g.size)
	if g.need == 0 {
		return v, fmt.Sprintf("attack planeswalker: kills %s past %d blocker(s) with the attackers already sent", w.Name, free), true
	}
	return v, fmt.Sprintf("attack planeswalker: starts a kill of %s past %d blocker(s), %d more attacker(s) to send", w.Name, free, g.need), true
}

// walkerBlockers is the defender's creatures that can block atk at w,
// the bot's attackers declared at w's controller and its planeswalkers,
// and how many of those blockers the attackers declared elsewhere leave
// free for w.
func (p *Policy) walkerBlockers(st *state, atk, w *protocol.CardView) (blockers []*protocol.CardView, declared, free int) {
	for _, c := range defenderBlockers(st, w.Controller) {
		if couldBlock(st, w.Controller, atk, c) {
			blockers = append(blockers, c)
		}
	}
	declared, _ = declaredAgainst(st, w.Controller, p.cfg.FocusNeedsValue)
	declared += attacksAtWalkersOf(st, w.Controller)
	free = max(len(blockers)-(declared-len(declaredAtWalker(st, w, atk))), 0)
	return blockers, declared, free
}

// walkerGangAttack is the best attack at an opposing planeswalker that
// starts or finishes a gang kill (planWalkerGang) past at least one
// blocker, priced as decideAttack prices any walker attack
// (walkerAttack), when it is worth more than passing. decideAttack asks
// it before an attrition plan.
func (p *Policy) walkerGangAttack(st *state, moves []legal.Move, home []*protocol.CardView, keepHome, available int) (aiseat.Decision, bool) {
	if !p.cfg.AttackWalkerGangs || !p.cfg.AttackPlaneswalkers {
		return aiseat.Decision{}, false
	}
	// A walker one attacker kills alone, with no blocker to spare for
	// it, needs no gang: the ordinary walker price sends that one
	// (judged20's flier at Tezzeret on 1, not Morska and a partner).
	solo := map[string]bool{}
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk, w := st.bf[ap.Attacker], st.bf[ap.Target]
		if atk == nil || w == nil || st.evals[ap.Target] != nil || !isType(w, "planeswalker") || protectedFrom(w, atk) {
			continue
		}
		if _, _, free := p.walkerBlockers(st, atk, w); free == 0 && combatPower(atk) >= gangLoyaltyLeft(st, w, atk, free) {
			solo[w.InstanceID] = true
		}
	}
	best, bestVal, bestReason := -1, 0.0, ""
	for i := range moves {
		if !plainAttack(moves[i]) {
			continue
		}
		ap := decode[attackParams](moves[i].Params)
		atk, w := st.bf[ap.Attacker], st.bf[ap.Target]
		if atk == nil || w == nil || st.evals[ap.Target] != nil || !isType(w, "planeswalker") ||
			w.Controller == st.me || hasKeyword(atk, "menace") || solo[w.InstanceID] {
			continue
		}
		blockers, _, free := p.walkerBlockers(st, atk, w)
		if len(blockers) == 0 {
			continue
		}
		g, ok := p.planWalkerGang(st, atk, w, free)
		if !ok || g.size < 2 {
			continue
		}
		v, reason, ok := p.walkerAttack(st, moves[i], atk, home, nil, nil, keepHome, available)
		if !ok || v <= 0 {
			continue
		}
		if best < 0 || v > bestVal {
			best, bestVal, bestReason = i, v, reason
		}
	}
	if best < 0 || bestVal <= p.cfg.PassThreshold {
		return aiseat.Decision{}, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("attack: %s (+%.2f)", bestReason, bestVal)}, true
}
