package heuristic

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// loyalty_before_cast.go is Config.LoyaltyBeforeCast (#7088's follow-on
// to #7060): a free plus loyalty ability is activated before a cast in
// the bot's own main phase.
//
// free_before_hold.go makes the loyalty ability before a hold's pass. A
// cast that outranks the ability had the same flaw in another form: once
// #7088 priced Despark's exile at an indestructible Purphoros as the
// removal it is, the cast outbid Elspeth, Sun's Champion's +1 in
// free-before-hold-09be7838-1024-s1, and the +1 is the move the judge
// wanted first. A plus ability costs no mana and removes nothing, so
// making it first loses the cast nothing: the next window offers the
// cast again (CR 606.3 allows one loyalty ability per permanent per turn,
// at sorcery speed, so the ability is the one that can be lost).
//
// So in the bot's own sorcery-speed window, when the decision is an
// instant or a sorcery whose purpose declares no sweep (a wipe would kill
// the tokens a +1 makes), the best loyalty ability on offer with a positive loyalty cost,
// no mana and a price above PassThreshold goes first. A minus ability is
// left to the ordinary ranking: what it removes may be what the cast
// needs gone, or the walker may not survive it. So is a permanent spell,
// which a +1 may want on the battlefield first (Ajani's counter on the
// new creature, Anointed Procession before Elspeth's Soldiers).
//
// Config.BeforeCastYieldsToOwnLoyalty (#8186): the ordinary ranking can
// reach the minus only while the walker has not been activated this
// turn, and the plus is its one activation (CR 606.3). Grist, the Hunger
// Tide on 2 made its +1 Insect (+1.44) before Convert to Slime, and its
// −2, a sacrifice that destroys Boss's Chauffeur (+5.31), was lost
// (seed 11300300, round 7). So a plus is passed over when another
// loyalty ability of the same planeswalker is priced above it; the
// ranking then makes that ability or the cast, and the next window
// still offers the other.

// #9994 part 2: a permanent spell goes after a self-contained plus
// when an opponent holds open mana. Seed 12910106, round 9: Ugin, Eye
// of the Storms's +2 (3 life and a card, +2.00) waited behind Liliana,
// Dreadhorde General (+5.40), and Beast Within on Ugin in Liliana's
// window lost the +2. A plus whose purpose only draws, loots, scries or
// moves life, and that targets nothing, does the same whatever enters
// next, so making it first loses the cast nothing; an opponent with
// open mana is the one who can take the walker before the next window.
// The exceptions stay with the ordinary ranking: a plus that targets,
// makes tokens or puts counters (Ajani's counter on the new creature,
// Anointed Procession before Elspeth's Soldiers), and a permanent whose
// text reads loyalty abilities or a draw or life gain (Oath of Teferi,
// a "whenever you draw" or "whenever you gain life" payoff), which
// wants to be there first. With no opponent holding open mana nothing
// can answer the walker in between, so the ranking is left alone.

// loyaltyBeforeCast returns the plus loyalty ability to activate before
// the cast d, and true, or d and false.
func (p *Policy) loyaltyBeforeCast(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.LoyaltyBeforeCast || !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindCast {
		return d, false
	}
	cp := decode[castParams](moves[d.Index].Params)
	card := st.castSource(cp.InstanceID)
	if card == nil || len(castPurpose(card, cp).sweeps) > 0 {
		return d, false
	}
	permanent := isPermanentSpell(card)
	if permanent && (!p.loyaltyBeforePermanentCast() || !st.opponentHoldsOpenMana() || castReadsLoyalty(card)) {
		return d, false
	}
	vals := st.generalVals
	if len(vals) != len(moves) {
		return d, false
	}
	best := -1
	for i, m := range moves {
		if vals[i] <= p.cfg.PassThreshold || m.Cost == nil || m.Cost.Loyalty <= 0 || !st.loyaltyNoMana(m) {
			continue
		}
		if permanent && !st.loyaltySelfContained(m) {
			// #9994: a +1 that targets, makes tokens or puts counters
			// may want the permanent on the battlefield first.
			continue
		}
		if p.cfg.BeforeCastYieldsToOwnLoyalty && st.ownLoyaltyOutbids(moves, vals, i) {
			continue
		}
		if p.lootWaitsForCast(st, m, card) {
			// #7888 (land_fetch_loot.go): Cultivate's land is the
			// loot's discard.
			continue
		}
		if p.untapWaitsForCast(st, m, card) {
			// #7627 (untap_after_cast.go): an untap with nothing
			// tapped to untap waits for what the cast taps.
			continue
		}
		if best < 0 || vals[i] > vals[best] {
			best = i
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("%s before the cast (+%.2f); %s", moves[best].Label, vals[best], d.Reason)}, true
}

// ownLoyaltyOutbids reports whether another loyalty ability of the
// planeswalker that moves[i] activates is priced above it in vals.
func (st *state) ownLoyaltyOutbids(moves []legal.Move, vals []float64, i int) bool {
	src := decode[activateParams](moves[i].Params).SourceCardID
	for j, m := range moves {
		if j == i || vals[j] <= vals[i] || m.Kind != legal.KindActivate {
			continue
		}
		cp := decode[activateParams](m.Params)
		if cp.SourceCardID != src || cp.AbilityIndex == decode[activateParams](moves[i].Params).AbilityIndex {
			continue
		}
		if row := rowAt(st.bf[src], cp.AbilityIndex); row != nil && (row.LoyaltyCost != nil || row.LoyaltyCostX) {
			return true
		}
	}
	return false
}

// loyaltyBeforePermanentCast reports whether a self-contained plus goes
// before a permanent spell too (#9994): LoyaltyBeforePermanentCast, on
// top of LoyaltyBeforeCast.
func (p *Policy) loyaltyBeforePermanentCast() bool {
	return p.cfg.LoyaltyBeforeCast && p.cfg.LoyaltyBeforePermanentCast
}

// opponentHoldsOpenMana reports whether a live opponent (not a
// teammate) has a card in hand and mana open to cast it.
func (st *state) opponentHoldsOpenMana() bool {
	for _, o := range st.opps {
		if o.Eliminated || o.Teammate || o.Hand == 0 {
			continue
		}
		if st.openManaOf(o.ID) > 0 {
			return true
		}
	}
	return false
}

// selfContainedPurpose zeroes the purpose fields a self-contained plus
// may declare: its draws, discards, looks and life. Anything left over
// (tokens, counters, targets' effects, mana, lands) can depend on what
// enters next.
func selfContainedPurpose(pv protocol.PurposeView) bool {
	pv.Draws, pv.DrawLosesLife, pv.ControllerLosesLife = 0, false, 0
	pv.Discards, pv.DiscardPayoff, pv.DrawsIfDiscards = 0, nil, false
	pv.SelfMills, pv.Scry, pv.Surveil = 0, 0, 0
	pv.LifeGain, pv.LoseLifeEachOpponent = 0, 0
	return reflect.ValueOf(pv).IsZero()
}

// loyaltySelfContained reports whether m activates a loyalty ability
// that targets nothing and whose declared purpose is self-contained.
// A row that declares no purpose is not: the bot can't tell what it does.
func (st *state) loyaltySelfContained(m legal.Move) bool {
	ap := decode[activateParams](m.Params)
	if len(ap.Targets) > 0 {
		return false
	}
	row := rowAt(st.bf[ap.SourceCardID], ap.AbilityIndex)
	if row == nil || row.Purpose == nil || row.TargetMode != "" || row.LegalTargets != nil || row.Modes != nil {
		return false
	}
	return selfContainedPurpose(*row.Purpose)
}

// castReadsLoyalty reports whether card's text reads a loyalty
// ability, a draw or a life gain, so it wants to enter before a
// self-contained plus.
func castReadsLoyalty(card *protocol.CardView) bool {
	var b strings.Builder
	for i := range card.AbilityRows {
		b.WriteString(strings.ToLower(card.AbilityRows[i].Label))
		b.WriteByte('\n')
	}
	for _, a := range card.Abilities {
		b.WriteString(strings.ToLower(a))
		b.WriteByte('\n')
	}
	t := b.String()
	for _, w := range []string{"loyalty abilit", "whenever you draw", "whenever you gain life", "whenever you discard", "whenever you scry", "whenever you surveil"} {
		if strings.Contains(t, w) {
			return true
		}
	}
	return false
}
