package heuristic

import (
	"context"
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// taxed_swing_hold.go is Config.HoldTaxedSwingMana (#7210): heads-up
// behind an attack tax (CR 508.1h), the bot's first main phase does not
// spend the mana of a swing that is worth more than the spend, though the
// swing does not kill. The owner's decision of 2026-12-23: only when the
// taxed seat is the last opponent. A swing that kills is
// HoldTaxedKillMana's (taxed_kill_hold.go), at any number of opponents.
//
// The rule compares two whole turns, each an attack plus what the mana
// casts:
//
//   - SPEND FIRST: the line the window starts (the plan's casts, or the
//     one move) at its price, the attack the mana left then pays for, and
//     the best set of the other casts the rest of it pays for.
//   - ATTACK FIRST: the attack all the untapped mana pays for, and the
//     best set of casts, or the best activation, its leftover pays for in
//     the second main phase.
//
// The attack is the one decideAttack itself would declare (the dry run
// of attack_dry_run.go, with the mana left as its tax budget), so
// what the bot keeps home, and a creature not worth its tax, are out of
// it. Each attacker is priced as decideAttack prices it, but without
// AttackTaxPenalty (a flat stand-in for what the tax's mana could have
// bought, which is counted itself here) and without LethalBonus, since
// this swing does not kill. The casts are the turn plan's prices and its
// set search. The bot attacks first when that turn is worth more by
// PassThreshold.
//
// So a spend that fits beside the tax, or that waits at no loss, decides
// nothing: the first leaves the attack as it is, the second is in both
// turns. A creature with haste is on the board of the spend-first attack.
// A spend whose help to the swing is not in its own price is not held at
// all: a cast that pumps the team or an attacker, stops or removes
// blockers or amplifies damage (the kill search's reading, killPieceOf),
// an Aura, a permanent whose static row reads as a pump, a grant or a
// rule on attacks, a permanent that untaps lands (Peregrine Drake pays
// for itself), a sweep, and anything that picks a permanent of the
// opponent's (it may be the tax itself, or an enchantment Sphere of
// Safety counts).

// holdTaxedSwingMana is the move that replaces d, a spend in the bot's
// precombat main phase worth less than the taxed attack it prevents, and
// whether there is one.
func (p *Policy) holdTaxedSwingMana(ctx context.Context, st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	if !p.cfg.HoldTaxedSwingMana || !p.cfg.KillPaysAttackTax || st.view == nil || !st.myTurn || !st.sorcerySpeed ||
		st.step != "precombat_main" || len(st.opps) != 1 || d.Index < 0 || d.Index >= len(moves) ||
		len(st.generalVals) != len(moves) || ctx.Err() != nil {
		return d, false
	}
	def := st.opps[0]
	tax, known := st.seatAttackTax(def.ID)
	if !known || tax <= 0 || def.NoDamage {
		return d, false
	}
	base := st.manaAvailable(p.manaModel(st))
	if len(base) < tax {
		return d, false
	}
	if spend, _, ok := p.moveManaSpend(st, moves[d.Index]); !ok || spend <= 0 {
		return d, false
	}
	b := p.lethalBoardOf(st)
	if b.baseHits[def.ID] >= def.Life {
		// The kill is HoldTaxedKillMana's.
		return d, false
	}
	line := []int{d.Index}
	for _, pm := range plan {
		if !pm.Held && pm.Index >= 0 && pm.Index < len(moves) && pm.Index != d.Index {
			line = append(line, pm.Index)
		}
	}
	for _, i := range line {
		if p.helpsSwing(st, i, moves[i], b) {
			return d, false
		}
	}
	cands, lineVal, ok := p.lineCandidates(st, moves, st.generalVals, line)
	if !ok || len(cands) != len(line) {
		return d, false
	}
	left := append([]manaUnit(nil), base...)
	board := *st.view
	for _, c := range cands {
		if left, ok = payMana(left, c.cost, nil); !ok {
			return d, false
		}
		for _, a := range c.adds {
			left = addSource(left, a, nil)
		}
		if c.card != nil && isCreature(c.card) && hasKeyword(c.card, "haste") {
			body := *c.card
			body.Controller = st.me
			body.Tapped, body.SummoningSick, body.AttackingTarget = false, false, ""
			board.Battlefield.Cards = append(append([]protocol.CardView(nil), board.Battlefield.Cards...), body)
		}
	}
	sent, swing := p.pricedAttack(st, *st.view, len(base))
	if len(sent) == 0 {
		return d, false
	}
	sentAfter, swingAfter := p.pricedAttack(st, board, len(left))
	if swing <= swingAfter {
		return d, false
	}
	later := p.restOfTurn(ctx, st, moves, base, len(sent)*tax, nil)
	first := swing + later
	now := lineVal + swingAfter + p.restOfTurn(ctx, st, moves, left, len(sentAfter)*tax, line)
	if ctx.Err() != nil || first <= now+p.cfg.PassThreshold {
		return d, false
	}
	return p.landOrCombat(st, moves, d, fmt.Sprintf(
		"attack first: %d attackers through the attack tax (+%.2f, then +%.2f) over spending %d of the %d mana (+%.2f, %d attackers): %s waits",
		len(sent), swing, later, len(base)-len(left), len(base), now, len(sentAfter), moves[d.Index].Label))
}

// pricedAttack is the attack decideAttack would declare from view with
// spare mana for its taxes, and what its attackers are worth together.
func (p *Policy) pricedAttack(st *state, view protocol.GameView, spare int) (map[string]string, float64) {
	var total float64
	sent := p.dryRunAttack(st, view, spare, func(q *Policy, qs *state, moves []legal.Move, ap attackParams) {
		atk, def := qs.bf[ap.Attacker], qs.evals[ap.Target]
		if atk == nil || def == nil {
			return
		}
		declared, power := declaredAgainst(qs, ap.Target, q.cfg.FocusNeedsValue)
		v, reason := q.attackValue(qs, atk, def, declared, power)
		if reason == "lethal, unblockable" {
			// The swing does not kill past its blockers
			// (holdTaxedSwingMana asked first): what is left is damage.
			v -= q.cfg.LethalBonus
		}
		v += q.hitTriggerValue(qs, atk, reason) + q.attackTriggerValue(qs, atk)
		crown, _ := q.crownStealValue(qs, atk, def, reason)
		var available []*protocol.CardView
		for i := range moves {
			if plainAttack(moves[i]) {
				if c := qs.bf[decode[attackParams](moves[i].Params).Attacker]; c != nil {
					available = append(available, c)
				}
			}
		}
		next, _ := q.nextKillValue(qs, atk, def, available)
		v += crown + next
		if q.cfg.AttackKeepsBlockers {
			v -= q.keepValue(qs, homeBlockers(qs), atk)
		}
		total += v - q.castManaCost(qs, []*protocol.CardView{atk})
	})
	return sent, total
}

// restOfTurn is what the mana in base is worth after tax of it pays for
// an attack: the best set of the casts on offer it pays for, or the best
// single activation. The moves in used, and the cards and sources they
// use, are left out.
func (p *Policy) restOfTurn(ctx context.Context, st *state, moves []legal.Move, base []manaUnit, tax int, used []int) float64 {
	units, ok := payMana(append([]manaUnit(nil), base...), manaCost{generic: tax}, nil)
	if !ok || len(units) == 0 {
		return 0
	}
	gone := map[string]bool{}
	for _, i := range used {
		gone[moveSource(moves[i])] = true
	}
	var casts []*planCandidate
	for _, c := range p.eligibleCasts(st, moves, st.generalVals) {
		if !gone[c.card.InstanceID] {
			casts = append(casts, c)
		}
	}
	best := max(p.fullSetValue(ctx, st, casts, units), 0)
	for i := range moves {
		if moves[i].Kind != legal.KindActivate || st.generalVals[i] <= best || gone[moveSource(moves[i])] {
			continue
		}
		if cost, ok := p.lineActivationCost(st, moves[i]); ok && canPay(units, cost) {
			best = st.generalVals[i]
		}
	}
	return best
}

// moveSource is the card a cast casts, or an activation's source.
func moveSource(m legal.Move) string {
	switch m.Kind {
	case legal.KindCast:
		return decode[castParams](m.Params).InstanceID
	case legal.KindActivate:
		return decode[activateParams](m.Params).SourceCardID
	}
	return ""
}

// helpsSwing reports whether move m may make this turn's attack better in
// a way its price and the dry run do not show, or gives its mana back (see the file comment).
func (p *Policy) helpsSwing(st *state, index int, m legal.Move, b lethalBoard) bool {
	switch m.Kind {
	case legal.KindCast:
		cp := decode[castParams](m.Params)
		card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
		if card == nil || isType(card, "aura") || p.picksOpposing(st, cp.Targets) {
			return true
		}
		for _, r := range card.AbilityRows {
			l := strings.ToLower(r.Label)
			if strings.Contains(l, "untap ") && strings.Contains(l, "land") {
				return true
			}
			if r.Kind != "static" {
				continue
			}
			for _, w := range []string{"+", "haste", "block", "attack", "damage", "have ", "gain "} {
				if strings.Contains(l, w) {
					return true
				}
			}
		}
		for _, pv := range castPurposeViews(card, cp) {
			if pv.Sweep != nil {
				return true
			}
		}
		cost, ok := st.planCastCost(m, card, cp)
		if !ok {
			return true
		}
		k := p.killPieceOf(st, index, m, card, cp, cost, b)
		return k != nil && (k.pump != nil || len(k.targetPump) > 0 || k.noBlocks || len(k.removes) > 0 || k.amp != nil)
	case legal.KindActivate:
		cp := decode[activateParams](m.Params)
		if p.picksOpposing(st, cp.Targets) {
			return true
		}
		if src := st.bf[cp.SourceCardID]; src != nil {
			row := rowAt(src, cp.AbilityIndex)
			return row != nil && row.Purpose != nil && row.Purpose.Sweep != nil
		}
	}
	return false
}

// picksOpposing reports whether a target is a permanent the bot does not
// control.
func (p *Policy) picksOpposing(st *state, targets []targetRef) bool {
	for _, t := range targets {
		if c := st.bf[t.ID]; t.Kind != "player" && c != nil && c.Controller != st.me {
			return true
		}
	}
	return false
}
