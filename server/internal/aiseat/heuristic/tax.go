package heuristic

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tax.go is ADR 0136's amendment of 2026-10-09: an opponent's tax
// against the plan (Config.PlanWeighTaxes).
//
// An opponent's Rhystic Study asks "pay {1}?" when the bot casts a
// spell, and Smothering Tithe asks "pay {2}?" when it draws. Both
// arrive between two of the plan's casts: the first member's cast or
// draw raises the prompt, and the plan's next member is cast in the
// window after it. The bot used to pay every such tax it could, and in
// run 1 of PR 4b that was the largest class of plan misses (28 of 52):
// the tax spent the mana the next member needed.
//
// Now, when paying would leave the plan's next member unpayable this
// turn and the bot could pay for that member if it declined, it weighs
// what the tax prevents against what the member is worth:
//
//   - What the tax prevents is read from the prompt's source, the
//     opponent's permanent: the triggered ability rows it declares
//     (ADR 0126 §6). A row's `draws` is a card for that opponent and
//     its `tokens` a token (a Treasure), priced by giftsValue, the
//     opposition weights' share of what that opponent gains: Hand per
//     card and TokenWeight per token. No new weight.
//   - What the member is worth is its price in the window that chose
//     the plan (valueOf).
//
// The bot declines when the member is worth more. In every other case,
// including a tax whose source declares nothing, it answers as before.
//
// A tax prompt offers only pay and decline (legal.choiceMoves), so the
// window that answers it cannot rebuild the plan. The policy remembers
// the members after the first from the window that chose the plan,
// for the rest of that phase, and that memory is all this file reads.
// It is the one part of the plan that is stored (ADR 0136 §3 says
// the plan itself never is).

// planTail is what the policy remembers of the plan it chose: the seat,
// turn and phase it was chosen in, and its members in order.
type planTail struct {
	seat    string
	turn    int
	phase   int
	members []plannedCast
}

// plannedCast is one remembered member: the card, the mana its cast
// charges, what it is worth, and the mana it adds once it resolves.
type plannedCast struct {
	id    string
	name  string
	cost  manaCost
	value float64
	adds  []manaSource
	held  bool
}

// notePlan remembers the plan decideGeneral chose in a sorcery-speed
// window of the bot's own turn, or forgets the last one when this
// window chose none. Other windows leave the memory as it is: the
// windows between two of the plan's casts are the ones it is for.
func (p *Policy) notePlan(st *state, moves []legal.Move, plan []aiseat.PlanMember) {
	if !p.cfg.PlanWeighTaxes || !st.sorcerySpeed {
		return
	}
	if len(plan) < 2 {
		p.tail = nil
		return
	}
	t := &planTail{seat: st.me, turn: st.view.Turn.Seq, phase: st.view.Turn.PhaseID}
	for _, pm := range plan {
		if pm.Index < 0 || pm.Index >= len(moves) {
			p.tail = nil
			return
		}
		m := moves[pm.Index]
		cp := decode[castParams](m.Params)
		card := st.castSource(cp.InstanceID)
		if card == nil {
			p.tail = nil
			return
		}
		cost, ok := st.planCastCost(m, card, cp)
		if !ok {
			p.tail = nil
			return
		}
		v, _ := p.valueOf(st, m)
		ps := castPurpose(card, cp)
		t.members = append(t.members, plannedCast{
			id: card.InstanceID, name: card.Name, cost: cost, value: v,
			adds: append(castAddsMana(card, ps, p.manaModel(st)), p.untappedEntryMana(st, card, ps)...),
			held: pm.Held,
		})
	}
	p.tail = t
}

// taxAgainstPlan answers an opponent's mana tax when paying it would
// leave the remembered plan's next member unpayable this turn. ok is
// false when the amendment has nothing to say, and the prompt is
// answered as before. decline is the answer, and why the reason.
func (p *Policy) taxAgainstPlan(st *state, ch *protocol.PendingChoiceView) (decline bool, why string, ok bool) {
	if !p.cfg.PlanWeighTaxes || ch == nil || ch.Kind != choicePayUnless || ch.Chooser != st.me ||
		ch.PayCost == "" || ch.PayCards != nil || len(ch.PayEither) > 0 || ch.PayEnergy != nil || ch.PayLife != nil || ch.PayDamage != nil || ch.PayNothing || ch.TapCost != nil || ch.PhyrexianSymbols > 0 {
		return false, "", false
	}
	var (
		owner string
		gift  giftAmounts
	)
	if o := ch.AnyPlayerOffer; o != nil {
		// ADR 0150 §6: an any-player offer is weighed the same way,
		// against what its source declares for the effect's
		// controller, who is not necessarily the source's controller
		// now (a spell has already gone to the graveyard).
		owner = o.Controller
		if owner == st.me || owner == "" {
			return false, "", false
		}
		g, found := offerGift(st.bf[ch.Source], st.graveyard[ch.Source])
		if !found {
			return false, "", false
		}
		gift = g
	} else {
		src := st.bf[ch.Source]
		if src == nil || src.Controller == st.me || src.Controller == "" {
			return false, "", false
		}
		if st.targetedByMe(src.InstanceID) {
			// Ward: the decline counters the bot's own spell, not a
			// gift the source's rows describe.
			return false, "", false
		}
		g, found := declineGift(src)
		if !found {
			return false, "", false
		}
		owner, gift = src.Controller, g
	}
	next := p.planMemberStrandedBy(st, parseManaCost(ch.PayCost, 0))
	if next == nil {
		return false, "", false
	}
	cost := -p.giftsValue(st, map[string]*giftAmounts{owner: &gift}, nil)
	what := "a card"
	if gift.draws == 0 {
		what = "a token"
	}
	if next.value > cost {
		return true, fmt.Sprintf("tax: keep the mana for %s (+%.2f) over %s for its owner (−%.2f)", next.name, next.value, what, cost), true
	}
	return false, fmt.Sprintf("tax: pay it; %s for its owner (−%.2f) outweighs %s (+%.2f)", what, cost, next.name, next.value), true
}

// planMemberStrandedBy is the remembered plan's next member when paying
// tax now would leave it unpayable this turn and declining would not, or
// nil. The next member is the first one still to cast, in hand or in the
// command zone and not held for the end step; the members before it that
// are still on the stack add their mana once they resolve.
func (p *Policy) planMemberStrandedBy(st *state, tax manaCost) *plannedCast {
	t := p.tail
	if t == nil || t.seat != st.me || t.turn != st.view.Turn.Seq || t.phase != st.view.Turn.PhaseID {
		return nil
	}
	var next *plannedCast
	var pending []manaSource
	for i := range t.members {
		m := &t.members[i]
		if st.mine[m.id] != nil {
			if !m.held {
				next = m
				break
			}
			continue
		}
		if st.onStack(m.id) {
			pending = append(pending, m.adds...)
		}
	}
	if next == nil {
		return nil
	}
	units := st.manaAvailable(p.manaModel(st))
	for _, a := range pending {
		units = addSource(units, a, next.cost.colored)
	}
	if _, payable := payMana(append([]manaUnit(nil), units...), next.cost, nil); !payable {
		return nil
	}
	rest, paid := payMana(append([]manaUnit(nil), units...), tax, next.cost.colored)
	if !paid {
		return nil
	}
	if _, still := payMana(rest, next.cost, nil); still {
		return nil
	}
	return next
}

// declineGift is what an opponent's permanent declares its triggered
// rows give its controller: the largest row's cards drawn and tokens
// made (ADR 0126 §6). False when no triggered row declares either. A row
// the source's own attack fires asks no tax (#8698): a ward {1} that Svyelun
// of Sea and Sky gives another Merfolk names Svyelun as its source, and
// declining it does not draw her attack's card.
func declineGift(src *protocol.CardView) (giftAmounts, bool) {
	var best giftAmounts
	found := false
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind != "triggered" || r.Purpose == nil || (r.Purpose.Draws <= 0 && r.Purpose.Tokens <= 0) || r.Purpose.Fires == "self_attacks" {
			continue
		}
		if !found || r.Purpose.Draws+r.Purpose.Tokens > best.draws+best.tokens {
			best = giftAmounts{draws: r.Purpose.Draws, tokens: r.Purpose.Tokens}
			found = true
		}
	}
	return best, found
}

// offerGift is what an any-player offer's source declares for its
// controller when nobody pays (ADR 0150 §6): a spell's own Purpose
// (Rhystic Tutor's tutor counts as a card) or, for a permanent, its
// largest triggered or activated row. False when it declares neither a
// card nor a token, and the offer is answered as any tax is.
func offerGift(onBattlefield, inGraveyard *protocol.CardView) (giftAmounts, bool) {
	var best giftAmounts
	found := false
	consider := func(pv *protocol.PurposeView) {
		if pv == nil {
			return
		}
		cards := pv.Draws + pv.Tutors
		if cards <= 0 && pv.Tokens <= 0 {
			return
		}
		if !found || cards+pv.Tokens > best.draws+best.tokens {
			best = giftAmounts{draws: cards, tokens: pv.Tokens}
			found = true
		}
	}
	if c := inGraveyard; c != nil && onBattlefield == nil {
		consider(c.Purpose)
	}
	if c := onBattlefield; c != nil {
		for i := range c.AbilityRows {
			if r := &c.AbilityRows[i]; r.Kind == "triggered" || r.Kind == "activated" {
				consider(r.Purpose)
			}
		}
	}
	return best, found
}

// onStack reports whether the card with this instance ID is a spell on
// the stack.
func (st *state) onStack(id string) bool {
	if st.stack[id] != nil {
		return true
	}
	for i := range st.view.StackItems {
		if st.view.StackItems[i].SourceCardID == id && st.view.StackItems[i].Kind == "spell" {
			return true
		}
	}
	return false
}

// targetedByMe reports whether a stack item the bot controls targets
// the permanent id: the shape of a ward prompt.
func (st *state) targetedByMe(id string) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me {
			continue
		}
		for _, t := range it.Targets {
			if t.ID == id {
				return true
			}
		}
	}
	return false
}

// taxManaPerCard is Config.TaxManaPerCard's default: two mana a card.
const taxManaPerCard = 2.0

// cardTax answers an opponent's mana tax whose decline only draws that
// opponent cards (#6713): its source declares draws and no tokens, as
// Mystic Remora's "draw unless that player pays {4}" does. A tax of more
// than TaxManaPerCard a card is declined: Remora's {4} ate the bot's
// turn in judged-aca8c89e-1875-s1 and judged-ebe19919-1252-s0 for one
// card of an opponent's. A cheaper one (Rhystic Study's {1}) is left to
// taxAgainstPlan and the default yes. ok is false when it has nothing
// to say.
func (p *Policy) cardTax(st *state, ch *protocol.PendingChoiceView) (decline bool, why string, ok bool) {
	if p.cfg.TaxManaPerCard <= 0 || ch == nil || ch.Kind != choicePayUnless || ch.Chooser != st.me || ch.AnyPlayerOffer != nil ||
		ch.PayCost == "" || ch.PayCards != nil || len(ch.PayEither) > 0 || ch.PayEnergy != nil || ch.PayLife != nil || ch.PayDamage != nil || ch.PayNothing || ch.TapCost != nil || ch.PhyrexianSymbols > 0 {
		return false, "", false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller == st.me || src.Controller == "" || st.targetedByMe(src.InstanceID) {
		return false, "", false
	}
	gift, found := declineGift(src)
	if !found || gift.tokens > 0 || gift.draws <= 0 {
		return false, "", false
	}
	mana := float64(manaValue(ch.PayCost, 0))
	if mana <= p.cfg.TaxManaPerCard*float64(gift.draws) {
		return false, "", false
	}
	return true, fmt.Sprintf("tax: {%d} is more than %d card(s) for an opponent are worth", int(mana), gift.draws), true
}

// promptLife matches the life half of a mana-and-life payment that only
// the question names ("pay {1} and 3 life", Ripples of Undeath).
var promptLife = regexp.MustCompile(`pay \{[^?]*\} and (\d+) life`)

// promptLifeCost is the life a pay_unless's question names beside its
// mana cost, or 0 (Config.ReadPromptLife, #6713).
func (p *Policy) promptLifeCost(ch *protocol.PendingChoiceView) int {
	if !p.cfg.ReadPromptLife || ch == nil || ch.PayLife != nil || ch.PayCost == "" {
		return 0
	}
	m := promptLife.FindStringSubmatch(strings.ToLower(ch.Reason))
	if m == nil {
		return 0
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0
	}
	return n
}
