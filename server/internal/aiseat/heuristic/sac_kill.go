package heuristic

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sac_kill.go is Config.SacrificeKills (#6610): the drain kill of
// death_drain.go at instant speed, with the creature tokens the deaths
// make counted as more fodder, and refused where the drains don't reach.
//
// judged-1fead797-1582-s2: on heuristic0's turn, the last opponent on
// 23, the bot had Spawning Pit, Blood Artist, Teysa Karlov, Elenda, the
// Dusk Rose at 5 power and five more creatures, and passed. Feed the
// five to the Pit and each death drains 2 and puts two counters on
// Elenda; feed her and she leaves two Vampires for each point of her
// power, each worth 2 more. The drain count read neither the counters
// nor the Vampires, and looked only in the bot's own main phase with an
// empty stack.
//
// With the switch on:
//
//   - A creature whose own death makes creature tokens (Fires self_dies:
//     Elenda, Hangarback Walker) leaves them as fodder, at the count its
//     state gives as it dies: the +1/+1 counters its "another creature
//     dies" row puts on it are added first (SourceCounters), so it dies
//     last of the fodder. At most drainTokenCap tokens are counted.
//   - Outside the empty-stack main phase (another player's turn, combat,
//     or with the bot's own triggers still on the stack) the line starts
//     only when it kills every opponent left. It keeps sacrificing while
//     its triggers wait on the stack, which count for what they drain, so
//     removing the payoff in response saves nobody. It lets them resolve
//     before it sacrifices the creature they grow, before a second seat
//     needs its own targeted drains, and once they are enough alone.
//   - Any drain sacrifice is refused when a permanent exiles creatures
//     that would die or stops their triggers (Rest in Peace,
//     Hushbringer), and leaves out of the count a seat that damage
//     can't hurt, one whose own Blood Artist gains it life on each death,
//     and, unless the each-opponent drains are enough, one with hexproof.
//   - It is refused when the deaths it takes would kill the bot first:
//     the outlet's life cost, an opponent's drains on any creature's
//     death, and the bot's own forced death draws against its library.

// drainTokenCap is the most creature tokens a drain line counts.
const drainTokenCap = 100

// deathMakes is the creature tokens one self_dies row of a body makes.
type deathMakes struct {
	n int
	// power and counters add the body's power or +1/+1 counters as it
	// dies.
	power, counters bool
}

// cascade reads onto body d what permanent c's death makes and what
// other deaths put on it.
func (d *drainBody) cascade(c *protocol.CardView) {
	if c == nil || c.Unimplemented || !d.creature {
		return
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		pp := r.Purpose
		if r.Kind != "triggered" || pp == nil || pp.OncePerTurn {
			continue
		}
		if pp.DeathPayoff {
			d.pays = true
			if !c.CantHaveCounters {
				d.grows += pp.SourceCounters
			}
		}
		if pp.Fires != "self_dies" || pp.CreatureTokenToughness <= 0 {
			continue
		}
		m := deathMakes{n: pp.CreatureTokens}
		switch pp.TokensCounted {
		case "":
		case "source_power":
			m = deathMakes{n: c.Power, power: true}
		case "source_plus_one_counters":
			m = deathMakes{n: c.Counters["+1/+1"], counters: true}
		default:
			continue
		}
		if m.n > 0 || m.power || m.counters {
			d.makes = append(d.makes, m)
		}
	}
}

// swells reports whether waiting makes d's death worth more: it grows on
// each death and its own death counts what it grew to.
func (d *drainBody) swells() bool {
	if d.grows <= 0 {
		return false
	}
	for _, m := range d.makes {
		if m.power || m.counters {
			return true
		}
	}
	return false
}

// tokensMade is the creature tokens d's death makes, grown by grown
// +1/+1 counters.
func (d *drainBody) tokensMade(grown int) int {
	n := 0
	for _, m := range d.makes {
		k := m.n
		if m.power || m.counters {
			k += grown
		}
		n += max(k, 0)
	}
	return n
}

// diesBefore is the order the drain count sacrifices bodies in: by
// deathRank, one that swells last of its rank, one whose other death row
// pays (Pitiless Plunderer's Treasures) after the plain bodies, the
// cheapest first.
func (d *drainBody) diesBefore(o *drainBody) bool {
	if a, b := d.deathRank(), o.deathRank(); a != b {
		return a < b
	}
	if a, b := d.swells(), o.swells(); a != b {
		return b
	}
	if d.pays != o.pays {
		return o.pays
	}
	return d.value < o.value
}

// deathsStoppedRe is a static row that keeps the bot's creatures from
// dying or their deaths from triggering: "Exile instead of a graveyard"
// (Rest in Peace), "Exile instead of an opponent's graveyard" (Leyline
// of the Void), "Some creatures dying don't cause abilities to trigger"
// (Hushbringer).
var deathsStoppedRe = regexp.MustCompile(`(?i)^exile\b.*\binstead\b.*graveyard|creatures dying don't cause`)

// seatShieldedRe is a static row that keeps the bot from targeting its
// controller.
var seatShieldedRe = regexp.MustCompile(`(?i)\byou have (?:hexproof|shroud|protection from each)`)

// deathsStopped reports whether a sacrificed creature would not die, or
// its death would trigger nothing.
func (st *state) deathsStopped() bool {
	if len(st.view.ExileIfCreaturesDie) > 0 {
		return true
	}
	for _, c := range st.bf {
		for i := range c.AbilityRows {
			r := &c.AbilityRows[i]
			if r.Kind != "static" || !deathsStoppedRe.MatchString(strings.TrimSpace(r.Label)) {
				continue
			}
			// "An opponent's graveyard" is the bot's only on an opponent's
			// permanent, and "your graveyard" only on its own.
			label, mine := strings.ToLower(r.Label), c.Controller == st.me
			if (mine && strings.Contains(label, "an opponent's graveyard")) || (!mine && strings.Contains(label, "your graveyard")) {
				continue
			}
			return true
		}
	}
	return false
}

// seatShielded reports whether seat id can't be the target of the bot's
// drains.
func (st *state) seatShielded(id string) bool {
	for _, c := range st.bf {
		if c.Controller != id {
			continue
		}
		for i := range c.AbilityRows {
			if r := &c.AbilityRows[i]; r.Kind == "static" && seatShieldedRe.MatchString(r.Label) {
				return true
			}
		}
	}
	return false
}

// gainsOnAnyDeath reports whether seat id gains life when a creature of
// the bot's dies (Blood Artist).
func (st *state) gainsOnAnyDeath(id string) bool {
	for _, c := range st.bf {
		if c.Controller != id {
			continue
		}
		for _, r := range deathDrainRows(c) {
			if r.any && r.gain > 0 {
				return true
			}
		}
	}
	return false
}

// sacLine is a drain line: the seats it kills, and the drains and deaths
// it takes to kill them.
type sacLine struct {
	plan                 lethalPlan
	each, target, deaths int
	// aimed is how many of the seats need targeted drains.
	aimed int
}

// sacLineOf is the drain line that sacrifices bodies in death order until
// it has killed the most seats it can, with pending the life each seat
// already loses to the drains on the stack. False when it kills none, when
// deaths don't trigger, or when the deaths would kill the bot first.
func (p *Policy) sacLineOf(st *state, moves []legal.Move, b lethalBoard, bodies []drainBody, pending map[string]int) (sacLine, bool) {
	if st.deathsStopped() {
		return sacLine{}, false
	}
	var opps []*SeatEval
	shielded := map[string]bool{}
	for _, o := range b.opps {
		if o.NoDamage || st.gainsOnAnyDeath(o.ID) {
			continue
		}
		opps = append(opps, o)
		shielded[o.ID] = st.seatShielded(o.ID)
	}
	var best sacLine
	look := func(each, target, deaths int) {
		hit := func(o *SeatEval) int { return pending[o.ID] - deaths*b.sacGains[o.ID] }
		reach, aimed := make([]*SeatEval, 0, len(opps)), 0
		for _, o := range opps {
			need := o.Life - hit(o) - each
			if need > 0 && shielded[o.ID] {
				continue
			}
			reach = append(reach, o)
			if need > 0 {
				aimed++
			}
		}
		if plan := drainKills(reach, hit, each, target); plan.kills > best.plan.kills {
			best = sacLine{plan: plan, each: each, target: target, deaths: deaths, aimed: aimed}
		}
	}
	look(0, 0, 0)
	drainRun(bodies, look)
	if best.plan.kills == 0 || !st.survivesDeaths(moves, best.deaths) {
		return sacLine{}, false
	}
	return best, true
}

// survivesDeaths reports whether the bot lives through n sacrifices: the
// outlet's life cost, the opponents' drains on any creature's death, and
// its own death draws, each priced as a life too (Midnight Reaper) and
// counted against its library.
func (st *state) survivesDeaths(moves []legal.Move, n int) bool {
	if n == 0 {
		return true
	}
	if st.myEval == nil {
		return false
	}
	per, extra, draws := 0, map[string]int{}, 0
	for i := range moves {
		if src, _, ok := st.freeOutletSacrifice(moves[i]); ok {
			if r := rowAt(src, decode[activateParams](moves[i].Params).AbilityIndex); r != nil {
				per = max(per, r.LifeCost)
			}
		}
	}
	for _, c := range st.bf {
		extra[c.Controller] += deathExtraTriggers(c)
	}
	for _, c := range st.bf {
		if c.Controller != st.me {
			for _, r := range deathDrainRows(c) {
				if r.any {
					per += (r.each + r.target) * (1 + extra[c.Controller])
				}
			}
			continue
		}
		if c.Unimplemented {
			continue
		}
		for i := range c.AbilityRows {
			if pp := c.AbilityRows[i].Purpose; pp != nil && pp.DeathPayoff && pp.Draws > 0 && !pp.OncePerTurn {
				draws += pp.Draws * (1 + extra[st.me])
			}
		}
	}
	return (per+draws)*n < st.myEval.Life && (draws == 0 || draws*n < st.myEval.Library)
}

// pendingDrains is the life each opponent loses when the bot's own death
// triggers on the stack resolve.
func (st *state) pendingDrains() map[string]int {
	var out map[string]int
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me || it.Kind != "triggered" {
			continue
		}
		src := st.bf[it.SourceCardID]
		if src == nil {
			src = st.graveyard[it.SourceCardID]
		}
		if src == nil || src.Unimplemented {
			continue
		}
		for j := range src.AbilityRows {
			r := &src.AbilityRows[j]
			pp := r.Purpose
			// The item's label keeps the card's name, the row's drops it.
			if r.Kind != "triggered" || pp == nil || !pp.DeathPayoff || r.Label == "" ||
				!strings.HasSuffix(strings.ToLower(it.Label), strings.ToLower(r.Label)) {
				continue
			}
			if out == nil {
				out = map[string]int{}
			}
			for _, o := range st.opps {
				out[o.ID] += pp.LoseLifeEachOpponent + pp.DamageEachOpponent
			}
			if e := entryAt(pp, 0); e != nil && len(it.Targets) == 1 && it.Targets[0].Kind == "player" {
				out[it.Targets[0].ID] += e.LifeLoss + e.Damage
			}
			break
		}
	}
	return out
}

// tableDrainKill is the drain kill outside the bot's empty-stack main
// phase: the sacrifice that starts or continues a line that kills every
// opponent left, or the pass that lets its triggers resolve first.
func (p *Policy) tableDrainKill(st *state, moves []legal.Move) (aiseat.Decision, bool) {
	if !p.cfg.SacrificeKills || !p.cfg.SearchLethal || !p.cfg.DeathDrains || st.view == nil || st.sorcerySpeed {
		return aiseat.Decision{}, false
	}
	offered, pass := map[string]bool{}, -1
	for i := range moves {
		if moves[i].Kind == legal.KindPass {
			pass = i
		} else if _, c, ok := st.freeOutletSacrifice(moves[i]); ok && len(c.ExiledIfItDies) == 0 {
			offered[c.InstanceID] = true
		}
	}
	if len(offered) == 0 || pass < 0 {
		return aiseat.Decision{}, false
	}
	b := p.lethalBoardOf(st)
	if !b.drains || !b.outlet {
		return aiseat.Decision{}, false
	}
	live := 0
	for _, o := range st.opps {
		if !o.Eliminated {
			live++
		}
	}
	bodies := append([]drainBody(nil), b.drainBodies...)
	for i := range bodies {
		if !offered[bodies[i].id] {
			bodies[i].creature = false
		}
	}
	line, ok := p.sacLineOf(st, moves, b, bodies, st.pendingDrains())
	if !ok || line.plan.kills < live {
		return aiseat.Decision{}, false
	}
	// Two seats that both need targeted drains: a death's drains go to
	// one of them, so the last on each may overshoot.
	if line.aimed > 1 && line.plan.margin < (line.aimed-1)*(targetPerDeath(bodies)-1) {
		return aiseat.Decision{}, false
	}
	items := st.view.StackItems
	mineOnTop := len(items) > 0 && items[len(items)-1].Controller == st.me
	wait := aiseat.Decision{Index: pass, Reason: "drain kill: the triggers on the stack resolve first"}
	if line.deaths == 0 || (mineOnTop && line.aimed > 1) {
		return wait, true
	}
	best := p.drainVictim(st, moves, bodies, line.plan.target, false)
	if best < 0 {
		return aiseat.Decision{}, false
	}
	if mineOnTop {
		_, c, _ := st.freeOutletSacrifice(moves[best])
		for i := range bodies {
			if bodies[i].id == c.InstanceID && bodies[i].swells() {
				return wait, true
			}
		}
	}
	return aiseat.Decision{
		Index: best,
		Reason: fmt.Sprintf("drain kill: %d sacrifices for the death triggers (%d each, %d targeted) kill every opponent",
			line.deaths, line.each, line.target),
	}, true
}

// targetPerDeath is the most one death's targeted drains take.
func targetPerDeath(bodies []drainBody) int {
	mult, n := 1, 0
	for i := range bodies {
		mult += bodies[i].extra
		for _, r := range bodies[i].rows {
			n += r.target
		}
	}
	return n * mult
}
