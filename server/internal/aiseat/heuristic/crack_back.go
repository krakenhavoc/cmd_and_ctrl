package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_back.go: an attacker priced by what it is worth at home until
// the bot untaps (#6608, Config.AttackKeepsBlockers).
//
// The ordinary attack price asks what the defender's block does to the
// attacker and how much damage gets through. It never asked what the
// attacker leaves behind: a creature that attacks without vigilance is
// tapped through every opponent's turn before the bot's next untap. At
// 2 life facing a table of fliers, a Mulldrifter swung for 2; at 8
// poison, Neriv swung while an infect trampler was due next turn.
//
// With the switch on, each attacker without vigilance that does not
// join a kill this turn is charged keepValue: the defence it takes away.
// The threat is the crack-back the race already uses (race.go): every
// opponent swings everything at the bot, each opponent's attackers
// matched against the bot's creatures at home (crackBackPower's
// pessimistic edges). An infect attacker's power counts as poison,
// scaled to life by the share of the bot's poison budget it spends, so
// ten poison weighs what the bot's whole life total does. The cost of
// a threat is the life curve's price of losing it (Weights.LifeCostValue,
// not capped at zero life: a swing that kills twice over is worse than
// one that kills once, because not every opponent swings at the bot),
// plus Config.CrackBackDeath when it is lethal. keepValue is that cost
// with the attacker tapped less the cost with it home.
//
// At a comfortable total the life curve is flat and keepValue small:
// the #4316 rule (no chump at high life) has its mirror here, and a
// 1/1 at 31 life still attacks. It grows steeply as the total falls,
// and jumps where the attacker's absence turns a survivable crack-back
// into a lethal one.

// crackBackThreat reads the crack-back at the bot with `home` as its
// blockers. eq is the life-equivalent damage it expects: every
// opponent's creatures in one pool, each blocker stopping one of them
// at most (a chump blocker dies once), and what gets through shared
// among the opponents each attacker's controller could pick. An infect
// point counts as life scaled by the poison budget, so ten poison
// weighs what the bot's whole life total does. killers is the number
// of opponents whose swing alone, against every blocker at home, would
// kill the bot.
func (st *state) crackBackThreat(home []*protocol.CardView) (eq float64, killers int) {
	life, poison := StartingLife, 0
	if st.myEval != nil {
		life = st.myEval.Life
	}
	if st.seat != nil {
		poison = st.seat.Poison
	}
	cantLose := st.myEval != nil && st.myEval.CantLoseLife
	budget := max(poisonLethal-poison, 1)
	perPoison := float64(max(life, 1)) / float64(budget)
	share := 1 / float64(max(len(st.opps), 1))
	weight := func(a *protocol.CardView) float64 {
		w := float64(toxic(a)) * perPoison
		if hasKeyword(a, "infect") {
			return w + float64(combatPower(a))*perPoison
		}
		if cantLose {
			return w
		}
		return w + float64(combatPower(a))
	}
	var pool []*protocol.CardView
	for _, o := range st.opps {
		var theirs []*protocol.CardView
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller != o.ID || !isCreature(c) || hasKeyword(c, "defender") || combatPower(c) <= 0 {
				continue
			}
			theirs = append(theirs, c)
		}
		pool = append(pool, theirs...)
		lost, poisoned := 0, 0
		for _, a := range crackUnblocked(st, theirs, home, weight) {
			if hasKeyword(a, "infect") {
				poisoned += combatPower(a)
			} else {
				lost += combatPower(a)
			}
			poisoned += toxic(a)
		}
		if (!cantLose && lost >= life) || poisoned >= budget {
			killers++
		}
	}
	for _, a := range crackUnblocked(st, pool, home, weight) {
		eq += weight(a) * share
	}
	return eq, killers
}

// crackUnblocked is the attackers a defender with `blockers` cannot
// stop, with crackBackPower's pessimistic edges, the biggest threat by
// weight stopped first (the same augmenting-path matching as
// matchBlocks).
func crackUnblocked(st *state, attackers, blockers []*protocol.CardView, weight func(*protocol.CardView) float64) []*protocol.CardView {
	edges := make([][]int, len(attackers))
	for ai, a := range attackers {
		for bi, b := range blockers {
			if !couldBlock(st, st.me, a, b) || hasKeyword(a, "menace") {
				continue
			}
			if hasKeyword(a, "trample") && (hasKeyword(a, "deathtouch") || effectiveToughness(b) < combatPower(a)) {
				continue
			}
			edges[ai] = append(edges[ai], bi)
		}
	}
	blockerOf := make([]int, len(blockers))
	for i := range blockerOf {
		blockerOf[i] = -1
	}
	var augment func(ai int, seen []bool) bool
	augment = func(ai int, seen []bool) bool {
		for _, bi := range edges[ai] {
			if seen[bi] {
				continue
			}
			seen[bi] = true
			if blockerOf[bi] < 0 || augment(blockerOf[bi], seen) {
				blockerOf[bi] = ai
				return true
			}
		}
		return false
	}
	order := make([]int, len(attackers))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool { return weight(attackers[order[i]]) > weight(attackers[order[j]]) })
	var out []*protocol.CardView
	for _, ai := range order {
		if !augment(ai, make([]bool, len(blockers))) {
			out = append(out, attackers[ai])
		}
	}
	return out
}

// crackCost prices a crack-back threat: its expected damage on the life
// curve (lifeLossCost), and Config.CrackBackDeath for each opponent who
// could kill the bot alone, shared among the opponents.
func (p *Policy) crackCost(st *state, eq float64, killers int) float64 {
	life := StartingLife
	if st.myEval != nil {
		life = st.myEval.Life
	}
	return st.w.lifeLossCost(life, eq) + p.cfg.CrackBackDeath*float64(killers)/float64(max(len(st.opps), 1))
}

// lifeLossCost is Weights.LifeCostValue for a fractional loss, and not
// stopped at zero life: an expected loss is not a payment, and more of
// it is worse wherever it ends.
func (w Weights) lifeLossCost(life int, loss float64) float64 {
	if loss <= 0 {
		return 0
	}
	danger := func(l float64) float64 {
		if l >= float64(w.DangerLife) {
			return 0
		}
		d := float64(w.DangerLife) - l
		return w.LifeDanger * d * d
	}
	return w.Life*loss + danger(float64(life)-loss) - danger(float64(life))
}

// homeBlockers is the bot's creatures able to block on the opponents'
// turns as the attack stands: untapped and not attacking, or attacking
// with vigilance.
func homeBlockers(st *state) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) || c.Tapped {
			continue
		}
		out = append(out, c)
	}
	return out
}

// keepValue is what attacking with atk costs the bot's defence until
// its next untap: the crack-back's cost with atk tapped less its cost
// with atk home. Zero with the switch off, for a vigilant attacker, and
// for one that is not home now.
func (p *Policy) keepValue(st *state, home []*protocol.CardView, atk *protocol.CardView) float64 {
	if !p.cfg.AttackKeepsBlockers || hasKeyword(atk, "vigilance") || len(st.opps) == 0 {
		return 0
	}
	var without []*protocol.CardView
	found := false
	for _, c := range home {
		if c.InstanceID == atk.InstanceID {
			found = true
			continue
		}
		without = append(without, c)
	}
	if !found {
		return 0
	}
	eqIn, killIn := st.crackBackThreat(home)
	eqOut, killOut := st.crackBackThreat(without)
	return max(p.crackCost(st, eqOut, killOut)-p.crackCost(st, eqIn, killIn), 0)
}
