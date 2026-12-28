package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// may_pay_draw.go is Config.PriceUpkeepDraws (#7617): "you may pay {2} to
// draw a card", asked before the bot's first main phase by its own permanent,
// is weighed against the casts the mana would make.
//
// upkeep_cost.go reads every mana prompt the bot's own permanent asks in its
// upkeep as a cumulative upkeep: refusing loses the permanent. Ghostly
// Pilferer's draw, which it asks as it untaps, was therefore paid to "keep" a
// Pilferer nothing threatened, and the casts it cost were read from the hand
// alone. With six mana after the land drop the bot paid {2} and could not
// cast its five-mana commander (judged-1863c718-730-s0).
//
// The prompt now says how many cards its payment draws when that is all it
// does (AcceptDraws, effects.MayPay with MayPayDrawACard). Refusing it loses
// the cards and no more (drawsValue, so a full hand and an opponent's draw
// punisher count).
// The casts are the main phase's own (mainPhaseCandidates), the commander
// included: here the mana buys a commander or a card, and a card is not what
// a commander stands in for. taxBeforeMain leaves the commander out for a
// reason of its own (tax_main_phase.go) and is not changed.

// upkeepDrawAnswer answers a "pay mana to draw" of the bot's own before its
// first main phase. ok is false when it has nothing to say.
func (p *Policy) upkeepDrawAnswer(st *state, ch *protocol.PendingChoiceView) (decline bool, why string, ok bool) {
	if !p.cfg.PriceUpkeepDraws || ch == nil || ch.Kind != choicePayUnless || ch.Chooser != st.me ||
		ch.AcceptDraws <= 0 || ch.PayCost == "" || ch.PayCards != nil || len(ch.PayEither) > 0 || ch.PayEnergy != nil || ch.PayLife != nil ||
		ch.PayDamage != nil || ch.PayNothing || ch.TapCost != nil || ch.PhyrexianSymbols > 0 || ch.AnyPlayerOffer != nil {
		return false, "", false
	}
	if !st.myTurn || !beforeMainStep(st.step) {
		return false, "", false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return false, "", false
	}
	without, with, paid := p.mainPhaseCastsWithCommander(st, parseManaCost(ch.PayCost, 0))
	if !paid {
		return false, "", false
	}
	cards := p.drawsValue(st, float64(ch.AcceptDraws), nil)
	lost := without - with
	why = fmt.Sprintf("may pay to draw: this turn's casts lose %.2f, the draw is worth %.2f", lost, cards)
	return lost > cards, why, true
}

// mainPhaseCastsWithCommander is mainPhaseCasts with the command zone's
// casts among the ones the mana can make.
func (p *Policy) mainPhaseCastsWithCommander(st *state, tax manaCost) (without, with float64, paid bool) {
	ms := p.mainPhaseState(st)
	if ms == nil || ms.seat == nil {
		return 0, 0, false
	}
	now := ms.manaAvailable(p.manaModel(ms))
	cands := p.mainPhaseCandidates(ms, len(now))
	for i := range ms.seat.Command.Cards {
		c := &ms.seat.Command.Cards[i]
		if isLand(c) || c.ManaCost == "" {
			continue
		}
		cp := castParams{InstanceID: c.InstanceID, FromZone: "command"}
		m, ok := castMoveOf(c, cp)
		if !ok {
			continue
		}
		cost, ok := ms.planCastCost(m, c, cp)
		if !ok {
			continue
		}
		if v, vm, ok := p.mainPhaseCastValue(ms, c, cp); ok && v > 0 {
			cands = append(cands, &planCandidate{index: -1, move: vm, card: c, cost: cost, value: v})
		}
	}
	cands = p.rankCandidates(ms, cands)
	var later []manaUnit
	for _, c := range cands {
		later = append(later, c.cost.colored...)
	}
	rest, ok := payMana(append([]manaUnit(nil), now...), tax, later)
	if !ok {
		return 0, 0, false
	}
	if u, ok := ms.landDropUnit(); ok {
		now, rest = append(now, u), append(rest, u)
	}
	return p.castSetValue(ms, cands, now), p.castSetValue(ms, cands, rest), true
}

// ownDrawAgainstPlan is Config.OwnDrawKeepsMana (#9579): the bot's own
// "you may pay {1}. If you do, draw a card" asked between two of its
// plan's casts (Mentor of the Meek as a creature enters, Lifecrafter's
// Bestiary as one is cast). taxAgainstPlan weighs only an opponent's tax,
// so the bot paid every such draw it could and the plan's next member,
// which the mana was set aside for, was left in hand. Now, when paying
// would leave that member unpayable this turn and declining would not,
// the draw is declined if the member is worth more than the cards
// (drawsValue). ok is false when it has nothing to say.
func (p *Policy) ownDrawAgainstPlan(st *state, ch *protocol.PendingChoiceView) (decline bool, why string, ok bool) {
	if !p.cfg.OwnDrawKeepsMana || !ownManaDraw(st, ch) {
		return false, "", false
	}
	next := p.planMemberStrandedBy(st, parseManaCost(ch.PayCost, 0))
	if next == nil {
		return false, "", false
	}
	cards := p.drawsValue(st, float64(ch.AcceptDraws), nil)
	if next.value > cards {
		return true, fmt.Sprintf("may pay to draw: keep the mana for %s (+%.2f) over the draw (+%.2f)", next.name, next.value, cards), true
	}
	return false, fmt.Sprintf("may pay to draw: the draw (+%.2f) is worth more than %s (+%.2f)", cards, next.name, next.value), true
}

// ownDrawAgainstHeld is Config.OwnDrawKeepsMana's other half (#9579): the
// bot's own "you may pay {1}. If you do, draw a card" on a turn not its own
// (Mind's Eye as an opponent draws) when paying would leave a card its last
// window held uncastable. taxAgainstHeld weighs only an opponent's tax. The
// draw is declined when the held card's share (holdRemovalShare) is worth
// more than the cards. ok is false when it has nothing to say.
func (p *Policy) ownDrawAgainstHeld(st *state, ch *protocol.PendingChoiceView) (decline bool, why string, ok bool) {
	if !p.cfg.OwnDrawKeepsMana || !p.cfg.InstantKeepsHeldMana || st.beforeMyUntap || st.isActive(st.me) || !ownManaDraw(st, ch) {
		return false, "", false
	}
	cards := p.drawsValue(st, float64(ch.AcceptDraws), nil)
	if name, keep, ok := p.heldStrandedBy(st, parseManaCost(ch.PayCost, 0), cards); ok {
		return true, fmt.Sprintf("may pay to draw: keep the mana for %s held (+%.2f) over the draw (+%.2f)", name, keep, cards), true
	}
	return false, "", false
}

// ownManaDraw reports whether ch is the bot's own "pay mana to draw": a
// pay_unless of a permanent it controls whose payment only draws
// (AcceptDraws) and costs mana and nothing else.
func ownManaDraw(st *state, ch *protocol.PendingChoiceView) bool {
	if ch == nil || ch.Kind != choicePayUnless || ch.Chooser != st.me ||
		ch.AcceptDraws <= 0 || ch.PayCost == "" || ch.PayCards != nil || len(ch.PayEither) > 0 || ch.PayEnergy != nil || ch.PayLife != nil ||
		ch.PayDamage != nil || ch.PayNothing || ch.TapCost != nil || ch.PhyrexianSymbols > 0 || ch.AnyPlayerOffer != nil {
		return false
	}
	src := st.bf[ch.Source]
	return src != nil && src.Controller == st.me
}
