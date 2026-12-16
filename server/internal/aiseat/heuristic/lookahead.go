package heuristic

import (
	"context"
	"fmt"
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// lookahead.go: a one-turn-cycle lookahead over the heuristic's own
// board model (spike, #3615, Config.Lookahead).
//
// Today's prices are one step deep: a move is worth what it does now,
// plus a few hand-written forward terms (keepValue's crack-back,
// nextKillValue). The misses the judged positions still find are moves
// whose value shows a turn later: which creature to cast or keep home,
// which removal target, which seat to hit. The lookahead takes the top
// LookaheadWidth candidates by today's price, applies each to a copy of
// the view the way the heuristic's other forecasts do (attrition's
// afterWait and afterExchange), plays one turn cycle forward and adds
// LookaheadWeight times the difference between that position's forecast
// and the forecast with no move made:
//
//   - the crack-back: every opponent swings everything at the bot into
//     its untapped creatures (crackBackThreat, priced by crackCost);
//   - the bot's next swing: every creature it then has untaps and
//     attacks the seat it does most against, through that seat's whole
//     team (unblockedPower), at DamageToOpponent a point scaled by the
//     threat model, plus NextKillBonus when it is lethal, discounted by
//     LookaheadNextTurn for what the opponents do in between.
//
// An attack candidate leaves its attacker tapped (unless vigilant) and
// dead when the defender has a free kill on it, kills a blocker it
// trades with, and otherwise takes its power off the defender's life. A
// cast candidate puts its creature onto the battlefield and takes off
// each opposing permanent its declared purpose removes. For attacks the
// crack-back term is left to keepValue when AttackKeepsBlockers is on,
// so it is not counted twice.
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
	// atk and def are an attack candidate's attacker and seat.
	atk *protocol.CardView
	def string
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
	f := 0.0
	if crack {
		eq, k := p.crackBackThreat(&ns, homeBlockers(&ns))
		f -= p.crackCost(&ns, eq, k)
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
		through := unblockedPower(&ns, o.ID, mine, blockers)
		v := float64(min(through, life)) * p.cfg.DamageToOpponent * st.threatDamageScale(o.ID)
		if through >= life {
			v += p.cfg.NextKillBonus
		}
		best = max(best, v)
	}
	return f + p.cfg.LookaheadNextTurn*best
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

// afterAttack is the battlefield and the life lost once atk attacks def
// and the defender answers it the way that costs it least.
func (st *state) afterAttack(atk *protocol.CardView, def string) ([]protocol.CardView, map[string]int) {
	cards := copyCards(st)
	gone := map[string]bool{}
	down := map[string]int{}
	var free, trade *protocol.CardView
	for _, b := range defenderBlockers(st, def) {
		if !couldBlock(st, def, atk, b) {
			continue
		}
		if kills(b, atk) && !blockerDies(atk, b) {
			free = b
			break
		}
		if kills(b, atk) && st.w.CombatValue(b) <= st.w.CombatValue(atk) && (trade == nil || st.w.CombatValue(b) < st.w.CombatValue(trade)) {
			trade = b
		}
	}
	switch {
	case free != nil:
		gone[atk.InstanceID] = true
	case trade != nil:
		gone[atk.InstanceID] = true
		gone[trade.InstanceID] = true
	default:
		if !canBeBlockedAt(st, def, atk) {
			down[def] = combatPower(atk)
		}
	}
	for i := range cards {
		if cards[i].InstanceID == atk.InstanceID && !hasKeyword(atk, "vigilance") {
			cards[i].Tapped = true
			cards[i].AttackingTarget = def
		}
	}
	return dropCards(cards, gone), down
}

// lookaheadAttack re-ranks the best attack candidates by the forecast.
// ok is false when the lookahead does not apply; i < 0 then means no
// attack clears the bar.
func (p *Policy) lookaheadAttack(st *state, cands []lookCand) (aiseat.Decision, bool) {
	if !p.lookaheadOn(st) || len(cands) == 0 {
		return aiseat.Decision{}, false
	}
	crack := !p.cfg.AttackKeepsBlockers
	base := p.forecast(st, copyCards(st), nil, crack)
	top := topCands(cands, p.cfg.LookaheadWidth)
	best, bestVal, bestReason := -1, 0.0, ""
	for _, c := range top {
		v := c.value
		if c.atk != nil {
			cards, down := st.afterAttack(c.atk, c.def)
			v += p.cfg.LookaheadWeight * (p.forecast(st, cards, down, crack) - base)
		}
		if best < 0 || v > bestVal {
			best, bestVal, bestReason = c.index, v, c.reason
			if v != c.value {
				bestReason += fmt.Sprintf(" (lookahead %+.2f)", v-c.value)
			}
		}
	}
	if best >= 0 && bestVal > p.cfg.PassThreshold {
		return aiseat.Decision{Index: best, Reason: fmt.Sprintf("attack: %s (+%.2f)", bestReason, bestVal)}, true
	}
	return aiseat.Decision{}, true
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

// lookaheadCasts is the forecast's adjustment to the best cast
// candidates of a main phase, by move index.
func (p *Policy) lookaheadCasts(st *state, cands []lookCand) map[int]float64 {
	if !p.lookaheadOn(st) || len(cands) < 2 {
		return nil
	}
	base := p.forecast(st, copyCards(st), nil, true)
	out := map[int]float64{}
	for _, c := range topCands(cands, p.cfg.LookaheadWidth) {
		cards, ok := p.afterCast(st, c.move)
		if !ok {
			continue
		}
		if d := p.cfg.LookaheadWeight * (p.forecast(st, cards, nil, true) - base); d != 0 {
			out[c.index] = d
		}
	}
	return out
}

// pricedMove caches valueOf for decideGeneral's loop.
type pricedMove struct {
	v      float64
	reason string
	ok     bool
}

// lookaheadPrices prices the window's moves once and, in the bot's own
// main phase, returns the forecast's adjustment to the best casts that
// clear the bar. Both nil when the lookahead does not apply.
func (p *Policy) lookaheadPrices(ctx context.Context, st *state, moves []legal.Move, threshold float64) ([]pricedMove, map[int]float64) {
	if !st.sorcerySpeed || !p.lookaheadOn(st) {
		return nil, nil
	}
	priced := make([]pricedMove, len(moves))
	var cands []lookCand
	for i := range moves {
		if i%16 == 0 && ctx.Err() != nil {
			return nil, nil
		}
		if moves[i].Kind != legal.KindCast {
			continue
		}
		v, reason := p.valueOf(st, moves[i])
		priced[i] = pricedMove{v: v, reason: reason, ok: true}
		if v <= threshold || p.holdsRemoval(st, moves[i]) || p.holdsDraw(st, moves[i]) || (p.cfg.SinkManaLast && p.manaSink(st, moves[i])) {
			continue
		}
		cands = append(cands, lookCand{index: i, value: v, reason: reason, move: moves[i]})
	}
	return priced, p.lookaheadCasts(st, cands)
}
