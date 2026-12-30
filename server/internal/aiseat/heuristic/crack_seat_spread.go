package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// crack_seat_spread.go is #10306's Config.CrackBackSeatSpread: the
// crack-back's expected damage read seat by seat, priced against the
// pooled read rather than in place of it.
//
// crackBackRead pools every opponent's attackers into one swing, blocks
// it once with the bot's home, and shares what gets through 1/len(opps).
// The opponents swing on their own turns, one after another, so a
// blocker that survives its block meets each of them. Pooled, Baneslayer
// Angel (pro-Dragons, lifelink) at home saved 2.67 points against two
// seats of flying Dragons, less than the 5 her hit gains, so she swung
// at 15 life and died to two swings the next round (look43, seed
// 4343000203 round 7). Read per seat she saves 7–8 against each.
//
// look43 measured the plain swap (each opponent's attackers against the
// whole home, times 1/len(opps)) and didn't keep it: it lowers the
// expected damage on both sides of keepValue, so on the convex life curve
// the gap shrinks and blockers look less needed (5 new suite misses). Two
// things differ here:
//
//   - Not the mean damage, the mean cost: the life curve's price of each
//     set of at most crackGangMax opponents that swings at the bot, at
//     the chance that exactly that set does (crackFocusChance, as the
//     death chance has it). Two seats' swings that leave 8 at 15 cost
//     little; two that take 23 at 20 cost the whole curve. Pricing the
//     mean damage on the curve threw that away (the curve is convex).
//   - A blocker meets the next seat only if it survives its block
//     (blockerDies: toughness, protection, indestructible, first strike
//     that kills), and a creature a tap row tapped stays tapped. A chump
//     blocks once.
//
// keepValue takes the larger of this delta and CrackBackFocus's, so it
// can only keep a blocker home that the pooled read sent; the judged
// keep-home windows the plain swap lost stay as they were.

// crackSpreadCost is the crack-back's cost read seat by seat: the
// expected life-curve cost of the sets of opponents that swing at the
// bot, plus CrackBackDeath times the chance such a set kills it. The
// creatures in skip (crackSureKillers) are left out of the life cost,
// not out of the death chance, as crackFocusCost has it. ok is false
// where the read does not apply (no opponents, a team table, more than
// ten opponents). bites is whether any set's swing takes the bot under
// Weights.DangerLife or kills it, where the curve bends.
func (p *Policy) crackSpreadCost(st *state, home []*protocol.CardView, skip map[string]bool) (cost float64, bites, ok bool) {
	n := len(st.opps)
	if n == 0 || n > 10 || st.teamOpponents() {
		return 0, false, false
	}
	if p.ownTurnNext(st) {
		return 0, false, true // #8283: no opponent swings before the bot untaps.
	}
	r, _, weight := p.crackBackSwings(st, home, nil)
	if len(r.swings) != n {
		return 0, false, false
	}
	life, budget := r.life, r.budget
	cantLose := st.myEval != nil && st.myEval.CantLoseLife
	theirs := make([][]*protocol.CardView, n)
	blockers := make([][]*protocol.CardView, n)
	skipped := make([]bool, n)
	for i, o := range st.opps {
		theirs[i], blockers[i] = p.crackTheirs(st, o.ID, home, nil)
		for _, c := range theirs[i] {
			if skip[c.InstanceID] {
				skipped[i] = true
				break
			}
		}
	}
	// eqOf is a swing's life-equivalent loss: poison scaled to life by
	// the budget, a lethal commander as the whole life total.
	eqOf := func(s crackSwing, sk bool) float64 {
		if sk {
			return 0
		}
		e := float64(s.lost) + float64(s.poison)*float64(max(life, 1))/float64(budget)
		if s.commander {
			e += float64(max(life, 1))
		}
		return e
	}
	// pair is opponent i's swing at the whole home, then j's at what is
	// left of it: i's blockers that survived their blocks.
	pair := func(i, j int) (eq float64, dead bool) {
		si := r.swings[i]
		left := crackSurvivors(st, theirs[i], blockers[i], weight)
		_, after := p.tappedHome(st, st.opps[j].ID, theirs[j], left)
		sj, _ := p.crackSwingOf(st, theirs[j], after, weight, life, budget, cantLose)
		lost, poison := si.lost+sj.lost, si.poison+sj.poison
		dead = (!cantLose && life > 0 && lost >= life) || poison >= budget || si.commander || sj.commander
		return eqOf(si, skipped[i]) + eqOf(sj, skipped[j]), dead
	}
	// A set that swings at the bot and takes it past zero kills it once:
	// that is CrackBackDeath's, so its loss on the curve stops at its
	// life. (lifeLossCost runs on past zero for an expected loss, which
	// some opponents never deal; this one is dealt.)
	curve := func(eq float64) float64 {
		if !cantLose && life > 0 {
			eq = min(eq, float64(life))
		}
		bites = bites || (eq > 0 && float64(life)-eq < float64(st.w.DangerLife))
		return st.w.lifeLossCost(life, eq)
	}
	// The death chance weighs each opponent at its crackFocusChance; the
	// life cost keeps the plain 1/len(opps) (crack_focus.go: raising the
	// expected damage's share too kept attackers home in judged windows
	// where the judges swung).
	lowest := st.botIsLowest()
	chance := make([]float64, n)
	plain := make([]float64, n)
	for i, o := range st.opps {
		chance[i] = st.crackFocusChance(o, lowest)
		plain[i] = 1 / float64(n)
	}
	prOf := func(mask int, ch []float64) float64 {
		pr := 1.0
		for i := range n {
			if mask&(1<<i) == 0 {
				pr *= 1 - ch[i]
			} else {
				pr *= ch[i]
			}
		}
		return pr
	}
	var lifeCost, deadChance float64
	for mask := 1; mask < 1<<n; mask++ {
		var set []int
		for i := range n {
			if mask&(1<<i) != 0 {
				set = append(set, i)
			}
		}
		if len(set) > crackGangMax {
			continue
		}
		prLife, prDead := prOf(mask, plain), prOf(mask, chance)
		switch len(set) {
		case 1:
			s := r.swings[set[0]]
			lifeCost += prLife * curve(eqOf(s, skipped[set[0]]))
			if s.kills(life, budget, cantLose) {
				deadChance += prDead
			}
		case 2:
			// Either may swing first: half the chance each way.
			e1, d1 := pair(set[0], set[1])
			e2, d2 := pair(set[1], set[0])
			lifeCost += prLife * (curve(e1) + curve(e2)) / 2
			if d1 {
				deadChance += prDead / 2
			}
			if d2 {
				deadChance += prDead / 2
			}
		}
	}
	// #6791: a lone blocker their board can answer, as crackFocusCost.
	if extra := p.answeredKillers(st, home); extra > 0 {
		c := st.crackFocusChance(nil, lowest)
		for range extra {
			deadChance = 1 - (1-deadChance)*(1-c)
		}
	}
	return lifeCost + p.cfg.CrackBackDeath*deadChance, bites || deadChance > 0, true
}

// crackSurvivors is the blockers still able to block after meeting one
// opponent's swing: every one that did not block, and every one that
// blocked and survives it (blockerDies). The blocks are crackUnblocked's.
func crackSurvivors(st *state, attackers, blockers []*protocol.CardView, weight func(*protocol.CardView) float64) []*protocol.CardView {
	_, blockerOf := unblockedBlocks(st, st.me, attackers, blockers, weight)
	var out []*protocol.CardView
	for bi, b := range blockers {
		if ai := blockerOf[bi]; ai >= 0 && blockerDies(attackers[ai], b) {
			continue
		}
		out = append(out, b)
	}
	return out
}

// crackSpreadDelta is keepValue's charge under CrackBackSeatSpread: the
// seat-by-seat cost on out with without, less on in with home, the sure
// killers read once against home. ok is false where the read does not
// apply: the curve is straight (spreadCanBite), or atk at home is not a
// blocker the seats meet in turn (blocksEachSeat). A chump blocks once,
// and the pooled read already counts it once.
func (p *Policy) crackSpreadDelta(out *state, without []*protocol.CardView, in *state, home []*protocol.CardView, atk *protocol.CardView) (float64, bool) {
	if !p.cfg.CrackBackSeatSpread {
		return 0, false
	}
	if !p.spreadCanBite(out, without) || !p.blocksEachSeat(in, home, atk) {
		// Above the danger line the curve is straight, and the mean
		// cost is the mean damage the pooled read already prices.
		return 0, false
	}
	skip := p.crackSureKillers(in, home)
	cIn, bitesIn, ok := p.crackSpreadCost(in, home, skip)
	if !ok {
		return 0, false
	}
	cOut, bitesOut, ok := p.crackSpreadCost(out, without, skip)
	if !ok || !(bitesIn || bitesOut) {
		return 0, false
	}
	return cOut - cIn, true
}

// spreadCanBite is crackSpreadDelta's gate, read off the pooled read's own
// swings (crackBackReadKept, remembered, so it asks no block test afresh
// and an equip dry run's meter, #10287, does not move): whether one
// opponent's swing, or two opponents' swings each against the whole home,
// take the bot under Weights.DangerLife. A survivor read only makes a
// second swing bigger, so this misses a pair that bites only once the
// first swing's chumps are gone; the pooled read prices those as before.
func (p *Policy) spreadCanBite(st *state, home []*protocol.CardView) bool {
	r := p.crackBackReadKept(st, home, nil)
	if len(r.swings) == 0 || r.life <= 0 {
		return false
	}
	perPoison := float64(r.life) / float64(max(r.budget, 1))
	top1, top2 := 0.0, 0.0
	for _, s := range r.swings {
		if s.commander {
			return true
		}
		e := float64(s.lost) + float64(s.poison)*perPoison
		if e > top1 {
			top1, top2 = e, top1
		} else if e > top2 {
			top2 = e
		}
	}
	return float64(r.life)-(top1+top2) < float64(st.w.DangerLife)
}

// blocksEachSeat reports whether atk, at home, blocks in at least two
// opponents' swings (crackUnblocked's blocks, each against the whole
// home) and survives at least one of those blocks: the blocker the
// pooled read counts once and the seats meet in turn.
func (p *Policy) blocksEachSeat(st *state, home []*protocol.CardView, atk *protocol.CardView) bool {
	weight := func(c *protocol.CardView) float64 { return float64(st.threatHit(c)) }
	blocks, lives := 0, false
	for _, o := range st.opps {
		if o == nil || o.Eliminated {
			continue
		}
		theirs, blockers := p.crackTheirs(st, o.ID, home, nil)
		if len(theirs) == 0 {
			continue
		}
		_, blockerOf := unblockedBlocks(st, st.me, theirs, blockers, weight)
		for bi, b := range blockers {
			if b.InstanceID != atk.InstanceID || blockerOf[bi] < 0 {
				continue
			}
			blocks++
			lives = lives || !blockerDies(theirs[blockerOf[bi]], b)
		}
	}
	return blocks >= 2 && lives
}
