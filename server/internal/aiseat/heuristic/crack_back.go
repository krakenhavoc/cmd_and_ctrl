package heuristic

import (
	"slices"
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
func (p *Policy) crackBackThreat(st *state, home []*protocol.CardView) (eq float64, killers int) {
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
		if p.cfg.CrackBackAttackPumps {
			theirs = attackPumped(theirs)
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
	if p.cfg.CrackBackTrample {
		return crackThrough(st, pool, home, weight) * share, killers
	}
	for _, a := range crackUnblocked(st, pool, home, weight) {
		eq += weight(a) * share
	}
	return eq, killers
}

// attackPumped is one opponent's attackers as their own attack triggers
// leave them (#6608, Config.CrackBackAttackPumps): each triggered row
// that fires as its source attacks and declares a TeamPump (Goreclaw,
// Terror of Qal Sisma's +1/+1 and trample for power 4 or greater) is
// added to every attacker it reaches. The crack-back has each opponent
// swing everything, so the row's source attacks too. The rows resolve
// one after another and each reads power as it resolves (CR 611.2c), so
// a creature one pump lifts to the floor gets the next one. Copies: the
// view is not touched.
func attackPumped(theirs []*protocol.CardView) []*protocol.CardView {
	var pumps []*protocol.PurposeView
	for _, c := range theirs {
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "self_attacks" && r.Purpose.TeamPump != nil {
				pumps = append(pumps, r.Purpose)
			}
		}
	}
	if len(pumps) == 0 {
		return theirs
	}
	out := make([]*protocol.CardView, len(theirs))
	for i, c := range theirs {
		cp := *c
		cp.Abilities = slices.Clone(c.Abilities)
		out[i] = &cp
	}
	for _, pp := range pumps {
		pm := pp.TeamPump
		for _, c := range out {
			if pp.TeamPumpMinPower > 0 && c.Power < pp.TeamPumpMinPower {
				continue
			}
			c.Power += pm.Power
			c.Toughness += pm.Toughness
			c.Abilities = append(c.Abilities, pm.Keywords...)
		}
	}
	return out
}

// crackThrough is the life-equivalent damage the bot cannot block away
// when it blocks `attackers` as well as it can with `blockers` (#6608,
// Config.CrackBackTrample). crackUnblocked lets a trampler through in
// full unless one blocker absorbs all of it, so a chump blocker in front
// of an 8/8 infect trampler counted for nothing and the bot sent it into
// an attack. Here a blocked trampler loses what its blockers absorb
// (trampleAbsorb), each blocker's share priced at the trampler's weight
// per point, and the blocks are the maximum-weight matching of
// trample.go's slots (trampleBoundBy): one blocker to an attacker
// without trample, a slot each on a trampler. Menace still counts as
// unblockable, as the rest of the crack-back has it.
func crackThrough(st *state, attackers, blockers []*protocol.CardView, weight func(*protocol.CardView) float64) float64 {
	const scale = 1000.0
	profit := make([][]int, len(blockers))
	targets := 0
	addTarget := func(worth func(bi int) int) {
		for bi := range blockers {
			profit[bi] = append(profit[bi], worth(bi))
		}
		targets++
	}
	blockable := func(a, b *protocol.CardView) bool {
		return couldBlock(st, st.me, a, b) && !hasKeyword(a, "menace")
	}
	var total float64
	for _, a := range attackers {
		w := weight(a)
		total += w
		if w <= 0 {
			continue
		}
		pw := combatPower(a)
		if !hasKeyword(a, "trample") || pw <= 0 {
			addTarget(func(bi int) int {
				if blockable(a, blockers[bi]) {
					return int(w * scale)
				}
				return 0
			})
			continue
		}
		perPoint := w / float64(pw)
		credit := make([]int, len(blockers))
		least, able := 0, 0
		for bi, b := range blockers {
			if !blockable(a, b) {
				continue
			}
			credit[bi] = min(pw, trampleAbsorb(a, b))
			if able == 0 || credit[bi] < least {
				least = credit[bi]
			}
			able++
		}
		if able == 0 {
			continue
		}
		slots := min((pw+least-1)/least, able)
		for j := 1; j <= slots; j++ {
			addTarget(func(bi int) int {
				c := credit[bi]
				return int(float64(max(min(c, pw-(j-1)*c), 0)) * perPoint * scale)
			})
		}
	}
	return max(total-float64(maxWeightMatching(profit, targets))/scale, 0)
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
	return p.homeCost(st, home, without)
}

// homeCost is what tapping the bot's creatures at home down to
// `without` costs its defence until its next untap: the crack-back's
// cost with `without` home less its cost with `home` home. The life
// part is shared by keepHomeShare (#6652); the death part is not.
func (p *Policy) homeCost(st *state, home, without []*protocol.CardView) float64 {
	eqIn, killIn := p.crackBackThreat(st, home)
	eqOut, killOut := p.crackBackThreat(st, without)
	life := StartingLife
	if st.myEval != nil {
		life = st.myEval.Life
	}
	share := 1 / float64(max(len(st.opps), 1))
	loss := st.w.lifeLossCost(life, eqOut) - st.w.lifeLossCost(life, eqIn)
	death := p.cfg.CrackBackDeath * float64(killOut-killIn) * share
	if killOut == 0 {
		loss *= p.keepHomeShare(st)
	}
	return max(loss+death, 0)
}

// keepHomeShare is the share of the crack-back's life cost an
// aggressor's attacker is charged (#6652, Config.KeepHomeRaceShare).
// The crack-back has every opponent swing everything at the bot, but an
// opponent facing a bigger team than its own, once the bot untaps,
// keeps blockers home or loses the race: the bot whose creatures
// outnumber and outpower every opponent's is the one being raced
// against, not the one racing. One (today's price) when the bot is not
// that aggressor or the share is unset.
func (p *Policy) keepHomeShare(st *state) float64 {
	sh := p.cfg.KeepHomeRaceShare
	if sh <= 0 || sh >= 1 {
		return 1
	}
	myPow, myN := 0, 0
	theirs := map[string][2]int{}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if !isCreature(c) || hasKeyword(c, "defender") || combatPower(c) <= 0 {
			continue
		}
		if c.Controller == st.me {
			myPow += combatPower(c)
			myN++
			continue
		}
		t := theirs[c.Controller]
		theirs[c.Controller] = [2]int{t[0] + combatPower(c), t[1] + 1}
	}
	if myN < p.cfg.KeepHomeRaceMin {
		return 1
	}
	for _, o := range st.opps {
		t := theirs[o.ID]
		if t[0] >= myPow || t[1] >= myN {
			return 1
		}
	}
	return sh
}
