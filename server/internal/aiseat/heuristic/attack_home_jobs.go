package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_home_jobs.go is #7644's Config.AttackKeepsHomeJobs: an attacker
// is charged for more of what it would do untapped.
//
// keepValue (crack_back.go, #6608) charges an attacker without vigilance
// the life its absence costs on the crack-back. Three things an untapped
// creature does were not in it:
//
//   - It guards the bot's planeswalkers. The crack-back swings everything
//     at the bot, so a flier that alone keeps a 2-loyalty Jace alive was
//     worth only the life it saves, which at 37 is next to nothing.
//   - It keeps poison off the bot. An infect point was scaled to the
//     bot's life total and priced on the life curve, which is flat at 29
//     life, so two counters at 5 poison cost what a few points of life
//     would. Poison never goes away by itself, and ten counters lose the
//     game (CR 704.5c).
//   - It uses its own {T} ability. A tapped creature can't pay {T}.
//
// With the switch on, keepValue and its form for a whole swing
// (swingHomeCost) are the largest of the life charge and these three. The
// largest, not the sum: a creature blocks once, for the bot or for its
// planeswalker, and one that taps for its ability doesn't block at all.
//
// Planeswalkers. Each opponent's creatures all swing at the planeswalker,
// and the bot's creatures at home stop the ones they can (crackUnblocked,
// as in the crack-back). Only a planeswalker that lives with the attackers
// home and dies without them counts, so a planeswalker that is safe, or
// dead whatever stays home, holds nobody back. Each opponent picks the bot
// one time in the number of the bot's opponents, as the crack-back has it,
// and the planeswalker dies only once, so the charge is its board value
// times the chance it is alive with the creatures home less the chance
// without them.
//
// Poison. Each opponent's poison that gets through is priced on the poison
// track (Weights.PoisonCostValue), at that same share.
//
// The {T} ability is one offered in this window that the bot would use
// before it untaps. That is one that clears InstantThreshold now, or
// PassThreshold, the bar of the main phase after combat, when it will still
// have a target then: a player, a creature that isn't in combat, or no
// target at all. An ability for an attacking creature that this window
// passes on, priced at the flat ActivateBase, is never used, so it doesn't
// hold its source back. "Turn target face-down attacking creature you
// control face up." is priced, and has its own count (face_up_tapper.go).

// homeJobs is what tapping `gone` costs the bot beyond the life the
// crack-back takes: the largest of the planeswalkers they guard, the
// poison they stop and the {T} abilities they give up. home is the bot's
// blockers with them, without the blockers that are left.
func (p *Policy) homeJobs(st *state, home, without, gone []*protocol.CardView) float64 {
	if !p.cfg.AttackKeepsHomeJobs || len(st.opps) == 0 {
		return 0
	}
	v := max(p.walkerGuardValue(st, home, without), p.poisonGuardValue(st, home, without))
	taps := 0.0
	for _, c := range gone {
		taps += p.tapRowForgone(st, c)
	}
	// The turn-ups they give up before any target is attacking
	// (face_up_tapper.go).
	return max(v, taps, p.faceUpTapForgone(st, home, without))
}

// homeAttackers is the creatures opponent o can swing with on its next
// turn, as the crack-back counts them (crackBackThreatSkip).
func (p *Policy) homeAttackers(st *state, o *SeatEval) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != o.ID || !isCreature(c) || hasKeyword(c, "defender") || combatPower(c) <= 0 || st.goadedAway(c) {
			continue
		}
		out = append(out, c)
	}
	if p.cfg.CrackBackAttackPumps {
		out = attackPumped(out)
	}
	return out
}

// walkerGuardValue is the bot's planeswalkers' board value times how much
// likelier each is to die with only `without` at home.
func (p *Policy) walkerGuardValue(st *state, home, without []*protocol.CardView) float64 {
	// #9997 (walker_guard_memo.go): each home's chances are read once per
	// state.
	alive, bare := p.walkerAliveKept(st, home), p.walkerAliveKept(st, without)
	total := 0.0
	for i, w := range st.guardedWalkers() {
		total += max(alive[i]-bare[i], 0) * st.permanentValue(w)
	}
	return total
}

// guardedWalkers is the bot's planeswalkers with loyalty, in board order.
func (st *state) guardedWalkers() []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		w := &st.view.Battlefield.Cards[i]
		if w.Controller == st.me && isType(w, "planeswalker") && w.Counters["loyalty"] > 0 {
			out = append(out, w)
		}
	}
	return out
}

// walkerAlive is, for each of guardedWalkers, the chance it lives through
// every opponent's turn with home at home.
func (p *Policy) walkerAlive(st *state, home []*protocol.CardView) []float64 {
	share := 1 / float64(len(st.opps))
	power := func(c *protocol.CardView) float64 { return float64(combatPower(c)) }
	walkers := st.guardedWalkers()
	alive := make([]float64, len(walkers))
	if len(walkers) == 0 {
		return alive
	}
	theirs := make([][]*protocol.CardView, len(st.opps))
	for j, o := range st.opps {
		theirs[j] = p.homeAttackers(st, o)
	}
	for i, w := range walkers {
		loyalty := w.Counters["loyalty"]
		alive[i] = 1
		for j := range st.opps {
			var swing []*protocol.CardView
			for _, c := range theirs[j] {
				if !protectedFrom(w, c) {
					swing = append(swing, c)
				}
			}
			if dealtBy(crackUnblocked(st, swing, home, power)) >= loyalty {
				alive[i] *= 1 - share
			}
		}
	}
	return alive
}

// dealtBy is the combat damage unblocked attackers deal.
func dealtBy(attackers []*protocol.CardView) int {
	n := 0
	for _, a := range attackers {
		n += combatPower(a)
	}
	return n
}

// poisonOf is the poison counters an unblocked attacker gives a player.
func poisonOf(a *protocol.CardView) int {
	n := toxic(a)
	if hasKeyword(a, "infect") {
		n += combatPower(a)
	}
	return n
}

// poisonGuardValue is what the poison the bot takes with only `without` at
// home costs beyond what it takes with `home` there.
func (p *Policy) poisonGuardValue(st *state, home, without []*protocol.CardView) float64 {
	if st.seat == nil {
		return 0
	}
	weight := func(c *protocol.CardView) float64 { return float64(poisonOf(c)) }
	total := 0.0
	for _, o := range st.opps {
		var swing []*protocol.CardView
		for _, c := range p.homeAttackers(st, o) {
			if poisonOf(c) > 0 {
				swing = append(swing, c)
			}
		}
		if len(swing) == 0 {
			continue
		}
		price := func(blockers []*protocol.CardView) float64 {
			n := 0
			for _, a := range crackUnblocked(st, swing, blockers, weight) {
				n += poisonOf(a)
			}
			return st.w.poisonCostTo(st.seat.Poison, n, st.poisonLimit())
		}
		total += max(price(without)-price(home), 0)
	}
	return total / float64(len(st.opps))
}

// tapRowForgone is the best {T} ability of c the bot would use before
// its next untap if c stayed home, at the price its activation is given.
func (p *Policy) tapRowForgone(st *state, c *protocol.CardView) float64 {
	if !st.myTurn || c.Tapped || c.ActivationSick() || hasKeyword(c, "vigilance") {
		return 0
	}
	best := 0.0
	for _, m := range st.landChoices {
		if m.Kind != legal.KindActivate || m.Source.String() != c.InstanceID {
			continue
		}
		cp := decode[activateParams](m.Params)
		row := activatedRow(c, cp.AbilityIndex)
		if row == nil || !row.TapCost {
			continue
		}
		bar := p.cfg.InstantThreshold
		if st.targetsOutlastCombat(cp.Targets) {
			bar = min(bar, p.cfg.PassThreshold)
		}
		if v, _ := p.valueOf(st, m); v > bar {
			best = max(best, v)
		}
	}
	return best
}

// targetsOutlastCombat reports whether none of the targets is a creature
// that is attacking or blocking, which an ability may take only for that.
func (st *state) targetsOutlastCombat(targets []targetRef) bool {
	for _, t := range targets {
		if c := st.bf[t.ID]; c != nil && (c.AttackingTarget != "" || c.BlockingTarget != "" || len(c.BlockingTargets) > 0) {
			return false
		}
	}
	return true
}
