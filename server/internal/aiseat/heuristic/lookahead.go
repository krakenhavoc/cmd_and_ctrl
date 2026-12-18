package heuristic

import (
	"context"
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lookahead.go: a one-turn-cycle lookahead over the heuristic's own
// board model, comparing like with like (#6642, Config.Lookahead).
//
// The S75 spike (#6642) took the LookaheadWidth best main-phase casts
// by today's price, played each one turn cycle forward (the crack-back
// at the bot, then the bot's next swing) and added the forecast's
// change to its price. It lost, because the forecast sees one channel,
// board combat: a creature or a removal pick changes it, a land, a
// rock, a draw or a drain does not, so the forecast was a bonus to any
// body over anything else. Today's price already prices each move's
// own channel, and the body's board value among them.
//
// This version only re-ranks moves the forecast can see against each
// other:
//
//   - Nothing is adjusted while a land drop is on offer: the land goes
//     first, and the forecast cannot see what the land enables.
//   - Only casts the forecast models (a creature, or removal its
//     declared purpose aims at an opposing permanent) are candidates,
//     and only when today's best cast is one of them. A move it does
//     not model is never pushed down by it.
//   - Each candidate's adjustment is its forecast less the forecast
//     of today's best cast, so the best cast's price is unchanged and
//     another candidate passes it only by leaving a better board a
//     turn later.
//
// The work is deterministic, never a wall clock, so lockstep tables
// replay: at most LookaheadWidth forecasts per decision, none on a
// battlefield bigger than LookaheadMaxCards.

// lookCand is one candidate the lookahead weighs.
type lookCand struct {
	index  int
	value  float64
	reason string
	move   legal.Move
}

// topCands is the width best of cands by value, best first, stable on
// enumeration order.
func topCands(cands []lookCand, width int) []lookCand {
	out := append([]lookCand(nil), cands...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].value > out[j].value })
	if len(out) > width {
		out = out[:width]
	}
	return out
}

// lookaheadOn reports whether this decision may look ahead.
func (p *Policy) lookaheadOn(st *state) bool {
	return p.cfg.Lookahead && p.cfg.LookaheadWidth > 1 && len(st.opps) > 0 && st.myEval != nil &&
		(p.cfg.LookaheadMaxCards <= 0 || len(st.view.Battlefield.Cards) <= p.cfg.LookaheadMaxCards)
}

// forecast is the one-turn-cycle value of the battlefield `cards`, with
// lifeDown taken off each opponent's life. crack adds the crack-back.
func (p *Policy) forecast(st *state, cards []protocol.CardView, lifeDown map[string]int, crack bool) float64 {
	ns := p.forecastState(st, cards)
	f := 0.0
	if crack {
		eq, k := p.crackBackThreat(ns, homeBlockers(ns))
		f -= p.crackCost(ns, eq, k)
	}
	var mine []*protocol.CardView
	for i := range cards {
		c := &cards[i]
		if c.Controller == st.me && isCreature(c) && !hasKeyword(c, "defender") && !hasRestriction(c, "cant_attack") && combatPower(c) > 0 {
			mine = append(mine, c)
		}
	}
	if len(mine) == 0 {
		return f
	}
	best := 0.0
	for _, o := range st.opps {
		life := o.Life - lifeDown[o.ID]
		if life <= 0 || o.Eliminated {
			continue
		}
		var blockers []*protocol.CardView
		for i := range cards {
			c := &cards[i]
			if c.Controller == o.ID && isCreature(c) {
				blockers = append(blockers, c) // untapped by then
			}
		}
		through := unblockedPower(ns, o.ID, mine, blockers)
		v := float64(min(through, life)) * p.cfg.DamageToOpponent * st.threatDamageScale(o.ID)
		if through >= life {
			v += p.cfg.NextKillBonus
		}
		best = max(best, v)
	}
	return f + p.cfg.LookaheadNextTurn*best
}

// forecastState is st with the battlefield `cards`.
func (p *Policy) forecastState(st *state, cards []protocol.CardView) *state {
	view := *st.view
	view.Battlefield.Cards = cards
	view.Battlefield.Count = len(cards)
	ns := *st
	ns.view = &view
	ns.bf = make(map[string]*protocol.CardView, len(cards))
	for i := range cards {
		ns.bf[cards[i].InstanceID] = &cards[i]
	}
	ns.attach = newAttachIndex(cards)
	ns.noBlock = nil
	return &ns
}

// copyCards is the battlefield as a slice the forecast may change.
func copyCards(st *state) []protocol.CardView {
	return append([]protocol.CardView(nil), st.view.Battlefield.Cards...)
}

func dropCards(cards []protocol.CardView, gone map[string]bool) []protocol.CardView {
	if len(gone) == 0 {
		return cards
	}
	out := cards[:0]
	for _, c := range cards {
		if !gone[c.InstanceID] {
			out = append(out, c)
		}
	}
	return out
}

// afterCast is the battlefield once cast move m resolves, as far as the
// forecast reads it: its creature on the battlefield, and each opposing
// permanent its declared purpose removes gone.
func (p *Policy) afterCast(st *state, m legal.Move) ([]protocol.CardView, bool) {
	if m.Kind != legal.KindCast {
		return nil, false
	}
	cp := decode[castParams](m.Params)
	card := st.mine[cp.InstanceID]
	if card == nil {
		card = st.graveyard[cp.InstanceID]
	}
	if card == nil && st.exile != nil {
		card = st.exile[cp.InstanceID]
	}
	if card == nil {
		return nil, false
	}
	cards := copyCards(st)
	changed := false
	if isCreature(card) {
		c := *card
		c.Controller = st.me
		c.Tapped = false
		c.SummoningSick = !hasKeyword(card, "haste")
		c.DamageMarked = 0
		cards = append(cards, c)
		changed = true
	}
	gone := map[string]bool{}
	for _, t := range spellTargets(card, cp) {
		tc := st.bf[t.ID]
		if tc == nil || tc.Controller == st.me || !removalPick(card, cp, t) {
			continue
		}
		if e := castEntryFor(card, cp, t); e != nil && (e.Damage > 0 || e.DamageIsX) {
			dmg := e.Damage
			if e.DamageIsX {
				dmg = cp.XValue
			}
			if !isCreature(tc) || !damageKills(card, tc, dmg) {
				continue
			}
		}
		gone[t.ID] = true
		changed = true
	}
	return dropCards(cards, gone), changed
}

// lookaheadCasts is the forecast's adjustment to the best modelled
// cast candidates of a main phase, by move index, relative to today's
// best cast. nil when today's best cast is not modelled.
func (p *Policy) lookaheadCasts(st *state, cands []lookCand) map[int]float64 {
	if !p.lookaheadOn(st) || len(cands) < 2 {
		return nil
	}
	top := topCands(cands, p.cfg.LookaheadWidth)
	fore := make([]float64, len(top))
	modelled := make([]bool, len(top))
	for k, c := range top {
		cards, ok := p.afterCast(st, c.move)
		if !ok {
			if k == 0 {
				return nil
			}
			continue
		}
		fore[k], modelled[k] = p.forecast(st, cards, nil, true), true
	}
	out := map[int]float64{}
	for k := 1; k < len(top); k++ {
		if !modelled[k] {
			continue
		}
		if d := p.cfg.LookaheadWeight * (fore[k] - fore[0]); d != 0 {
			out[top[k].index] = d
		}
	}
	return out
}

// lookaheadSurvival is what each modelled cast is worth by the deaths
// it takes out of the crack-back: CrackBackDeath for each opponent whose
// swing alone would kill the bot now and would not after the cast,
// shared among the opponents (crackCost's death part). Today's price
// prices a body by its board value, not by the lethal swing it stops,
// and nothing else changes that channel, so this compares across every
// kind of move. nil when no crack-back is lethal now.
func (p *Policy) lookaheadSurvival(st *state, cands []lookCand) map[int]float64 {
	if !p.cfg.LookaheadSurvival || !p.lookaheadOn(st) || len(cands) == 0 {
		return nil
	}
	_, now := p.crackBackThreat(st, homeBlockers(st))
	if now == 0 {
		return nil
	}
	out := map[int]float64{}
	for _, c := range topCands(cands, p.cfg.LookaheadWidth) {
		cards, ok := p.afterCast(st, c.move)
		if !ok {
			continue
		}
		ns := p.forecastState(st, cards)
		_, after := p.crackBackThreat(ns, homeBlockers(ns))
		if after < now {
			out[c.index] = p.cfg.CrackBackDeath * float64(now-after) / float64(max(len(st.opps), 1))
		}
	}
	return out
}

// lookaheadPrices is the forecast's adjustment, in the bot's own main
// phase, to the casts that clear the bar and are not held. nil when the
// lookahead does not apply or a land drop is on offer.
func (p *Policy) lookaheadPrices(ctx context.Context, st *state, moves []legal.Move, threshold float64, pre map[int]heldPick) map[int]float64 {
	if !st.sorcerySpeed || !p.lookaheadOn(st) {
		return nil
	}
	land := false
	for i := range moves {
		if moves[i].Kind == legal.KindLand {
			land = true
		}
	}
	var cands []lookCand
	for i := range moves {
		if i%16 == 0 && ctx.Err() != nil {
			return nil
		}
		if moves[i].Kind != legal.KindCast {
			continue
		}
		var v float64
		var reason string
		if pv, ok := pre[i]; ok {
			v, reason = pv.value, pv.reason
		} else {
			v, reason = p.valueOf(st, moves[i])
		}
		if v <= threshold || p.holdsRemoval(st, moves[i]) || p.holdsDraw(st, moves[i]) || p.holdsFlash(st, moves[i]) ||
			(p.cfg.SinkManaLast && p.manaSink(st, moves[i])) {
			continue
		}
		cands = append(cands, lookCand{index: i, value: v, reason: reason, move: moves[i]})
	}
	out := map[int]float64{}
	if !land {
		out = p.lookaheadCasts(st, cands)
		if out == nil {
			out = map[int]float64{}
		}
	}
	for i, d := range p.lookaheadSurvival(st, cands) {
		out[i] += d
	}
	return out
}
