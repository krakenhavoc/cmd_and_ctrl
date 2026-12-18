package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// engine_growth.go is Config.PriceEngineGrowth (#6658, #6719): an
// opposing engine that grows its controller's board a land at a time is
// priced, as a wipe or a removal target, with the growth it denies.
//
// The wipe price (sweepValue, ADR 0126 §4) and a removal target's price
// (cardTargetValue) see the board as it is now. Avenger of Zendikar and
// six 0/1 Plants are seven small bodies there, so in round 7's judged
// game (judged-d3615cc7-559-s3) Damnation priced 1.31 against Syr
// Konrad's 7.42, and the Plants became 1/2s, then 2/3s, with each land
// their controller played. The judge wanted Damnation then.
//
// The catalog now declares the growth: a landfall row's TeamCounters,
// the +1/+1 counters it puts on each creature of TeamSubtype its
// controller controls per land (Avenger 1 on each Plant). The growth a
// removal denies is those counters, priced like any +1/+1 counter
// (Power + Toughness), on the creatures that stop growing, over the
// lands growthLands expects their controller to play before the bot can
// answer it again:
//
//   - a sweep or a removal that takes the source stops every matching
//     creature growing;
//   - a sweep that takes the creatures but leaves the source stops the
//     ones it takes.
//
// A sweep adds the growth to what it takes from that controller, so it
// is weighed by ScoreEval like the rest of the board. A removal target
// adds the same ScoreEval weight of the growth to the permanent's value,
// before RemovalConfidence and the leader boost, so a spot removal of the
// source and a wipe that also takes the creatures compare in one unit.

// growthLands is how many lands an opponent is expected to play before
// the bot can answer its engine again. Two turns of land drops is
// landfall.go's horizon for the bot's own payoffs; a landfall deck
// plays more than one a turn (fetch lands, Harrow, Burnished Hart's
// two), so its two turns are taken as three lands. A counter stays, so
// what three lands grow is a floor on the board left standing.
const growthLands = 3

// teamCounterRows is the landfall rows of permanent c that put +1/+1
// counters on its controller's creatures.
func teamCounterRows(c *protocol.CardView) []*protocol.LandfallPayoffView {
	var out []*protocol.LandfallPayoffView
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.LandfallPayoff == nil {
			continue
		}
		if r.Purpose.LandfallPayoff.TeamCounters > 0 {
			out = append(out, r.Purpose.LandfallPayoff)
		}
	}
	return out
}

// growsUnder reports whether creature c is one a team-counter row of
// its controller's reaches.
func growsUnder(c *protocol.CardView, l *protocol.LandfallPayoffView) bool {
	if !isCreature(c) {
		return false
	}
	return l.TeamSubtype == "" || hasSubtypeWord(c, strings.ToLower(l.TeamSubtype))
}

// growthPerCreature is the value of the counters one row puts on one
// creature over growthLands lands.
func (st *state) growthPerCreature(l *protocol.LandfallPayoffView) float64 {
	return (st.w.Power + st.w.Toughness) * float64(l.TeamCounters*growthLands)
}

// engineGrowth is the growth removing opposing permanent c alone denies:
// for each of its team-counter rows, every creature of its controller's
// the row reaches. Zero for the bot's own permanents, with the knob off,
// and for a permanent that declares no growth.
func (st *state) engineGrowth(cfg Config, c *protocol.CardView) float64 {
	if !cfg.PriceEngineGrowth || c == nil || c.Controller == st.me {
		return 0
	}
	rows := teamCounterRows(c)
	if len(rows) == 0 {
		return 0
	}
	var v float64
	for _, l := range rows {
		n := 0
		for i := range st.view.Battlefield.Cards {
			o := &st.view.Battlefield.Cards[i]
			if o.Controller == c.Controller && growsUnder(o, l) {
				n++
			}
		}
		v += float64(n) * st.growthPerCreature(l)
	}
	return st.boardLossScore(c.Controller, v)
}

// boardLossScore is what taking `amount` off opponent id's board is
// worth through ScoreEval, the units a sweep's loss is priced in: the
// growth a removal denies weighs against the table as a wipe's does,
// not at its full size.
func (st *state) boardLossScore(id string, amount float64) float64 {
	e := st.evals[id]
	if amount <= 0 || e == nil || e.Eliminated {
		return 0
	}
	after := make(map[string]*SeatEval, len(st.evals))
	for k, v := range st.evals {
		after[k] = v
	}
	cp := *e
	cp.Board -= amount
	cp.Strength -= amount
	after[id] = &cp
	return st.w.ScoreEval(after, st.me) - st.w.ScoreEval(st.evals, st.me)
}

// sweepGrowth is the growth a sweep that removes share[id] of each
// permanent denies each opposing controller: a source it takes stops all
// of its creatures, one it leaves stops the creatures taken.
func (st *state) sweepGrowth(cfg Config, share map[string]float64) map[string]float64 {
	if !cfg.PriceEngineGrowth {
		return nil
	}
	var out map[string]float64
	cards := st.view.Battlefield.Cards
	for i := range cards {
		src := &cards[i]
		if src.Controller == st.me {
			continue
		}
		rows := teamCounterRows(src)
		if len(rows) == 0 {
			continue
		}
		s := share[src.InstanceID]
		for _, l := range rows {
			var v float64
			for j := range cards {
				o := &cards[j]
				if o.Controller != src.Controller || !growsUnder(o, l) {
					continue
				}
				// Stopped if it goes, or if its source goes.
				taken := share[o.InstanceID]
				v += (s + (1-s)*taken) * st.growthPerCreature(l)
			}
			if v > 0 {
				if out == nil {
					out = map[string]float64{}
				}
				out[src.Controller] += v
			}
		}
	}
	return out
}
