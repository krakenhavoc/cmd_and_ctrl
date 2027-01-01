package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_spend.go is two switches about the mana a held card keeps open
// being spent on something else first.
//
// Config.HoldUpChargesRows (#7083). holdUp (holdup.go) keeps an
// instant's mana open, and it asks whether the line the window would
// start leaves that mana. An activation whose move carries no stamped
// cost (a Class level, Lion Sash's {W}) was left out of that line as
// free, so a "mana sink last" activation tapped the lands a held Riot
// Control needed (54001 A T13) and Teferi's Protection's (55202 B T9),
// and in both games the seat died with the shield in hand. With the
// switch on, the line charges such an activation its row's mana cost, as
// sinkCost reads it for #6770's guard. And that guard (sink_hold.go),
// which covered only held removal, draws and flash creatures, also keeps
// a shield's or a counterspell's mana (holdCards' reactive kinds) when
// the sink is worth less than the hold.
//
// Config.InstantKeepsHeldMana (#7084). At instant speed a cast or an
// activation that would leave instant removal held for an opponent's
// turn (hold_removal.go) uncastable waits, unless it is worth more than
// holdRemovalShare of the held card: Abrade at a
// Bident tapped the only red source held for Terminate (54406 A), and
// the seat died to the creature Terminate was held for. The tax prompt
// of an opponent's Smothering Tithe on its own turn is weighed the same
// way against the removal the bot's last window held (55302 A, with
// Infernal Grasp held), as tax.go weighs a tax against the turn plan.
// A held draw or flash creature is left out: its hold price is its whole
// cast, and a wipe at an end step (counted-sweep-1d55e848-1303-s3) waited
// for a flash creature the next round casts as well.

// lineActivationCost is the mana an activation in holdUp's line costs:
// its stamped cost, or with Config.HoldUpChargesRows its row's.
func (p *Policy) lineActivationCost(st *state, m legal.Move) (manaCost, bool) {
	if m.Cost != nil && m.Cost.Mana != "" {
		return parseManaCost(m.Cost.Mana, 0), true
	}
	if !p.cfg.HoldUpChargesRows {
		return manaCost{}, false
	}
	c, ok := p.sinkCost(st, m)
	if !ok || c.total() == 0 {
		return manaCost{}, false
	}
	return c, true
}

// sinkSpendsReserve reports whether paying sink move moves[sink] leaves
// a shield or a counterspell in hand (holdCards' reactive kinds)
// uncastable that the mana casts now, when that card's expected save is
// worth more than the sink. holdUp prices the bot's own main phase, so
// this is every other window but the end step before the bot's turn.
func (p *Policy) sinkSpendsReserve(st *state, moves []legal.Move, sink int, sinkVal float64) bool {
	if !p.cfg.HoldUpChargesRows || !p.cfg.HoldUpMana || st.sorcerySpeed || st.beforeMyUntap || sink < 0 || len(st.generalVals) != len(moves) {
		return false
	}
	sc, ok := p.sinkCost(st, moves[sink])
	if !ok || sc.total() == 0 {
		return false
	}
	base := st.manaAvailable(p.manaModel(st))
	left, ok := payMana(append([]manaUnit(nil), base...), sc, nil)
	if !ok {
		return false
	}
	for _, h := range p.holdCards(st, moves, st.generalVals) {
		if h.kind == holdSure || h.chance*h.value <= sinkVal {
			continue
		}
		if canPay(base, h.cost) && !canPay(left, h.cost) {
			return true
		}
	}
	return false
}

// heldCast is a card a window held for later, with its mana cost and
// its price in that window.
type heldCast struct {
	id    string
	name  string
	cost  manaCost
	value float64
}

// heldMemo is what decideGeneral last held, kept for the tax prompts
// of the same turn (Config.InstantKeepsHeldMana).
type heldMemo struct {
	seat  string
	turn  int
	cards []heldCast
}

// heldCastOf is moves[i]'s card and cost, or false when it is no cast or
// its cost cannot be read.
func (p *Policy) heldCastOf(st *state, moves []legal.Move, i int, v float64) (heldCast, bool) {
	if i < 0 || i >= len(moves) || moves[i].Kind != legal.KindCast {
		return heldCast{}, false
	}
	cp := decode[castParams](moves[i].Params)
	card := st.castCard(cp)
	if card == nil {
		return heldCast{}, false
	}
	cost, ok := st.planCastCost(moves[i], card, cp)
	if !ok {
		return heldCast{}, false
	}
	return heldCast{id: cp.InstanceID, name: card.Name, cost: cost, value: v}, true
}

// noteHeld remembers the cards this window held (indices into moves,
// with their prices), or forgets them when it held none.
func (p *Policy) noteHeld(st *state, moves []legal.Move, held []int, vals []float64) {
	if !p.cfg.InstantKeepsHeldMana {
		return
	}
	memo := &heldMemo{seat: st.me, turn: st.view.Turn.Seq}
	for k, i := range held {
		if hc, ok := p.heldCastOf(st, moves, i, vals[k]); ok {
			memo.cards = append(memo.cards, hc)
		}
	}
	if len(memo.cards) == 0 {
		p.held = nil
		return
	}
	p.held = memo
}

// costLeavesHeld reports whether paying cost from base leaves hc
// uncastable that base casts now.
func costLeavesHeld(base []manaUnit, cost manaCost, hc manaCost) bool {
	return spendLeavesHeld(base, base, cost, hc)
}

// spendLeavesHeld is costLeavesHeld for a cost paid from rest, the part of
// base the spend itself does not tap.
func spendLeavesHeld(base, rest []manaUnit, cost manaCost, hc manaCost) bool {
	if !canPay(base, hc) {
		return false
	}
	left, ok := payMana(append([]manaUnit(nil), rest...), cost, hc.colored)
	if !ok {
		return false
	}
	return !canPay(left, hc)
}

// moveCost is the mana a cast or an activation move costs.
func (p *Policy) moveCost(st *state, m legal.Move) (manaCost, bool) {
	switch m.Kind {
	case legal.KindCast:
		cp := decode[castParams](m.Params)
		card := st.castCard(cp)
		if card == nil {
			return manaCost{}, false
		}
		return st.planCastCost(m, card, cp)
	case legal.KindActivate:
		return p.sinkCost(st, m)
	case legal.KindSpecialAction:
		return p.chargedSpecial(st, m)
	}
	return manaCost{}, false
}

// takeSpendsHeld reports whether, at instant speed, take (priced
// takeVal) would leave one of the held casts (indices into moves, with
// their prices) uncastable, when that card's hold is worth more.
func (p *Policy) takeSpendsHeld(st *state, moves []legal.Move, take int, takeVal float64, held []int, heldVals []float64) bool {
	if !p.cfg.InstantKeepsHeldMana || st.sorcerySpeed || st.beforeMyUntap || take < 0 {
		return false
	}
	if p.takeShieldsLethal(st, moves[take]) {
		// #10383 (shield_lethal_take.go): a fog the bot dies without this
		// combat keeps no mana for a later window.
		return false
	}
	cost, ok := p.moveCost(st, moves[take])
	if !ok && p.anyHeldAnswersLethalCommander(st, moves, held) {
		// #10293 (host_attack_pump.go): a ninjutsu from hand is priced
		// by its row's mana cost.
		cost, ok = st.handActivationCost(moves[take])
	}
	if !ok || cost.total() == 0 {
		return false
	}
	base := st.manaAvailable(p.manaModel(st))
	for k, h := range held {
		hc, ok := p.heldCastOf(st, moves, h, heldVals[k])
		share := holdRemovalShare
		if ok && p.heldAnswersLethalCommander(st, moves[h]) {
			// #10293 (host_attack_pump.go): the hold is the answer to a
			// commander whose next hit kills the bot.
			share = 1
		}
		if !ok || hc.id == castID(moves[take]) || share*hc.value <= takeVal {
			continue
		}
		if costLeavesHeld(base, cost, hc.cost) {
			return true
		}
	}
	return false
}

// castID is a cast move's card, or "".
func castID(m legal.Move) string {
	if m.Kind != legal.KindCast {
		return ""
	}
	return decode[castParams](m.Params).InstanceID
}

// taxAgainstHeld answers an opponent's mana tax on a turn not the bot's
// when paying it would leave a card the bot's last window held
// uncastable: it declines when the held card is worth more than what the
// tax prevents.
func (p *Policy) taxAgainstHeld(st *state, ch *protocol.PendingChoiceView) (decline bool, why string, ok bool) {
	if !p.cfg.InstantKeepsHeldMana || st.beforeMyUntap || ch == nil || ch.Kind != choicePayUnless || ch.Chooser != st.me ||
		ch.PayCost == "" || ch.PayCards != nil || len(ch.PayEither) > 0 || ch.PayEnergy != nil || ch.PayLife != nil || ch.PayDamage != nil || ch.PayNothing || ch.TapCost != nil || ch.PhyrexianSymbols > 0 || ch.AnyPlayerOffer != nil {
		return false, "", false
	}
	if st.isActive(st.me) {
		return false, "", false
	}
	memo := p.held
	if memo == nil || memo.seat != st.me || memo.turn != st.view.Turn.Seq {
		return false, "", false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller == st.me || src.Controller == "" || st.targetedByMe(src.InstanceID) {
		return false, "", false
	}
	gift, found := declineGift(src)
	if !found {
		return false, "", false
	}
	cost := -p.giftsValue(st, map[string]*giftAmounts{src.Controller: &gift}, nil)
	if name, keep, ok := p.heldStrandedBy(st, parseManaCost(ch.PayCost, 0), cost); ok {
		return true, fmt.Sprintf("tax: keep the mana for %s held (+%.2f) over the tax's gift (−%.2f)", name, keep, cost), true
	}
	return false, "", false
}

// heldStrandedBy is a card the bot's last window held this turn that
// paying tax now would leave uncastable, and its share of value, when that
// share is more than above. ok is false when there is none.
func (p *Policy) heldStrandedBy(st *state, tax manaCost, above float64) (name string, keep float64, ok bool) {
	memo := p.held
	if memo == nil || memo.seat != st.me || memo.turn != st.view.Turn.Seq {
		return "", 0, false
	}
	base := st.manaAvailable(p.manaModel(st))
	for _, h := range memo.cards {
		if st.mine[h.id] == nil || !costLeavesHeld(base, tax, h.cost) {
			continue
		}
		if keep := holdRemovalShare * h.value; keep > above {
			return h.name, keep, true
		}
	}
	return "", 0, false
}
