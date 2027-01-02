package heuristic

import (
	"context"
	"fmt"
	"slices"

	"encoding/json"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// eot_draws.go is #6593's Config.HoldDrawsForEndStep: an instant that
// draws (Fact or Fiction, Pull from Tomorrow, Mystic Confluence's three
// draws) is cast in the end step before the bot's turn, not in its own
// main phase and not early in an opponent's turn.
//
// In 30 all-heuristic games on develop every cast of Fact or Fiction
// (3), Pull from Tomorrow (4) and Mystic Confluence (4) was made in the
// bot's own main phase, and Fact or Fiction was offered on an
// opponent's turn 0 times in 161 windows. The turn plan holds a draw
// instant that is one member of several (ADR 0136 §5), and HoldUpMana
// (holdup.go) holds one when keeping its mana open is worth more than
// what the mana develops. Neither holds the draw when it is the line's
// only cast: holding it and casting it then are priced the same, so the
// cast stands and the bot taps out at sorcery speed.
//
// They are not worth the same. Mana untapped in the bot's turn is still
// there in the end step before its next one (CR 502.3), so the cards
// arrive in time for its next turn either way. Cast in that end step,
// the mana stays open through every opponent's turn for whatever else
// in hand needs it (a counterspell, held removal, a shield), the draw
// sees what the opponents did first, and the cards drawn are not
// discarded to hand size in the bot's own cleanup. What the main-phase
// cast gains is only the cards it can still play this turn: a land when
// the land drop is open and the hand has none, or a spell paid with the
// mana left after the draw.
//
// So:
//
//   - In the bot's own main phase, a decision whose only cast this turn
//     is a draw instant passes instead, unless the land drop is open
//     with no land in hand, or the draw leaves eotDrawSpare mana or
//     more for what it finds. The pass is a hold, never a loss: the
//     card stays in hand and the mana stays open.
//   - In every other instant-speed window but the end step before the
//     bot's turn (and its own upkeep and draw step, where WaitForMain
//     already keeps it for the main phase), a draw instant is held like
//     hold_removal.go's removal: it is no candidate, and the bot passes
//     when nothing else clears the bar. An opponent's spell or trigger on
//     the stack is no reason to cast it: a draw answers nothing, and the
//     mana may still go to a counterspell or removal that does. ADR 0126
//     §5's leftover window casts the draw in the end step before the
//     bot's turn with whatever mana is left.

// Config.HoldSelectionForEndStep (#6593, round 13) holds card selection
// the same way. An instant that puts chosen cards into the bot's hand
// (Dig Through Time takes two of seven, Mystical Teachings and the
// other instant tutors find one) declares Tutors, not draws, so the
// hold above never saw it: in 24 all-heuristic games on the curated
// table with izzet-spellslinger, Dig Through Time was cast 9 times in
// the bot's own main phase and once in an opponent's. What it finds is
// worth the same in the end step before the bot's turn, and it chooses
// with what the opponents did in view. Delve pays a selection spell's
// cost from the graveyard, which is no reason to cast it now: the
// graveyard is still there in the end step.

// eotDrawSpare is the mana left after a draw instant that is worth
// casting it now for: the cheapest spell a drawn card is likely to be.
const eotDrawSpare = 2

// isEndStepDraw reports whether m casts an instant from hand that draws
// and picks no target: a cast held for the end step before the bot's
// turn (Config.HoldDrawsForEndStep). A modal cast is one only when the
// modes it announces draw and target nothing. A cast with a cost beyond
// its mana and the card (Unexpected Windfall's discard) is not one, nor
// a draw that also puts lands onto the battlefield: what they spend or
// make now is a reason of its own to cast them now.
func isEndStepDraw(cfg Config, st *state, m legal.Move) (*protocol.CardView, castParams, bool) {
	if m.Kind != legal.KindCast || !(planEligible(m) || cfg.HoldSelectionForEndStep && delveOnly(m)) {
		return nil, castParams{}, false
	}
	cp := decode[castParams](m.Params)
	if cp.FromZone != "" && cp.FromZone != "hand" {
		return nil, cp, false
	}
	card := st.castCard(cp)
	if card == nil || !isType(card, "instant") || isPermanentSpell(card) {
		return nil, cp, false
	}
	ps := castPurpose(card, cp)
	st.handLands(cfg, &ps, card)
	finds := ps.drawsAny() || cfg.HoldSelectionForEndStep && ps.tutors > 0
	if len(spellTargets(card, cp)) > 0 || !finds || ps.lands > 0 {
		return nil, cp, false
	}
	return card, cp, true
}

// delveOnly reports whether a cast's only cost beyond its mana is delve's
// graveyard exile: planEligible with the delve picks left out.
func delveOnly(m legal.Move) bool {
	if !paramsSet(m.Params, []string{"delve_ids"}) {
		return false
	}
	if c := m.Cost; c != nil {
		if c.Life > 0 || c.PhyrexianLife > 0 || c.Loyalty != 0 || len(c.Counters) > 0 || c.Hand > 0 || c.Energy > 0 || c.Exert {
			return false
		}
	}
	for _, k := range nonManaCastKeys {
		if k != "delve_ids" && paramsSet(m.Params, []string{k}) {
			return false
		}
	}
	return true
}

// holdsDraw reports whether m is a draw instant held for the end step
// before the bot's turn in an instant-speed window (see the file
// comment).
func (p *Policy) holdsDraw(st *state, m legal.Move) bool {
	if !p.cfg.HoldDrawsForEndStep || st.sorcerySpeed || st.beforeMyUntap || st.beforeMyMain {
		return false
	}
	if p.turnGrantEnds(st, m) || p.timingLockVoidsHold(st, m) {
		// #8253 (turn_grant_hold.go): its grant ends first. #10268
		// (timing_lock_hold.go): or an opponent's Teferi shuts the end step.
		return false
	}
	if p.lifeGainSave(st, m) {
		// #7087 (attacker_save.go): its life gain keeps the bot alive
		// through this combat; the end step would be too late.
		return false
	}
	if p.fatefulHourSave(st, m) {
		// #8286 (fateful_hour.go): it keeps the bot in the game this
		// turn; the end step may be too late.
		return false
	}
	_, _, ok := isEndStepDraw(p.cfg, st, m)
	return ok
}

// endStepDraw is the main-phase half: when the decision d, the line's
// only cast this turn, is a draw instant whose cards the bot could not
// play this turn, it returns a pass that holds it.
func (p *Policy) endStepDraw(ctx context.Context, st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	if !p.cfg.HoldDrawsForEndStep || !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) {
		return d, false
	}
	for _, pm := range plan {
		if !pm.Held && pm.Index != d.Index {
			return d, false
		}
	}
	m := moves[d.Index]
	card, cp, ok := isEndStepDraw(p.cfg, st, m)
	if !ok || p.castLosesMana(st, m) {
		return d, false
	}
	cost, ok := st.planCastCost(m, card, cp)
	if !ok {
		return d, false
	}
	open := st.manaAvailable(p.manaModel(st))
	left, ok := payMana(slices.Clone(open), cost, nil)
	if !ok {
		// #9922: a Treasure the draw would be paid with now is still
		// there in the end step before the bot's turn, so one-shot mana
		// counts toward the hold as lands and rocks do.
		open = append(open, st.oneShotUnits()...)
		left, ok = payMana(slices.Clone(open), cost, nil)
	}
	if !ok || p.drawPaysItself(st, card, cp, cost) {
		return d, false
	}
	// #9911 (eot_draw_answers.go): neither reason to draw now strands an
	// answer in hand.
	if (st.landDropFindable(moves) || len(left) >= eotDrawSpare) && !p.drawStrandsAnswer(st, card, open, left) {
		return d, false
	}
	pass := passOrDecline(moves)
	if pass < 0 {
		return d, false
	}
	if d2, ok := p.drawLadder(ctx, st, moves, card); ok {
		return d2, true
	}
	return aiseat.Decision{Index: pass, Reason: fmt.Sprintf("hold for the end step before my turn: %s (%s)", m.Label, d.Reason)}, true
}

// drawLadderRungs is how many of a held X draw's X values drawLadder
// prices: the one offered, and the rest spread evenly below it.
const drawLadderRungs = 8

// drawLadder is Config.EndStepDrawLadder (#6770). The enumerator offers
// an X spell at its largest X only, so an X draw enters the turn plan at
// that X: Pull from Tomorrow for 18 on twenty lands is worth more than a
// 6/6 for five alone, and the main phase held the draw and cast nothing,
// where the 6/6 and Pull from Tomorrow for 13 together are worth more
// than either. So the draw (card) at its offered X and at drawLadderRungs-1
// smaller ones, each priced as the move it would be (valueOf), is held
// as a reserve beside the best set of this turn's other casts that
// leaves it open (holdSet, as HoldUpMana weighs a hold), and when the
// best of those is worth more than the draw alone at its offered X by
// PassThreshold, the bot makes that set's first cast. The draw is still
// held: the next window offers it again, at the X the rest of the mana
// pays.
func (p *Policy) drawLadder(ctx context.Context, st *state, moves []legal.Move, card *protocol.CardView) (aiseat.Decision, bool) {
	vals := st.generalVals
	if !p.cfg.EndStepDrawLadder || len(vals) != len(moves) || ctx.Err() != nil {
		return aiseat.Decision{}, false
	}
	var devs []*planCandidate
	for _, c := range p.eligibleCasts(st, moves, vals) {
		if !sameCard(c.card, card) {
			devs = append(devs, c)
		}
	}
	if len(devs) == 0 {
		return aiseat.Decision{}, false
	}
	// The draw's offered move: the enumerator offers an X spell at its
	// largest X only.
	top := -1
	for i := range moves {
		c, cp, ok := isEndStepDraw(p.cfg, st, moves[i])
		if ok && sameCard(c, card) && vals[i] > p.cfg.PassThreshold &&
			(top < 0 || cp.XValue > decode[castParams](moves[top].Params).XValue) {
			top = i
		}
	}
	if top < 0 {
		return aiseat.Decision{}, false
	}
	c, cp, _ := isEndStepDraw(p.cfg, st, moves[top])
	cost, ok := st.planCastCost(moves[top], c, cp)
	if !ok {
		return aiseat.Decision{}, false
	}
	// #6770: the held draw's cards come in the end step before the
	// bot's turn (Config.EndStepDrawRoom).
	alone := p.endStepDrawValue(st, moves[top], vals[top])
	rungs := append([]drawRung{{moves[top], alone, cost, vals[top]}}, p.drawRungs(st, moves[top], c, cp, cost)...)
	base := st.manaAvailable(p.manaModel(st))
	var best holdChoice
	var bestRung drawRung
	for _, r := range rungs {
		if ctx.Err() != nil {
			return aiseat.Decision{}, false
		}
		hc := &planCandidate{index: -1, card: card, value: r.value, cost: r.cost, instant: true, annotated: true, class: 3, baseClass: 3}
		c, ok := p.holdSet(ctx, st, devs, hc, nil, base, nil)
		if ok && c.first != nil && (best.cands == nil || c.value > best.value) {
			best, bestRung = c, r
		}
	}
	if best.cands == nil || best.value <= alone+p.cfg.PassThreshold {
		return aiseat.Decision{}, false
	}
	return aiseat.Decision{Index: best.first.index, Reason: fmt.Sprintf("develop before the end-step draw: %s first, %s held (+%.2f over +%.2f alone)",
		best.first.card.Name, xLabel(bestRung.move), best.value, alone)}, true
}

// drawRung is a held X draw at one X: the move it would be, its price
// and its mana.
type drawRung struct {
	move  legal.Move
	value float64
	cost  manaCost
	// plain is the rung's price as cast now, before the end step's room.
	plain float64
}

// drawRungs are the smaller X values of an X draw offered as move m (its
// card, params and cost), drawLadderRungs-1 of them spread evenly below
// its X, each priced as the move it would be (valueOf), as drawn in the
// end step before the bot's turn under Config.EndStepDrawRoom. Rungs
// that do not clear PassThreshold are left out.
func (p *Policy) drawRungs(st *state, m legal.Move, card *protocol.CardView, cp castParams, cost manaCost) []drawRung {
	xs := strings.Count(strings.ToUpper(card.ManaCost), "{X}")
	if cp.XValue < 2 || xs == 0 || cost.generic < cp.XValue*xs {
		return nil
	}
	var out []drawRung
	for k := 1; k < drawLadderRungs; k++ {
		x := cp.XValue - k*cp.XValue/drawLadderRungs
		if x < 1 || x >= cp.XValue {
			continue
		}
		mx, ok := withXValue(m, x)
		if !ok {
			continue
		}
		plain, _ := p.valueOf(st, mx)
		v := p.endStepDrawValue(st, mx, plain)
		if v <= p.cfg.PassThreshold {
			continue
		}
		rc := cost
		rc.generic -= (cp.XValue - x) * xs
		out = append(out, drawRung{mx, v, rc, plain})
	}
	return out
}

// withXValue is cast move m announcing X=x instead, its stamped mana
// total cleared so the plan prices it from the printed cost.
func withXValue(m legal.Move, x int) (legal.Move, bool) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(m.Params, &obj); err != nil {
		return m, false
	}
	raw, err := json.Marshal(x)
	if err != nil {
		return m, false
	}
	obj["x_value"] = raw
	params, err := json.Marshal(obj)
	if err != nil {
		return m, false
	}
	m.Params = params
	if m.Cost != nil {
		c := *m.Cost
		c.Mana = ""
		m.Cost = &c
	}
	return m, true
}

// xLabel names a cast at its announced X.
func xLabel(m legal.Move) string {
	x := decode[castParams](m.Params).XValue
	if i := strings.Index(m.Label, " for X="); x > 0 && i >= 0 {
		return fmt.Sprintf("%s for X=%d", m.Label[:i], x)
	}
	return m.Label
}

// landDropFindable reports whether a card drawn now could be this turn's
// land drop: one is left and no land in hand is offered for it.
func (st *state) landDropFindable(moves []legal.Move) bool {
	if st.seat == nil || st.seat.LandsPlayedThisTurn >= st.seat.LandDropsPerTurn {
		return false
	}
	return indexOfKind(moves, legal.KindLand) < 0
}
