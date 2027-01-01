package heuristic

import (
	"fmt"
	"slices"
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// death_drain.go — #6610's aristocrats window, and #6595's Sanguine
// Bond: what a death drain is worth.
//
// A judged window (judged-ebe19919-1539-s0) had the bot at 7 mana with
// Teysa Karlov on the battlefield and Zulaport Cutthroat, Blood Artist
// and Carrion Feeder in hand, against a seat at 5. Cast the three and
// sacrifice two creatures to the Feeder: each death drains that seat
// for 4 (both payoffs, twice). The bot cast Sorin. A `death_payoff` row
// said only that it pays on a death, not what, so the kill search could
// not count it, and nothing sacrificed for the kill.
//
// The catalog now says what one death does on the rows that drain
// (the row's LoseLifeEachOpponent and DamageEachOpponent for each
// opponent, its Targets entry's LifeLoss for a target player, its
// LifeGain), Teysa's card declares `death_extra_triggers` 1, and an
// activated row whose whole cost is sacrificing one creature is marked
// `sacrifice_outlet` by the engine. With Config.DeathDrains:
//
//   - lethal_search.go counts the drains. With a free outlet on the
//     battlefield or among the line's casts, every creature the bot has
//     after the line can die: fodder first, then the payoffs, then the
//     doublers, the outlets never. Each death drains through every
//     payoff on the battlefield as it dies, its own included (Zulaport
//     Cutthroat and Blood Artist see their own death; the few printed
//     "another creature" payoffs die last, so the count is off by at
//     most their last death), times one plus the doublers. Each
//     opponent loses the each-opponent drains; the target drains go to
//     the seats closest to dead first (drainKills), as the bot aims
//     them (drainTargetValue). The drain is the other way a line goes:
//     the creatures die instead of swinging, so it is a kill when it
//     ends more seats than the attack alone would.
//   - When the board alone drains out more seats than the attack alone
//     kills, the bot activates the outlet, sacrificing the cheapest
//     fodder first (drainSacrifice). The next window asks again, so it
//     stops once the seats are dead.
//   - A drain trigger's target player is the opponent closest to dead
//     (drainTargetValue).
//   - engine_yield.go prices a drain permanent's cast, and a
//     life_gain row's (Sanguine Bond), by the deaths the bot expects
//     over its next turns (expectedDeaths).

// drainRow is what one death drains through one death_payoff row: each
// opponent loses each, one target player loses target, and the bot
// gains gain.
type drainRow struct {
	each, target, gain int
	// any is a row that also fires on another player's creature's
	// death (Blood Artist, #6595).
	any bool
	// othersOnly is a row that does not fire on its own source's death,
	// "whenever another creature dies" (Syr Konrad, #6918).
	othersOnly bool
}

// deathDrainRows is the death_payoff rows of c that drain or gain life,
// as declared.
func deathDrainRows(c *protocol.CardView) []drainRow {
	if c == nil || c.Unimplemented {
		return nil
	}
	var out []drainRow
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		pp := r.Purpose
		if r.Kind != "triggered" || pp == nil || !pp.DeathPayoff {
			continue
		}
		d := drainRow{each: pp.LoseLifeEachOpponent + pp.DamageEachOpponent, gain: pp.LifeGain, any: pp.DeathPayoffAnyCreature, othersOnly: pp.DeathPayoffOthersOnly}
		if e := entryAt(pp, 0); e != nil {
			d.target = e.LifeLoss + e.Damage
		}
		if d.each+d.target+d.gain > 0 {
			out = append(out, d)
		}
	}
	return out
}

// deathExtraTriggers is the additional times c makes each death trigger
// of its controller's permanents trigger: Teysa Karlov 1.
func deathExtraTriggers(c *protocol.CardView) int {
	if c == nil || c.Unimplemented || c.Purpose == nil {
		return 0
	}
	return c.Purpose.DeathExtraTriggers
}

// hasSacrificeOutlet reports whether c has an activated row whose whole
// cost is sacrificing one creature (AbilityRowView.SacrificeOutlet).
func hasSacrificeOutlet(c *protocol.CardView) bool {
	if c == nil || c.Unimplemented {
		return false
	}
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; r.Kind == "activated" && r.SacrificeOutlet {
			return true
		}
	}
	return false
}

// drainBody is one permanent of the bot's in the death count.
type drainBody struct {
	id       string
	creature bool
	rows     []drainRow
	extra    int
	outlet   bool
	// ping is what one sacrifice to it deals its target, for an outlet
	// that pings (Goblin Bombardment, pinger.go).
	ping int
	// commander is kept back with the doublers.
	commander bool
	value     float64
	// pays is a body with a death_payoff row, grows the +1/+1 counters
	// each other death puts on it, and makes the creature tokens its own
	// death makes (Config.SacrificeKills, sac_kill.go).
	pays  bool
	grows int
	// stopped is a creature whose death would drain nothing: it is not
	// counted and not sacrificed (deathStopped, sac_kill.go).
	stopped bool
	makes   []deathMakes
	// returns is the creature cards a returner's death brings back from
	// the graveyard per firing; pending marks such a card, which joins
	// the count only once body by dies (Config.DrainCountsReturns,
	// drain_returns.go, #7737).
	returns int
	pending bool
	by      int
}

// deathRank orders the deaths: fodder, then payoffs, then doublers, the
// commander and the "another creature" payoffs, which do not see their
// own death (#6918). An outlet never dies in the count.
func (d *drainBody) deathRank() int {
	switch {
	case d.outlet:
		return 3
	case d.extra > 0 || d.commander || d.othersOnly():
		return 2
	case len(d.rows) > 0:
		return 1
	}
	return 0
}

// seesOwnDeath reads every drain row of d's as seeing its own death, as
// before #6918 (Config.DrainOthersOnly off).
func (d *drainBody) seesOwnDeath() {
	if !slices.ContainsFunc(d.rows, func(r drainRow) bool { return r.othersOnly }) {
		return
	}
	d.rows = slices.Clone(d.rows)
	for i := range d.rows {
		d.rows[i].othersOnly = false
	}
}

// othersOnly reports whether every drain row of d's is an "another
// creature" row, so d's own death drains nothing through it (#6918).
func (d *drainBody) othersOnly() bool {
	if len(d.rows) == 0 {
		return false
	}
	for _, r := range d.rows {
		if !r.othersOnly {
			return false
		}
	}
	return true
}

// bodyOf is permanent c as a drainBody.
func (st *state) bodyOf(c *protocol.CardView) drainBody {
	return drainBody{
		id:        c.InstanceID,
		creature:  isCreature(c),
		rows:      deathDrainRows(c),
		extra:     deathExtraTriggers(c),
		outlet:    hasSacrificeOutlet(c),
		ping:      outletPing(c),
		commander: c.IsCommander,
		value:     st.permanentValue(c),
	}
}

// drainOut is what sacrificing every creature among bodies but the
// outlets drains, in death order: each opponent loses each, and the
// target players target more between them. A dying payoff and doubler
// count for their own death, but an "another creature" row does not
// (#6918: Syr Konrad).
func drainOut(bodies []drainBody) (each, target int) {
	each, target, _ = drainRun(bodies, nil)
	return each, target
}

// drainInOrder is drainOut for the deaths in order, indexes into bodies.
func drainInOrder(bodies []drainBody, order []int) (each, target int) {
	each, target, _ = drainRunInOrder(bodies, order, nil)
	return each, target
}

// drainRun is drainOut's count death by death: after each one it hands
// the drains so far and the deaths to after, when there is one. The
// creature tokens a death makes (Config.SacrificeKills, sac_kill.go) die
// after the rest of the fodder, before any creature that grows on them.
func drainRun(bodies []drainBody, after func(each, target, deaths int)) (each, target, deaths int) {
	return drainRunInOrder(bodies, deathOrder(bodies), after)
}

// drainRunInOrder is drainRun for the deaths in order, indexes into bodies.
func drainRunInOrder(bodies []drainBody, order []int, after func(each, target, deaths int)) (each, target, deaths int) {
	// #6610: an outlet that pings deals its target its ping for each
	// creature sacrificed to it.
	ping := 0
	for i := range bodies {
		if bodies[i].outlet {
			ping = max(ping, bodies[i].ping)
		}
	}
	dead := make([]bool, len(bodies))
	for i := range bodies {
		// #7737: a card in the graveyard is not there until its
		// returner dies.
		dead[i] = bodies[i].pending
	}
	order = slices.Clone(order)
	pos := 0
	grown, tokens, made := 0, 0, 0
	// die counts n deaths of body d, or of tokens when d is -1.
	die := func(d, n int) {
		mult, e, t := 1, 0, ping
		for i := range bodies {
			if !dead[i] {
				mult += bodies[i].extra
			}
		}
		for i := range bodies {
			if dead[i] {
				continue
			}
			for _, r := range bodies[i].rows {
				if r.othersOnly && i == d {
					continue
				}
				e += mult * r.each
				t += mult * r.target
			}
		}
		for range n {
			each += e
			target += t
			deaths++
			if after != nil {
				after(each, target, deaths)
			}
		}
		if d >= 0 {
			dead[d] = true
			k := min(mult*bodies[d].tokensMade(grown*bodies[d].grows), drainTokenCap-made)
			tokens += k
			made += k
			if r := bodies[d].returns; r > 0 {
				order = returnBodies(bodies, order, pos, d, mult*r, dead)
			}
		}
		grown += mult * n
	}
	for ; pos < len(order); pos++ {
		d := order[pos]
		if tokens > 0 && (bodies[d].deathRank() > 0 || bodies[d].swells()) {
			n := tokens
			tokens = 0
			die(-1, n)
		}
		die(d, 1)
	}
	if tokens > 0 {
		die(-1, tokens)
	}
	return each, target, deaths
}

// returnBodies brings back up to n of returner d's pending bodies: they
// are no longer dead, and those that die in the count join the order
// after position pos, the rest of it re-sorted by diesBefore (#7737).
func returnBodies(bodies []drainBody, order []int, pos, d, n int, dead []bool) []int {
	tail := slices.Clone(order[pos+1:])
	for i := range bodies {
		if n == 0 {
			break
		}
		if !bodies[i].pending || bodies[i].by != d || !dead[i] {
			continue
		}
		dead[i] = false
		n--
		if bodies[i].creature && !bodies[i].outlet {
			tail = append(tail, i)
		}
	}
	sort.SliceStable(tail, func(a, b int) bool { return bodies[tail[a]].diesBefore(&bodies[tail[b]]) })
	return append(order[:pos+1], tail...)
}

// deathOrder is the indexes of the bodies that die in the drain count,
// in death order: every creature but the outlets, by diesBefore.
func deathOrder(bodies []drainBody) []int {
	order := make([]int, 0, len(bodies))
	for i := range bodies {
		if bodies[i].creature && !bodies[i].outlet && !bodies[i].pending {
			order = append(order, i)
		}
	}
	sort.SliceStable(order, func(a, b int) bool {
		return bodies[order[a]].diesBefore(&bodies[order[b]])
	})
	return order
}

// drainBoard is the bot's battlefield as drainBodies, and whether it
// has a free sacrifice outlet.
func (st *state) drainBoard() (bodies []drainBody, outlet bool) {
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || isLand(c) {
			continue
		}
		b := st.bodyOf(c)
		if !b.creature && len(b.rows) == 0 && b.extra == 0 && !b.outlet {
			continue
		}
		bodies = append(bodies, b)
		outlet = outlet || b.outlet
	}
	return bodies, outlet
}

// drainsInReach reports whether a drain line is worth searching: a
// drain row and a sacrifice outlet each on the bot's battlefield or in
// its hand.
func (st *state) drainsInReach(bodies []drainBody, outlet bool) bool {
	rows := false
	for i := range bodies {
		rows = rows || len(bodies[i].rows) > 0 || bodies[i].ping > 0
	}
	if st.seat != nil {
		for i := range st.seat.Hand.Cards {
			c := &st.seat.Hand.Cards[i]
			rows = rows || len(deathDrainRows(c)) > 0
			outlet = outlet || hasSacrificeOutlet(c)
		}
	}
	return rows && outlet
}

// freeOutletSacrifice reads move m as a free sacrifice of one creature
// of the bot's to an activated row: no mana, no tap, no target at the
// bot's own permanent. It returns the outlet and the creature.
func (st *state) freeOutletSacrifice(m legal.Move) (src, victim *protocol.CardView, ok bool) {
	if m.Kind != legal.KindActivate {
		return nil, nil, false
	}
	cp := decode[activateParams](m.Params)
	src = st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me || len(cp.SacrificeIDs) != 1 || cp.XValue != 0 ||
		len(cp.TapIDs) > 0 || len(cp.DiscardIDs) > 0 || len(cp.ExileIDs) > 0 || len(cp.ExilePermanentIDs) > 0 {
		return nil, nil, false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || row.TapCost || row.ManaCost != "" || row.EnergyCost != 0 || row.LoyaltyCost != nil {
		return nil, nil, false
	}
	for _, t := range cp.Targets {
		if c := st.bf[t.ID]; t.Kind != "player" && c != nil && c.Controller == st.me {
			return nil, nil, false
		}
		if t.Kind == "player" && t.ID == st.me {
			return nil, nil, false
		}
	}
	victim = st.bf[cp.SacrificeIDs[0]]
	if victim == nil || victim.Controller != st.me || !isCreature(victim) {
		return nil, nil, false
	}
	return src, victim, true
}

// drainSacrifice is the outlet activation that starts or continues a
// drain kill the bot's battlefield already makes: a seat whose life the
// sacrifice of every creature drains out, and that the attack alone
// does not kill. The creature sacrificed is the first in death order.
func (p *Policy) drainSacrifice(st *state, moves []legal.Move, b lethalBoard) (aiseat.Decision, bool) {
	if !b.drains || !b.outlet {
		return aiseat.Decision{}, false
	}
	each, target := drainOut(b.drainBodies)
	if each+target <= 0 {
		return aiseat.Decision{}, false
	}
	// #6724: less what each seat gains back per sacrifice
	// (sacrifice_gain.go).
	dp := st.drainKills(b.opps, st.drainHit(noHit, b.sacGains, b.drainBodies), each, target)
	alone := b.attackKillCount(st)
	if p.cfg.SacrificeKills {
		// #6610: only the seats the drains reach, and only when the
		// deaths trigger and leave the bot alive (sac_kill.go).
		line, ok := p.sacLineOf(st, moves, b, b.drainBodies)
		if !ok {
			return aiseat.Decision{}, false
		}
		each, target, dp = line.each, line.target, line.plan
	}
	fodderOnly := false
	if dp.kills <= alone {
		// #6724 (Config.DrainBeforeSwing): a kill the swing would also
		// make is taken by the fodder's deaths before combat.
		fp, ok := p.fodderDrainKill(st, moves, b, alone)
		if !ok {
			return aiseat.Decision{}, false
		}
		each, target = drainOut(fodderBodies(b.drainBodies))
		dp, fodderOnly = fp, true
	}
	best := p.drainVictim(st, moves, b.drainBodies, dp.target, fodderOnly)
	if best < 0 {
		return aiseat.Decision{}, false
	}
	name := dp.target
	for _, s := range st.view.Seats {
		if s.ID == dp.target {
			name = s.Name
		}
	}
	return aiseat.Decision{
		Index:  best,
		Reason: fmt.Sprintf("drain kill: sacrifice for the death triggers (%d each, %d targeted) kills %d, %s first", each, target, dp.kills, name),
	}, true
}

// drainVictim is the free outlet sacrifice among moves whose creature is
// first in death order, -1 when there is none: fodder alone when
// fodderOnly, a ping aimed at target, never the last body that drains.
func (p *Policy) drainVictim(st *state, moves []legal.Move, bodies []drainBody, target string, fodderOnly bool) int {
	byID := map[string]*drainBody{}
	for i := range bodies {
		byID[bodies[i].id] = &bodies[i]
	}
	best := -1
	var first *drainBody
	for i := range moves {
		_, c, ok := st.freeOutletSacrifice(moves[i])
		if !ok {
			continue
		}
		// #6610: an outlet that pings aims at the seat the drain kills
		// first.
		if ts := decode[activateParams](moves[i].Params).Targets; len(ts) > 0 && (ts[0].Kind != "player" || ts[0].ID != target) {
			continue
		}
		d := byID[c.InstanceID]
		// #6918: the last body that drains is never sacrificed for a
		// drain its death no longer makes.
		if d == nil || d.stopped || !drainsWithout(bodies, d.id) || (fodderOnly && d.deathRank() != 0) {
			continue
		}
		if first == nil || d.diesBefore(first) {
			best, first = i, d
		}
	}
	return best
}

// fodderBodies is bodies with only the fodder dying in the count:
// every creature with no drain row, no death-trigger doubler, no outlet
// and not the commander (deathRank 0). The rest stay on the battlefield,
// their rows still draining.
func fodderBodies(bodies []drainBody) []drainBody {
	out := slices.Clone(bodies)
	for i := range out {
		if out[i].deathRank() != 0 {
			out[i].creature = false
		}
	}
	return out
}

// fodderDrainKill is Config.DrainBeforeSwing (#6724's judged18 window
// judged-b915aa92-1464-s1). drainSacrifice starts a drain kill only when
// it ends more seats than the attack alone. When both end the same seats
// the bot passed to combat: there Warren Soultrader, Syr Konrad and
// Falkenrath Noble drained a seat at 6 out with three fodder deaths
// (Phyrexian Wurm, Plague Belcher, Burnished Hart), and the bot swung
// instead, a kill blocks, a fog or a flash blocker can still stop. The
// drain before combat is certain and costs only the fodder; the payoffs,
// the commander and the outlet stay to swing. So with the switch on,
// a drain from the fodder's deaths alone that kills at least one seat
// and at least as many as the attack alone starts too, when the
// outlet's life cost for every fodder death leaves the bot alive.
func (p *Policy) fodderDrainKill(st *state, moves []legal.Move, b lethalBoard, alone int) (lethalPlan, bool) {
	if !p.cfg.DrainBeforeSwing || !b.precomb {
		return lethalPlan{}, false
	}
	fodder := fodderBodies(b.drainBodies)
	each, target := drainOut(fodder)
	if each+target <= 0 {
		return lethalPlan{}, false
	}
	dp := st.drainKills(b.opps, st.drainHit(noHit, b.sacGains, fodder), each, target)
	if dp.kills == 0 || dp.kills < alone {
		return lethalPlan{}, false
	}
	deaths := 0
	for i := range fodder {
		if fodder[i].creature && !fodder[i].outlet {
			deaths++
		}
	}
	life := 0
	for i := range moves {
		src, _, ok := st.freeOutletSacrifice(moves[i])
		if !ok {
			continue
		}
		if r := rowAt(src, decode[activateParams](moves[i].Params).AbilityIndex); r != nil {
			life = max(life, r.LifeCost)
		}
	}
	if st.myEval == nil || life*deaths >= st.myEval.Life {
		return lethalPlan{}, false
	}
	return dp, true
}

// drainsWithout reports whether a death_payoff row that sees the death
// of body id is still on the battlefield as it dies: one of another body,
// or an own row that sees its own death.
func drainsWithout(bodies []drainBody, id string) bool {
	for i := range bodies {
		for _, r := range bodies[i].rows {
			if bodies[i].id != id || !r.othersOnly {
				return true
			}
		}
		if bodies[i].ping > 0 && bodies[i].id != id {
			return true
		}
	}
	return false
}

// noHit is drainKills' hit when nothing else reaches the seats.
func noHit(*SeatEval) int { return 0 }

// drainKills is the seats a drain kills: each opponent loses hit(o) and
// each, and the target drains finish the seats closest to dead first.
// The plan's target is the first seat it kills, its margin the target
// drain left over. A team on one life total is one seat here, and loses
// each once for each player (#9573); hit is what its whole total takes.
func (st *state) drainKills(opps []*SeatEval, hit func(*SeatEval) int, each, target int) lethalPlan {
	type need struct {
		id string
		n  int
	}
	opps = st.oneLifeEach(opps)
	needs := make([]need, 0, len(opps))
	for _, o := range opps {
		needs = append(needs, need{o.ID, o.Life - hit(o) - each*st.eachLossOn(o.ID, true)})
	}
	sort.SliceStable(needs, func(i, j int) bool { return needs[i].n < needs[j].n })
	var plan lethalPlan
	left := target
	for _, n := range needs {
		if n.n > left {
			break
		}
		left -= max(n.n, 0)
		plan.kills++
		if plan.target == "" {
			plan.target = n.id
		}
	}
	plan.margin = left
	return plan
}

// drainTargetValue prices the pick of a drain trigger's target (Blood
// Artist's "target player loses 1 life"): an opponent is worth more the
// closer it is to dead, the bot itself nothing. ok is false when the
// choice's source is not a drain the bot controls.
func (st *state) drainTargetValue(cfg Config, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !cfg.DeathDrains || ch == nil || len(targets) != 1 || targets[0].Kind != "player" {
		return 0, false
	}
	src := st.bf[ch.Source]
	if src == nil {
		src = st.departedSource(cfg, ch.Source)
	}
	if src == nil || (src.Controller != "" && src.Controller != st.me && src.Owner != st.me) {
		return 0, false
	}
	drains := slices.ContainsFunc(deathDrainRows(src), func(r drainRow) bool { return r.target > 0 })
	if !drains {
		return 0, false
	}
	t := targets[0]
	// data119 (team_losses.go): under the shared life (CR 810.9) a drain
	// at the teammate moves no life at all.
	if t.ID == st.me || (cfg.TeamLosses && st.mate(t.ID)) {
		return -100, true
	}
	e := st.evals[t.ID]
	if e == nil || e.Eliminated || e.CantLoseLife {
		return -50, true
	}
	// data180: the drains of the bot's own already aimed at t, on the
	// stack or announced in this batch, resolve first. Seed 18011006 aimed
	// all fifteen of a Falkenrath Noble batch at a seat on 5, and ten were
	// countered on resolution with another opponent on 46.
	life := e.Life - st.pendingDrainsAt(cfg, t.ID)
	if life <= 0 {
		return -50, true
	}
	// #10399 (star_drain_ally.go): an ally of convenience's chip goes
	// below every enemy at a Star table.
	amount := 0
	for _, r := range deathDrainRows(src) {
		amount = max(amount, r.target)
	}
	if v, ok := st.starAllyDrainValue(cfg, t.ID, life, amount); ok {
		return v, true
	}
	return 100 - float64(life), true
}

// pendingDrainsAt is the life the bot's own drain items already aimed at
// seat take from it: each item on the stack or in the pending trigger
// batch whose source declares a targeted drain, at that row's amount.
func (st *state) pendingDrainsAt(cfg Config, seat string) int {
	n := 0
	items := st.view.StackItems
	pending := st.view.PendingTriggers
	for i := range len(items) + len(pending) {
		it := (*protocol.StackItemView)(nil)
		if i < len(items) {
			it = &items[i]
		} else {
			it = &pending[i-len(items)]
		}
		if it.Controller != st.me || it.Kind != "triggered" ||
			!slices.ContainsFunc(it.Targets, func(r protocol.TargetRefView) bool { return r.Kind == "player" && r.ID == seat }) {
			continue
		}
		src := st.bf[it.SourceCardID]
		if src == nil {
			src = st.departedSource(cfg, it.SourceCardID)
		}
		if src == nil {
			continue
		}
		amt := 0
		for _, r := range deathDrainRows(src) {
			amt = max(amt, r.target)
		}
		n += amt
	}
	// #10379 (drain_each_pending.go): and its each-opponent drains, at
	// an opponent.
	if seat != st.me && !st.mate(seat) {
		n += st.pendingEachDrains(cfg)
	}
	return n
}

// expectedDeaths is how many creatures of the bot's it expects to die
// over its next engineTurns turns, with card c cast: one a turn while it
// has a creature, and with a free sacrifice outlet as many of its
// creature tokens as an outlet's price counts (outletFodderCap).
func (st *state) expectedDeaths(c *protocol.CardView) float64 {
	creatures, tokens, outlet := 0, 0, hasSacrificeOutlet(c)
	if isCreature(c) {
		creatures++
	}
	for _, b := range st.bfCards() {
		if b.Controller != st.me {
			continue
		}
		outlet = outlet || hasSacrificeOutlet(b)
		if isCreature(b) {
			creatures++
			if b.IsToken {
				tokens++
			}
		}
	}
	if creatures == 0 {
		return 0
	}
	n := float64(min(creatures, engineTurns))
	if outlet {
		n += float64(min(tokens, outletFodderCap))
	}
	return n
}

// expectedOpponentDeaths is how many of the opponents' creatures the bot
// expects to die over its next engineTurns turns, for a drain that sees
// every creature's death (#6595): one a turn while they have a creature,
// as cautious as expectedDeaths. Zero unless Config.DeathsAnyCreature.
func (st *state) expectedOpponentDeaths(cfg Config) float64 {
	if !cfg.DeathsAnyCreature {
		return 0
	}
	n := 0
	for _, b := range st.bfCards() {
		if b.Controller != st.me && b.Controller != "" && isCreature(b) {
			n++
		}
	}
	return float64(min(n, engineTurns))
}

// rowDeaths is the deaths drain row r sees over the window: own, plus
// the opponents' for a row that sees every creature's death, times the
// doublers.
func (st *state) rowDeaths(cfg Config, r drainRow, own float64, mult int) float64 {
	if r.any {
		own += st.expectedOpponentDeaths(cfg)
	}
	return own * float64(mult)
}

// deathMultiplier is one plus the death-trigger doublers the bot
// controls, with c cast.
func (st *state) deathMultiplier(c *protocol.CardView) int {
	m := 1 + deathExtraTriggers(c)
	for _, b := range st.bfCards() {
		if b.Controller == st.me {
			m += deathExtraTriggers(b)
		}
	}
	return m
}

// deathDrainYield is what casting c adds through its drain rows over the
// window: one death's drain and life, times the deaths expected, times
// the doublers. Zero unless Config.DeathDrains.
func (st *state) deathDrainYield(cfg Config, c *protocol.CardView) float64 {
	if !cfg.DeathDrains {
		return 0
	}
	rows := deathDrainRows(c)
	if len(rows) == 0 {
		return 0
	}
	own, mult := st.expectedDeaths(c), st.deathMultiplier(c)
	// #6699: the bot's own sweep in hand makes more (own_sweep_drains.go).
	sweepOwn, sweepAll, sweepSelf := st.heldSweepDeaths(cfg, c)
	var v float64
	for _, r := range rows {
		once := cfg.DamageToOpponent * float64(r.each*len(st.opps)+r.target)
		if r.gain > 0 && st.myEval != nil {
			once += float64(r.gain) * st.w.MarginalLife(st.myEval.Life)
		}
		deaths := st.rowDeaths(cfg, r, own, mult)
		if n := r.sweepDeaths(sweepOwn, sweepAll, sweepSelf); n > 0 {
			deaths = max(deaths, float64(n*mult))
		}
		v += once * deaths
	}
	return v
}

// deathLifeGain is the life-gain events and the life the bot's death
// drains (with c cast) make over the window, for a life_gain row.
func (st *state) deathLifeGain(cfg Config, c *protocol.CardView) (events, life float64) {
	if !cfg.DeathDrains {
		return 0, 0
	}
	own, mult := st.expectedDeaths(c), st.deathMultiplier(c)
	add := func(src *protocol.CardView) {
		for _, r := range deathDrainRows(src) {
			if r.gain > 0 {
				deaths := st.rowDeaths(cfg, r, own, mult)
				events += deaths
				life += deaths * float64(r.gain)
			}
		}
	}
	for _, b := range st.bfCards() {
		if b.Controller == st.me {
			add(b)
		}
	}
	add(c)
	return events, life
}
