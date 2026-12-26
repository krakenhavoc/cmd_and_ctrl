package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fetch_first.go is #6903's Config.FetchBeforeCasts: a fetch land whose
// searched land enters untapped is cracked before the turn's casts.
//
// The turn plan (plan.go) counts the mana the bot's untapped sources make
// now and the casts on offer now. A fetch land makes no mana itself, so
// the untapped land it would put down was not in that mana, and a card
// that one more mana makes castable was not on offer to be weighed. Round
// 11's judged study had wubrg-dragons with five mana and Flooded Strand
// cast Jegantha, the Wellspring; cracked first, the Strand's Island or
// Plains is the sixth mana for Tiamat under The Ur-Dragon's discount
// (seed 24107, round 5, `judged-62464427-713-s2`). Only the engine knows
// that discount, and it offers the cast once the mana is there.
//
// With the switch on, in the bot's own main phase with the stack empty, a
// decision that casts a spell first cracks a fetch land: an activation of
// the bot's own land that sacrifices it, costs no mana, takes no target,
// puts at least one land onto the battlefield untapped, and is priced
// above the pass threshold, so the bot cracks it this turn anyway. The
// cast is decided again in the next window, with the land's mana and
// whatever it makes castable on offer. Two cases keep the cast first:
// every nonland card in hand and in the command zone is already on offer,
// so the land's mana unlocks nothing; and a landfall payoff (a landfall
// row or a doubler) is on offer, so the fetch waits to set it off. A
// first version without those two lost 2 deal pairs to 5 against
// casting first on the curated tables, simic-ramp's Lotus Cobra and
// Tatyova among them.

// fetchBeforeCast returns the fetch to crack in place of the cast d.
func (p *Policy) fetchBeforeCast(st *state, moves []legal.Move, d aiseat.Decision) (aiseat.Decision, bool) {
	if !p.cfg.FetchBeforeCasts || !st.sorcerySpeed || d.Index < 0 || d.Index >= len(moves) ||
		moves[d.Index].Kind != legal.KindCast || len(st.generalVals) != len(moves) {
		return d, false
	}
	if !st.uncastableInHand(moves) || st.landfallCastOnOffer(moves) {
		return d, false
	}
	best, bestVal := -1, p.cfg.PassThreshold
	for i := range moves {
		if st.generalVals[i] <= bestVal || !p.untappedFetch(st, moves[i]) || p.waitsOffTurn(st, moves, moves[i]) {
			continue
		}
		best, bestVal = i, st.generalVals[i]
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("fetch before the casts (%s) (+%.2f)", d.Reason, bestVal)}, true
}

// untappedFetch reports whether m cracks the bot's own fetch land for a
// land that enters untapped, paying no mana and naming no target.
func (p *Policy) untappedFetch(st *state, m legal.Move) bool {
	if m.Kind != legal.KindActivate || (m.Cost != nil && m.Cost.Mana != "") {
		return false
	}
	ap := decode[activateParams](m.Params)
	if len(ap.Targets) > 0 {
		return false
	}
	src := st.bf[ap.SourceCardID]
	row := rowAt(src, ap.AbilityIndex)
	if src == nil || row == nil || row.Purpose == nil {
		return false
	}
	var ps purposeSet
	ps.add(row.Purpose)
	// #8482 (fetch_untap_at_lands.go): or Fabled Passage's at four lands.
	return p.fetchLandsUntapped(st, src, row, ps) > 0 && st.fetchRow(src, row, ps)
}

// uncastableInHand reports whether a nonland card in the bot's hand or
// command zone has no cast on offer: one the land's mana might unlock.
func (st *state) uncastableInHand(moves []legal.Move) bool {
	if st.seat == nil {
		return false
	}
	offered := map[string]bool{}
	for _, m := range moves {
		if m.Kind == legal.KindCast {
			offered[decode[castParams](m.Params).InstanceID] = true
		}
	}
	for _, zone := range [][]protocol.CardView{st.seat.Hand.Cards, st.seat.Command.Cards} {
		for i := range zone {
			if c := &zone[i]; !isLand(c) && c.ManaCost != "" && !offered[c.InstanceID] {
				return true
			}
		}
	}
	return false
}

// landfallCastOnOffer reports whether a cast on offer is a landfall
// payoff: a card with a landfall row or a landfall doubler.
func (st *state) landfallCastOnOffer(moves []legal.Move) bool {
	for _, m := range moves {
		if m.Kind != legal.KindCast {
			continue
		}
		c := st.castSource(decode[castParams](m.Params).InstanceID)
		if c != nil && (hasLandfallRow(c) || landfallExtraTriggers(c) > 0) {
			return true
		}
	}
	return false
}

// hasLandfallRow reports whether card c declares a landfall row.
func hasLandfallRow(c *protocol.CardView) bool {
	for _, r := range c.AbilityRows {
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.LandfallPayoff != nil {
			return true
		}
	}
	return false
}
