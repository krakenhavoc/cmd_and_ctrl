package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// mana_source_wait.go is #7624's Config.ManaSourceWaitsForUse: a mana
// source whose own free, instant-speed row sacrifices it for a card is
// not given up while the bot can't use the card.
//
// The spare tests (spare_mana.go, spare_rock_hand.go, hand_rock_next.go)
// say what the source is worth to the hand. They don't say when to give
// it up, and the row costs nothing but the source, so it is on offer in
// every later window. Two judged windows gave the source up with the
// turn's mana spent and the land drop used:
//
//   - Commander's Sphere, tapped, drew a card with Deadly Dispute in hand
//     (judged-e52e798a-1208-s2). The six other sources covered the hand's
//     two dearest cards, so it was spare.
//   - Atzocan Seer, a mana creature, took back a Shifting Ceratops that
//     could not be cast (judged-e920c565-1340-s0).
//
// Waiting costs nothing: the source untaps and makes its mana once more,
// and the row still answers a removal spell. So with the switch on, in
// any window, such a row waits while the card is no use now:
//
//   - a card drawn: the bot has no untapped mana, floating mana or land
//     drop to use it with;
//   - a card returned from its graveyard: the bot can't pay its mana
//     value with what is untapped or floating, or it is a land and the
//     drop is used.
//
// An untapped source's own mana counts as open: it can be tapped first.
// The row doesn't wait when the source is dying anyway (sacrifice.go) or
// won't untap. Not read: colours and timing, so a card the bot has the
// mana but not the colour for is still taken.

// manaSourceWaits reports whether m gives up a mana source for a card the
// bot can't use yet.
func (p *Policy) manaSourceWaits(st *state, moves []legal.Move, m legal.Move) bool {
	if !p.cfg.ManaSourceWaitsForUse || st.seat == nil || m.Kind != legal.KindActivate || (m.Cost != nil && m.Cost.Mana != "") {
		return false
	}
	ap := decode[activateParams](m.Params)
	src := st.bf[ap.SourceCardID]
	row := rowAt(src, ap.AbilityIndex)
	if src == nil || row == nil || src.Controller != st.me || !row.SacrificeSelf || row.ManaCost != "" || row.TapCost || row.SorcerySpeed ||
		repeatableMana(src) <= 0 || WontUntap(src) || p.dyingAnyway(st, src) > 0 {
		return false
	}
	mana := st.myMana + protocol.ManaPoolTotal(st.seat.ManaPool)
	if len(ap.Targets) == 0 {
		return cardFlowEffect(row) && mana == 0 &&
			!(st.myTurn && (indexOfKind(moves, legal.KindLand) >= 0 || st.landDropFindable(moves)))
	}
	if len(ap.Targets) != 1 || !strings.Contains(strings.ToLower(row.Label), "from your graveyard to your hand") {
		return false
	}
	c := st.graveyard[ap.Targets[0].ID]
	if c == nil {
		return false
	}
	if st.returnWaits(c, mana) {
		return true
	}
	return p.cfg.ManaSourceKeepsBestReturn && p.betterReturnWaits(st, moves, m, ap, mana)
}

// returnWaits reports whether a card returned to the bot's hand is no use
// now: a land with the drop used, or a spell the open mana can't pay for.
func (st *state) returnWaits(c *protocol.CardView, mana int) bool {
	if isLand(c) {
		return !st.myTurn || st.seat.LandsPlayedThisTurn >= st.seat.LandDropsPerTurn
	}
	return manaValue(c.ManaCost, 0)-st.costReduction(c) > mana
}

// betterReturnWaits is #8365's Config.ManaSourceKeepsBestReturn: every
// target of the row shares one sacrifice, so a target the bot can use now
// waits too while another target of the same row waits at a higher price.
// Atzocan Seer took back Sunfrill Imitator (+0.87) with Apex Altisaur's
// return (+5.34) held for want of mana (judged-d6f6d9fa-2342-s1): the
// Seer was gone and the Altisaur stayed in the graveyard for good.
func (p *Policy) betterReturnWaits(st *state, moves []legal.Move, m legal.Move, ap activateParams, mana int) bool {
	mine, priced := 0.0, false
	for _, o := range moves {
		if o.Kind != legal.KindActivate || (o.Cost != nil && o.Cost.Mana != "") {
			continue
		}
		op := decode[activateParams](o.Params)
		if op.SourceCardID != ap.SourceCardID || op.AbilityIndex != ap.AbilityIndex || len(op.Targets) != 1 || op.Targets[0].ID == ap.Targets[0].ID {
			continue
		}
		c := st.graveyard[op.Targets[0].ID]
		if c == nil || !st.returnWaits(c, mana) {
			continue
		}
		if !priced {
			mine, _ = p.valueOf(st, m)
			priced = true
		}
		if v, _ := p.valueOf(st, o); v > mine && v > p.cfg.PassThreshold {
			return true
		}
	}
	return false
}
