package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// land_fetch_loot.go is #7888: a land loot (land_loot.go, Lord
// Windgrace's +2) waits for the spell that puts a land into the hand.
//
// judged-c4cb93d7-1218-s0 (judged54, jund-landfall): Windgrace on 7
// loyalty, ten lands and two rocks untapped, no land in hand, and a hand
// of Commander's Sphere, Deadly Dispute and Cultivate. The bot used the
// +2 first and threw the Sphere for one card, then cast Cultivate, which
// put a Mountain in its hand. Cultivate first gives the +2 a land to
// throw: two cards, and the Sphere kept. #7652's LandLootBeforeDrop and
// CreditLandLoot read only a land already in hand.
//
// With Config.LandLootAwaitsFetch, in the bot's own main phase, when the
// decision is a land loot that costs no mana and the hand holds no land
// the loot would throw, a cast that searches a land into the hand
// (Purpose.Tutors beside Purpose.Lands: Cultivate, Kodama's Reach) and
// clears PassThreshold goes first, and loyalty_before_cast.go does not
// put the loot back in front of it. The loot stays on offer: once the land
// is in hand, land_loot.go's two rules decide whether to throw it or play
// it. Nothing is cast that the bot would not cast this turn anyway, and a
// loyalty ability is still there after the spell resolves.

// landFetchBeforeLoot returns the land-fetching cast to make before the
// land loot d, and true, or d and false.
func (p *Policy) landFetchBeforeLoot(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LandLootAwaitsFetch || !st.sorcerySpeed || !st.myTurn || d.Index < 0 || d.Index >= len(moves) ||
		len(st.generalVals) != len(moves) || !p.lootWantsLand(st, moves[d.Index]) {
		return d, false
	}
	best, bestVal := -1, p.cfg.PassThreshold
	for i, m := range moves {
		if m.Kind != legal.KindCast || st.generalVals[i] <= bestVal {
			continue
		}
		if fetchesLandToHand(st.handCard(decode[castParams](m.Params).InstanceID)) {
			best, bestVal = i, st.generalVals[i]
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("fetch a land for the loot first (+%.2f); %s", bestVal, d.Reason)}, true
}

// lootWaitsForCast reports whether, under Config.LandLootAwaitsFetch, the
// loyalty move loot is a land loot that should wait for the cast of card:
// a spell that searches a land into the hand. loyaltyBeforeCast asks it,
// so the free +2 is not made first for that cast.
func (p *Policy) lootWaitsForCast(st *state, loot legal.Move, card *protocol.CardView) bool {
	return p.cfg.LandLootAwaitsFetch && st.myTurn && fetchesLandToHand(card) && p.lootWantsLand(st, loot)
}

// lootWantsLand reports whether m is a land loot of the bot's own that
// costs no mana, with no land in hand to throw and an extra card the
// library can give. A landfall payoff changes nothing here, unlike
// landLootFirst's land drop: Cultivate's land enters in either order.
func (p *Policy) lootWantsLand(st *state, m legal.Move) bool {
	if m.Kind != legal.KindActivate || !st.loyaltyNoMana(m) {
		return false
	}
	cp := decode[activateParams](m.Params)
	if !landLootRow(rowAt(st.bf[cp.SourceCardID], cp.AbilityIndex)) {
		return false
	}
	return p.landLootCard(st) > 0 && !p.landLootTakesLand(st)
}

// fetchesLandToHand reports whether c is a spell in hand that searches a
// land card into its controller's hand: it declares a tutor beside the
// land it puts onto the battlefield, as Cultivate and Kodama's Reach do.
func fetchesLandToHand(c *protocol.CardView) bool {
	if c == nil || c.Unimplemented || c.Purpose == nil || isLand(c) {
		return false
	}
	pp := c.Purpose
	return pp.Lands > 0 && !pp.LandsFromHand && pp.Tutors > pp.TutorsOntoBattlefield
}
