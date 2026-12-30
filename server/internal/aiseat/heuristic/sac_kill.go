package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sac_kill.go is Config.SacrificeKills (#6610): what death_drain.go's
// drain kill, in the bot's own main phase, counts and refuses. A drain that
// kills every opponent left, in any window, is drain_win.go's.
//
// With the switch on:
//
//   - A creature whose own death makes creature tokens (Fires self_dies:
//     Elenda, Hangarback Walker) leaves them as fodder, at the count its
//     state gives as it dies: the +1/+1 counters its "another creature
//     dies" row puts on it are added first (SourceCounters), so it dies
//     last of the fodder. At most drainTokenCap tokens are counted.
//   - A creature that would be exiled instead of dying, or whose death
//     triggers nothing, is not counted and not sacrificed (Rest in Peace,
//     Hushbringer; under Leyline of the Void tokens still die). The count
//     leaves out a seat that damage can't hurt, one whose own Blood Artist
//     gains it life on each death, and, unless the each-opponent drains are
//     enough, one with hexproof. drain_win.go reads the stopped deaths and
//     the hexproof too.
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
	if a, b := d.returns > 0, o.returns > 0; a != b {
		// #7737: a returner goes first, so what it brings back drains.
		return a
	}
	if a, b := d.swells(), o.swells(); a != b {
		return b
	}
	if d.pays != o.pays {
		return o.pays
	}
	return d.value < o.value
}

// deathStopped reports whether creature c would not die if the bot
// sacrificed it, or its death would trigger nothing: an effect on it or on
// every creature this turn, or a static row that says whose creatures it
// stops (AbilityRowView.StopsDeaths: Rest in Peace, Kalitas, Hushbringer).
// The graveyard is its owner's and "a creature an opponent controls" its
// controller's, so either one counts.
func (st *state) deathStopped(c *protocol.CardView) bool {
	if len(st.view.ExileIfCreaturesDie) > 0 || len(c.ExiledIfItDies) > 0 {
		return true
	}
	for _, src := range st.bfCards() {
		for i := range src.AbilityRows {
			s := src.AbilityRows[i].StopsDeaths
			if s == nil || (s.NontokenOnly && c.IsToken) {
				continue
			}
			yours := c.Owner == src.Controller || c.Controller == src.Controller
			theirs := c.Owner != src.Controller || c.Controller != src.Controller
			if s.Whose == "all" || (s.Whose == "yours" && yours) || (s.Whose == "opponents" && theirs) {
				return true
			}
		}
	}
	return false
}

// seatShielded reports whether seat id can't be the target of the bot's
// drains: PlayerView.Keywords, the abilities the player has now from any
// source. A protection or hexproof narrower than every source counts too.
func (st *state) seatShielded(id string) bool {
	for i := range st.view.Seats {
		if s := &st.view.Seats[i]; s.ID == id {
			return slices.ContainsFunc(s.Keywords, func(k string) bool {
				return k == "shroud" || strings.HasPrefix(k, "hexproof") || strings.HasPrefix(k, "protection from ")
			})
		}
	}
	return false
}

// gainsOnAnyDeath reports whether seat id gains life when a creature of
// the bot's dies (Blood Artist).
func (st *state) gainsOnAnyDeath(id string) bool {
	for _, c := range st.bfCards() {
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
}

// sacLineOf is the drain line that sacrifices bodies in death order until
// it has killed the most seats it can. False when it kills none, or when
// the deaths would kill the bot first. A creature whose death would
// be stopped is not a body (drainBody.stopped).
func (p *Policy) sacLineOf(st *state, moves []legal.Move, b lethalBoard, bodies []drainBody) (sacLine, bool) {
	var opps []*SeatEval
	shielded := map[string]bool{}
	for _, o := range b.opps {
		if o.NoDamage || st.anyOnLife(o.ID, st.gainsOnAnyDeath) {
			continue
		}
		opps = append(opps, o)
		shielded[o.ID] = st.seatShielded(o.ID)
	}
	var best sacLine
	look := func(each, target, deaths int) {
		hit := func(o *SeatEval) int { return -deaths * st.sumOnLife(b.sacGains, o.ID) }
		reach := make([]*SeatEval, 0, len(opps))
		for _, o := range opps {
			if shielded[o.ID] && o.Life-hit(o)-each*st.eachLossOn(o.ID, true) > 0 {
				continue
			}
			reach = append(reach, o)
		}
		if plan := st.drainKills(reach, hit, each, target); plan.kills > best.plan.kills {
			best = sacLine{plan: plan, each: each, target: target, deaths: deaths}
		}
	}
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
	for _, c := range st.bfCards() {
		extra[c.Controller] += deathExtraTriggers(c)
	}
	for _, c := range st.bfCards() {
		if c.Controller != st.me {
			if st.sameLife(c.Controller, st.me) {
				continue // #9573: the teammate's drains
			}
			for _, r := range deathDrainRows(c) {
				if r.any {
					per += (r.each*st.eachLossOn(st.me, true) + r.target) * (1 + extra[c.Controller])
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
