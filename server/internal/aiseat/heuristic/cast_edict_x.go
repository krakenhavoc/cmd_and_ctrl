package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_edict_x.go is Config.PriceCastEdictX (#8951): Gluttonous Hellkite,
// {X}{X}{B}{R}{G}, "When you cast this spell, each player sacrifices X
// creatures. This creature enters with two +1/+1 counters on it for each
// creature sacrificed this way."
//
// judged110, seed 11000301: an Emperor-table bot cast it for X=2 twice, at
// +5.95 both times, the price of a bare 3/3 flying trampler. The price was
// the same whatever the X and whatever the board, so an X that took only
// its own team's creatures was as good to it.
//
// The row now declares EachPlayerSacrificesX and CountersPerSacrificed. A
// cast is priced by
//
//   - what each opponent gives up, its X cheapest creatures (edictValue: a
//     player with fewer gives up what it has);
//   - less the bot's own X cheapest (sacrificeCost) and, with TeamLosses,
//     each teammate's, priced as the opponents' are. The Hellkite is on the
//     stack as the trigger resolves, so it is never one of them;
//   - the body it enters with, the counters of every creature that goes.
//
// The enumerator announces the largest X the mana pays. Like a steal
// bounded by X (enter_steal_x.go), the bot names each X worth more than
// every smaller one (Policy.XOffer), and an X that takes nothing more than
// a smaller one is charged the same tie-break.

// castEdictX is the row of c whose cast trigger makes each player
// sacrifice X creatures, nil without one or with the switch off.
func (p *Policy) castEdictX(c *protocol.CardView) *protocol.PurposeView {
	if !p.cfg.PriceCastEdictX || c == nil || c.Unimplemented || !isCreature(c) {
		return nil
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.EachPlayerSacrificesX == "creature" {
			return r.Purpose
		}
	}
	return nil
}

// castEdictXCounters is how many +1/+1 counters c enters with when it is
// cast for x: so many for each creature the trigger takes, whoever's.
func (p *Policy) castEdictXCounters(st *state, c *protocol.CardView, x int) int {
	pp := p.castEdictX(c)
	if pp == nil || x <= 0 {
		return 0
	}
	held := map[string]int{}
	for _, b := range st.bfCards() {
		if isCreature(b) {
			held[b.Controller]++
		}
	}
	n := 0
	for _, h := range held {
		n += min(h, x)
	}
	return n * pp.CountersPerSacrificed
}

// castEdictXValue is what c's cast trigger takes from the opponents at x,
// less what it takes from the bot and its teammates.
func (p *Policy) castEdictXValue(st *state, c *protocol.CardView, x int) float64 {
	if x <= 0 || p.castEdictX(c) == nil {
		return 0
	}
	v := st.edictValue(x)
	type own struct {
		id   string
		cost float64
	}
	var mine []own
	mates := map[string][]float64{}
	for _, b := range st.bfCards() {
		id := b.InstanceID
		switch {
		case !isCreature(b):
		case b.Controller == st.me:
			mine = append(mine, own{id, p.sacrificeCost(st, []string{id})})
		case p.teamLossSeat(st, b.Controller):
			mates[b.Controller] = append(mates[b.Controller], st.w.CombatValue(b))
		}
	}
	sort.Slice(mine, func(i, j int) bool {
		if mine[i].cost != mine[j].cost {
			return mine[i].cost < mine[j].cost
		}
		return mine[i].id < mine[j].id
	})
	for _, o := range mine[:min(x, len(mine))] {
		v -= o.cost
	}
	// In seat order: a sum of floats depends on its order, a map's is random.
	for i := range st.view.Seats {
		vals := mates[st.view.Seats[i].ID]
		sort.Float64s(vals)
		for _, l := range vals[:min(x, len(vals))] {
			v -= l
		}
	}
	return v
}

// castEdictXIdle reports whether c's cast trigger takes nothing from an
// opponent at x > 0. Such an X gives up a later one as X=0 does
// (idle_enters.go); charged at X=0 alone, that made an X that took only the
// bot's own creatures the cheaper cast.
func (p *Policy) castEdictXIdle(st *state, c *protocol.CardView, x int) bool {
	return p.castEdictX(c) != nil && st.edictValue(x) == 0
}

// castEdictXWorth is all that depends on x in the price of casting c.
func (p *Policy) castEdictXWorth(st *state, c *protocol.CardView, x int) float64 {
	body := *c
	n := p.castEdictXCounters(st, c, x)
	body.Power += n
	body.Toughness += n
	return st.w.permanentValue(&body)*st.w.SickCreature + p.castEdictXValue(st, c, x)
}

// castEdictXs is the X values in lo..hi at which casting c is worth more
// than at every smaller X in the range, ascending: lo always.
func (p *Policy) castEdictXs(st *state, c *protocol.CardView, lo, hi int) []int {
	if lo > hi || p.castEdictX(c) == nil {
		return nil
	}
	most := 0
	held := map[string]int{}
	for _, b := range st.bfCards() {
		if isCreature(b) {
			held[b.Controller]++
			most = max(most, held[b.Controller])
		}
	}
	out := []int{lo}
	best := p.castEdictXWorth(st, c, lo)
	// Past the largest board an X takes nothing more.
	for x := lo + 1; x <= min(hi, most); x++ {
		if v := p.castEdictXWorth(st, c, x); v > best+planEpsilon {
			best, out = v, append(out, x)
		}
	}
	return out
}

// castEdictXWaste is the charge on cast m of c for the X it announces past
// the largest that takes more than a smaller one. Zero when m's X is not
// open.
func (p *Policy) castEdictXWaste(st *state, m legal.Move, c *protocol.CardView, x int) float64 {
	if x <= 0 || m.Value == nil || m.Value.Kind != legal.ValueX || m.Value.Min == nil {
		return 0
	}
	xs := p.castEdictXs(st, c, *m.Value.Min, x)
	if len(xs) == 0 {
		return 0
	}
	return stealXWasteWeight * float64(x-xs[len(xs)-1])
}
