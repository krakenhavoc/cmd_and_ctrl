package heuristic

import (
	"slices"
	"sort"
	"strings"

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
	return p.crackBackThreatSkip(st, home, nil)
}

// crackBackThreatSkip is crackBackThreat with the opposing creatures in
// skip left out of the attack: a tap that stops them this cycle (#7319,
// tap_stops.go).
func (p *Policy) crackBackThreatSkip(st *state, home []*protocol.CardView, skip map[string]bool) (eq float64, killers int) {
	r := p.crackBackRead(st, home, skip)
	return r.eq, r.killers
}

// crackBackRead is crackBackThreatSkip's read, with each opponent's own
// swing kept for Config.CrackBackFocus (crack_focus.go, #8135).
func (p *Policy) crackBackRead(st *state, home []*protocol.CardView, skip map[string]bool) crackRead {
	if p.ownTurnNext(st) {
		// #8283 (extra_turn_crack.go): no opponent swings before the bot untaps.
		return crackRead{}
	}
	r, pool, weight := p.crackBackSwings(st, home, skip)
	share := 1 / float64(max(len(st.opps), 1))
	if st.teamOpponents() {
		// #8521 (teams_play.go): every opposing attacker comes at the
		// team's one life (CR 805.10a, 810.9), met by both teammates'
		// blockers (CR 805.10d).
		share = 1
		home = st.withMateHome(home)
	}
	if p.cfg.CrackBackTrample {
		r.eq = crackThrough(st, pool, home, weight) * share
		return r
	}
	for _, a := range crackUnblocked(st, pool, home, weight) {
		r.eq += weight(a) * share
	}
	return r
}

// crackBackKillers is crackBackThreat's killers alone, without the
// matching over the whole pool that only eq needs (#7962).
func (p *Policy) crackBackKillers(st *state, home []*protocol.CardView) int {
	if p.ownTurnNext(st) {
		return 0 // #8283
	}
	r, _, _ := p.crackBackSwings(st, home, nil)
	return r.killers
}

// crackBackSwings is crackBackRead without eq: each opponent's own swing,
// and the pool of every opponent's attackers with each one's weight.
func (p *Policy) crackBackSwings(st *state, home []*protocol.CardView, skip map[string]bool) (r crackRead, pool []*protocol.CardView, weight func(*protocol.CardView) float64) {
	var killers int
	life, poison := StartingLife, 0
	if st.myEval != nil {
		life = st.myEval.Life
	}
	if st.seat != nil {
		poison = st.seat.Poison
	}
	cantLose := st.myEval != nil && st.myEval.CantLoseLife
	budget := max(st.poisonLimit()-poison, 1)
	perPoison := float64(max(life, 1)) / float64(budget)
	weight = func(a *protocol.CardView) float64 {
		w := float64(toxic(a)) * perPoison
		if hasKeyword(a, "infect") {
			return w + float64(st.threatHit(a))*perPoison
		}
		if p.cfg.CrackBackCommanderDamage && st.cmdrKills(a) {
			// #7055: its hit ends the game whatever the life total.
			return w + float64(max(life, st.threatHit(a), 1))
		}
		if p.cfg.CrackBackCommanderTrack {
			// #10015 (cmdr_track_crack.go): a commander's hit on its way
			// to 21.
			if cw := st.cmdrTrackWeight(a, life); cw > 0 && (cantLose || cw > float64(st.threatHit(a))) {
				return w + cw
			}
		}
		if cantLose {
			return w
		}
		// #10114 (crack_life_doublers.go): its controller's drains and doublers.
		return w + float64(st.threatHit(a)*st.crackHitTimes(a))
	}
	// #8521 (teams_play.go): the opposing team swings once, together, at
	// both teammates' blockers.
	team := st.teamOpponents()
	if team {
		home = st.withMateHome(home)
	}
	var teamSwing []*protocol.CardView
	for _, o := range st.opps {
		theirs, blockers := p.crackTheirs(st, o.ID, home, skip)
		pool = append(pool, theirs...)
		if team {
			teamSwing = append(teamSwing, theirs...)
			home = blockers // both of them tap before their one swing
			continue
		}
		s, kills := p.crackSwingOf(st, theirs, blockers, weight, life, budget, cantLose)
		r.swings = append(r.swings, s)
		if kills {
			killers++
		}
	}
	if team {
		s, kills := p.crackSwingOf(st, teamSwing, home, weight, life, budget, cantLose)
		r.swings = append(r.swings, s)
		if kills {
			killers++
		}
	}
	r.killers, r.life, r.budget = killers, life, budget
	return r, pool, weight
}

// crackTheirs is one opponent's attackers in the crack-back, and the
// bot's blockers left to meet them once its tap rows have tapped what
// they can.
func (p *Policy) crackTheirs(st *state, opp string, home []*protocol.CardView, skip map[string]bool) (theirs, blockers []*protocol.CardView) {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != opp || !isCreature(c) || hasKeyword(c, "defender") || combatPower(c) <= 0 || st.goadedAway(c) || skip[c.InstanceID] {
			continue
		}
		theirs = append(theirs, c)
	}
	// #7692, #7546: grown before they attack (crack_back_combat.go,
	// crack_back_growth.go).
	theirs = p.grownAttackers(st, opp, theirs)
	// #10363 (crack_attack_tokens.go): with the tokens its attack rows make.
	theirs = st.withAttackTokensOnly(opp, theirs)
	// #8716 (crack_back_tappers.go): what its tap rows tap can't block.
	return p.tappedHome(st, opp, theirs, home)
}

// crackSwingOf is one swing of theirs at the bot's home: what gets
// through, and whether it kills.
func (p *Policy) crackSwingOf(st *state, theirs, home []*protocol.CardView, weight func(*protocol.CardView) float64, life, budget int, cantLose bool) (crackSwing, bool) {
	s := p.crackTally(st, crackUnblocked(st, theirs, home, weight), cantLose)
	if !cantLose {
		s.lost += st.attackTriggerCrack(theirs) // #10156 (crack_own_turn.go)
	}
	if s.kills(life, budget, cantLose) {
		// #8707 (crack_kills_menace.go): two blockers stop a menace attacker.
		s = p.menacePairedSwing(st, theirs, home, weight, s, life, budget, cantLose)
	}
	s.lost = p.gangAbsorbedLoss(st, theirs, home, s.lost) // #8419
	return s, s.kills(life, budget, cantLose)
}

// crackTally is what the unblocked attackers of one swing do to the bot.
func (p *Policy) crackTally(st *state, unblocked []*protocol.CardView, cantLose bool) crackSwing {
	var s crackSwing
	for _, a := range unblocked {
		s.commander = s.commander || (p.cfg.CrackBackCommanderDamage && st.cmdrKills(a))
		if hasKeyword(a, "infect") {
			s.poison += st.threatHit(a)
		} else {
			s.lost += st.threatHit(a)
		}
		s.poison += toxic(a)
	}
	s.lost = st.crackLifeLoss(unblocked, s.lost) // #10114 (crack_life_doublers.go)
	if cantLose {
		s.lost = 0
	}
	return s
}

// kills is whether the swing ends the bot: its life, its poison budget,
// or an opposing commander's 21.
func (s crackSwing) kills(life, budget int, cantLose bool) bool {
	return (!cantLose && s.lost >= life) || s.poison >= budget || s.commander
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
			// #6723: Edgar Markov's counters go on Vampires only.
			if pp.TeamPumpSubtype != "" && !hasSubtypeWord(c, strings.ToLower(pp.TeamPumpSubtype)) {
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
	return unblockedAt(st, st.me, attackers, blockers, weight)
}

// unblockedAt is crackUnblocked at any defender: the attackers that
// defender's `blockers` cannot stop (#8672's phasing shield reads the
// bot's own attack with it).
func unblockedAt(st *state, defender string, attackers, blockers []*protocol.CardView, weight func(*protocol.CardView) float64) []*protocol.CardView {
	out, _ := unblockedBlocks(st, defender, attackers, blockers, weight)
	return out
}

// unblockedBlocks is unblockedAt with its blocks: blockerOf[bi] is the
// index in attackers of the attacker blockers[bi] blocks, or -1.
func unblockedBlocks(st *state, defender string, attackers, blockers []*protocol.CardView, weight func(*protocol.CardView) float64) (out []*protocol.CardView, blockerOf []int) {
	edges := make([][]int, len(attackers))
	for ai, a := range attackers {
		for bi, b := range blockers {
			if !couldBlock(st, defender, a, b) || hasKeyword(a, "menace") {
				continue
			}
			if hasKeyword(a, "trample") && (hasKeyword(a, "deathtouch") || effectiveToughness(b) < combatPower(a)) {
				continue
			}
			edges[ai] = append(edges[ai], bi)
		}
	}
	blockerOf = make([]int, len(blockers))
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
	for _, ai := range order {
		if !augment(ai, make([]bool, len(blockers))) {
			out = append(out, attackers[ai])
		}
	}
	return out, blockerOf
}

// crackCost prices a crack-back threat: its expected damage on the life
// curve (lifeLossCost), and Config.CrackBackDeath for each opponent who
// could kill the bot alone, shared among the opponents.
func (p *Policy) crackCost(st *state, eq float64, killers int) float64 {
	life := StartingLife
	if st.myEval != nil {
		life = st.myEval.Life
	}
	n := max(len(st.opps), 1)
	if st.teamOpponents() {
		n = 1 // #8521: the opposing team's one swing (teams_play.go)
	}
	return st.w.lifeLossCost(life, eq) + p.cfg.CrackBackDeath*float64(killers)/float64(n)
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
// with vigilance. With Config.CrackBackReadsGoad, not one that owes an
// attack this combat (goad_crack.go).
func homeBlockers(st *state) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || !isCreature(c) || c.Tapped || st.leavesHome(c) {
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
	// #8283 (extra_turn_crack.go): the bot's own turn is next.
	if p.ownTurnNext(st) {
		return 0
	}
	// #8010 (Config.TapUntapsOnOthersTurns): it untaps in the next
	// player's untap step, as good as vigilant (untap_others.go).
	if p.untapsBeforeNextBlock(st, atk) {
		return 0
	}
	// #8300 (attack_untap_trigger.go): or as it attacks, under a free
	// attack trigger that untaps every attacker.
	if p.untapsAsItAttacks(st, atk) {
		return 0
	}
	if p.doomedAtHome(st) {
		// #7640 (home_worth.go): nothing at home stops it.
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
	// #8478 (crack_lifelink.go): without it, at the life its hit gains.
	out := lifelinkState(st, p.attackLifelinkGain(st, atk))
	if p.cfg.CrackBackFocus {
		// #8135 (crack_focus.go): each opponent by its chance of swinging
		// at the bot.
		d := p.crackFocusDelta(out, without, st, home)
		// #10306 (crack_seat_spread.go): or seat by seat, if dearer.
		if ds, ok := p.crackSpreadDelta(out, without, st, home, atk); ok {
			d = max(d, ds)
		}
		// #10432 (attack_quiet_table.go): eased on a quiet table.
		d *= p.quietCrackFactor(st)
		return max(d, p.homeJobs(st, home, without, []*protocol.CardView{atk}))
	}
	eqIn, killIn := p.crackBackThreat(st, home)
	eqOut, killOut := p.crackBackThreat(out, without)
	// #6791: a lone blocker their board can answer (crack_answered.go).
	killIn += p.answeredKillers(st, home)
	killOut += p.answeredKillers(out, without)
	// #7644: or the other jobs it does untapped (attack_home_jobs.go).
	return max((p.crackCost(out, eqOut, killOut)-p.crackCost(st, eqIn, killIn))*p.quietCrackFactor(st), p.homeJobs(st, home, without, []*protocol.CardView{atk}))
}
