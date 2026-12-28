package heuristic

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cycled_targets.go is the half of Config.PriceCycledPayoffs that #8753
// adds: a "when you cycle this card" trigger that targets, and one that
// pays its X as it resolves.
//
// #8705 let a cycling row declare what its trigger does, which a trigger
// with a target can't say there: what it is worth is its target. The
// server now names the trigger on the cycling row (`cycle_trigger`): its
// label, its own purpose and what it could take now. The bot already
// prices that trigger's pick when the prompt comes up, so the row is
// priced by asking the same question early: each legal target is priced as
// the answer to that prompt (valueOfChoice), and the best is what the
// cycling adds. The pick made later is then the pick priced here, while
// the board stays as it is.
//
//   - No legal target, or none at the announced X: the trigger does
//     nothing, and the card is worth its draw.
//   - "Up to one target" and "you may" are never worth less than nothing.
//   - A trigger that must take a target takes the least bad one, so one
//     whose only targets are the bot's own counts against the cycling.
//   - A trigger whose row declares nothing and whose text is not a plain
//     destroy adds nothing: its pick's price would be a guess.
//
// "With mana value X" and "up to X targets" read the cycling's X, so the
// bot also names the X values worth cycling for (cycleXs, legal's
// offer_hand_x.go): offered only the largest, Webstrike Elite with seven
// lands would cycle for X=5 past a three-mana artifact.
//
// Decree of Justice pays {X} as its trigger resolves, out of the mana the
// cycling leaves. Its row declares TokensCounted "paid_x", and the
// Soldiers are priced at that mana.

// tokensCountedPaidX is protocol.PurposeView.TokensCounted for "you may pay
// {X}. If you do, create X tokens" (game.TokenCountPaidX).
const tokensCountedPaidX = "paid_x"

// cycleXWaste is what each mana of the announced X that the trigger has no
// use for costs the cycling: a tie-break between two X values that do the
// same, not a price of mana.
const cycleXWaste = 0.01

// destroysUpToX is the wording of a destroy that takes up to X targets, for
// destroyOnlyLabel (Rampaging War Mammoth).
const destroysUpToX = "destroy up to x target "

// cycleTriggerValue is what the trigger that hand card `card`'s row sets
// off is worth when it is cycled for x.
func (p *Policy) cycleTriggerValue(st *state, card *protocol.CardView, row *protocol.ActivatedAbilityView, x int) float64 {
	if !p.cfg.PriceCycledPayoffs || card == nil || row == nil || row.CycleTrigger == nil ||
		row.Purpose != nil && row.Purpose.CycledPayoff {
		// A CycledPayoff row says it all itself (cycled_payoff.go).
		return 0
	}
	ct := row.CycleTrigger
	v, used := 0.0, 0
	if ct.Targets != nil {
		if !p.readsCyclePick(ct) {
			return 0
		}
		picked, taken, ok := p.cyclePicksValue(st, card, ct, x)
		if !ok {
			return -p.cycleXCost(ct, x, 0)
		}
		v, used = picked, usedX(ct, x, taken)
	}
	var ps purposeSet
	ps.add(ct.Purpose)
	if p.purposePriced(ps) {
		v += p.purposeValue(st, ps, x, nil, false)
	}
	if ct.May {
		v = max(v, 0)
	}
	return v - p.cycleXCost(ct, x, used)
}

// cycleXCost is what a cycling for x is charged when its trigger reads the
// X and only `used` of it buys something. The activation's own price counts
// SpellPerMana for each X (moves.go), so Webstrike Elite cycled for X=5 at
// an empty board was worth three more than its card.
func (p *Policy) cycleXCost(ct *protocol.CycleTriggerView, x, used int) float64 {
	if !triggerReadsX(ct) || x <= used {
		return 0
	}
	return (p.cfg.SpellPerMana + cycleXWaste) * float64(x-used)
}

// triggerReadsX reports a cycle trigger whose targets the cycling's X
// bounds or counts.
func triggerReadsX(ct *protocol.CycleTriggerView) bool {
	return ct != nil && ct.Targets != nil && (ct.Targets.CountFromX || ct.Targets.ManaValueEqualsX || ct.Targets.ManaValueAtMostX)
}

// usedX is how much of the cycling's x a trigger that takes `taken` targets
// needs: one for each of "up to X targets", all of a mana value.
func usedX(ct *protocol.CycleTriggerView, x, taken int) int {
	if ct.Targets.CountFromX || taken == 0 {
		return taken
	}
	return x
}

// readsCyclePick reports whether the bot can tell what the trigger does to
// its target: its row declares it, or its text destroys and no more.
func (p *Policy) readsCyclePick(ct *protocol.CycleTriggerView) bool {
	return ct.Purpose != nil && ct.Purpose.Targets != nil && len(*ct.Purpose.Targets) > 0 ||
		destroyOnlyLabel(p.cfg, ct.Label)
}

// cyclePicksValue is the price of the targets the trigger will take when
// the card is cycled for x, and how many it takes. ok is false when it has no
// legal target.
func (p *Policy) cyclePicksValue(st *state, card *protocol.CardView, ct *protocol.CycleTriggerView, x int) (v float64, taken int, ok bool) {
	lo, hi := ct.Targets.Min, ct.Targets.Max
	if ct.Targets.CountFromX {
		lo, hi = x, x
		if ct.Targets.UpToX {
			lo = 0
		}
		if x <= 0 {
			return 0, 0, false
		}
	}
	var refs []targetRef
	for _, id := range ct.Targets.Players {
		refs = append(refs, targetRef{Kind: "player", ID: id})
	}
	for _, id := range ct.Targets.Cards {
		mv, known := ct.Targets.ManaValues[id]
		if ct.Targets.ManaValueEqualsX && (!known || mv != x) || ct.Targets.ManaValueAtMostX && (!known || mv > x) {
			continue
		}
		refs = append(refs, targetRef{Kind: "card", ID: id})
	}
	if len(refs) == 0 || len(refs) < lo {
		return 0, 0, false
	}
	if hi <= 0 || hi > len(refs) {
		hi = len(refs)
	}
	prices := p.cyclePickPrices(st, card, ct, refs)
	slices.SortFunc(prices, func(a, b float64) int {
		switch {
		case a > b:
			return -1
		case a < b:
			return 1
		}
		return 0
	})
	for i, price := range prices[:hi] {
		if i >= lo && price <= 0 {
			break
		}
		v += price
		taken++
	}
	return v, taken, true
}

// cyclePickPrices prices each ref as the answer to the pick_target prompt
// the trigger will ask, on this board with the card in the graveyard, where
// it is by then (CR 702.29c). The state is put back as it was.
func (p *Policy) cyclePickPrices(st *state, card *protocol.CardView, ct *protocol.CycleTriggerView, refs []targetRef) []float64 {
	const id = "cycled"
	pt := *ct.Targets
	ch := &protocol.PendingChoiceView{
		ID: id, Kind: choicePickTarget, Chooser: st.me, Source: card.InstanceID, PickTarget: &pt,
		SharedTargetKey: card.Name + "|triggered|0|" + ct.Label + "|step0",
	}
	choices, window := st.choices, st.choiceWindow
	st.choices, st.choiceWindow = map[string]*protocol.PendingChoiceView{id: ch}, true
	st.graveyard[card.InstanceID] = card
	defer func() {
		st.choices, st.choiceWindow = choices, window
		delete(st.graveyard, card.InstanceID)
	}()
	out := make([]float64, len(refs))
	for i, t := range refs {
		params, err := json.Marshal(map[string]any{"choice_id": id, "target": map[string]string{"kind": t.Kind, "id": t.ID}})
		if err != nil {
			continue
		}
		out[i], _ = p.valueOfChoice(st, legal.Move{Type: legal.TypeResolveChoice, Kind: legal.KindChoice, Params: params})
		out[i] += p.lastingGrowth(st, ct, t)
	}
	return out
}

// lastingGrowth is what the counters a trigger declares it leaves on the
// bot's own creature t add to it. The prompt ranks its answers against
// each other and gives every one of them the same small price
// (lasting_pump.go says why); here the counters are weighed against a
// card.
func (p *Policy) lastingGrowth(st *state, ct *protocol.CycleTriggerView, t targetRef) float64 {
	c := st.bf[t.ID]
	if ct.Purpose == nil || ct.Purpose.Targets == nil || len(*ct.Purpose.Targets) != 1 || c == nil || c.Controller != st.me || !isCreature(c) {
		return 0
	}
	e := &(*ct.Purpose.Targets)[0]
	if e.Lasting != targetBenefit || e.UntilEndOfTurn != "" || e.Pump == nil {
		return 0
	}
	return st.w.CreatureValue(pumped(c, []*protocol.PurposeView{{Pump: e.Pump}})) - st.w.CreatureValue(c)
}

// cycleXs is the X values in lo..hi worth cycling card for: the smallest,
// for the card alone, and each at which its trigger does better than at
// every smaller X.
func (p *Policy) cycleXs(st *state, card *protocol.CardView, lo, hi int) []int {
	if !p.cfg.PriceCycledPayoffs || !p.cfg.PriceHandDiscardRows || card == nil || lo > hi {
		return nil
	}
	for i := range card.ZoneAbilities {
		row := &card.ZoneAbilities[i]
		if !row.DiscardSelf || !triggerReadsX(row.CycleTrigger) || !p.readsCyclePick(row.CycleTrigger) {
			continue
		}
		out, best := []int{lo}, 0.0
		for x := lo; x <= hi; x++ {
			if v, _, ok := p.cyclePicksValue(st, card, row.CycleTrigger, x); ok && v > best+planEpsilon {
				best = v
				if x != lo {
					out = append(out, x)
				}
			}
		}
		return out
	}
	return nil
}

// paidXTokens is pv with its tokens counted by the mana that paying for
// hand row `row` at x leaves, and that count to price it at; pv and x as
// they are for any other purpose.
func (p *Policy) paidXTokens(st *state, pv *protocol.PurposeView, row *protocol.ActivatedAbilityView, x int) (*protocol.PurposeView, int) {
	if pv == nil || pv.TokensCounted != tokensCountedPaidX {
		return pv, x
	}
	out := *pv
	out.TokensCounted = tokensCountedX
	units := st.manaAvailable(p.manaModel(st))
	left, ok := payMana(append([]manaUnit(nil), units...), parseManaCost(row.ManaCost, x), nil)
	if !ok {
		return &out, 0
	}
	n := len(left)
	for n > 0 && !canPay(left, manaCost{generic: n}) {
		n--
	}
	return &out, n
}

// declinesCycleTrigger reports whether the "you may" ch is asked for a
// cycle trigger of the bot's own whose chosen targets are worse than
// nothing: Deem Worthy's 2 damage with only the bot's creatures to take it.
// cycleTriggerValue counts such a trigger as nothing, so the bot says no.
func (p *Policy) declinesCycleTrigger(st *state, ch *protocol.PendingChoiceView) bool {
	if !p.cfg.PriceCycledPayoffs || ch == nil || ch.Kind != choiceTriggerPrompt || ch.Chooser != st.me {
		return false
	}
	src := st.graveyard[ch.Source]
	item := st.promptedOwnTrigger(ch)
	if src == nil || item == nil || len(item.Targets) == 0 || !st.cyclingOnStack(ch.Source) {
		return false
	}
	pu := triggerRowTargets(src, "|"+item.Label+"|")
	if pu == nil || len(*pu.Targets) != 1 {
		return false
	}
	targets := make([]targetRef, 0, len(item.Targets))
	for _, t := range item.Targets {
		targets = append(targets, targetRef{Kind: t.Kind, ID: t.ID})
	}
	entry := &(*pu.Targets)[0]
	v, priced := p.pricedTargetsValue(st, targets, func(targetRef) *protocol.TargetPurposeView { return entry }, nil, src)
	return priced && v < 0
}

// cyclingOnStack reports whether the bot's cycling ability of card id is on
// the stack. The trigger it set off goes on above it (CR 603.3), so it is
// still there when the trigger resolves.
func (st *state) cyclingOnStack(id string) bool {
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.SourceCardID == id && it.Controller == st.me && it.Kind == "activated" && strings.HasPrefix(strings.ToLower(it.Label), "cycling ") {
			return true
		}
	}
	return false
}
