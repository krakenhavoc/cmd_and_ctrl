package heuristic

import (
	"fmt"
	"math"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// draw_for_land.go is Config.DrawForLandFirst (#7654): with a land drop
// left and no land to play, a draw spell goes before a cast the turn's
// mana can't pay for beside it, when a land it finds would pay for both.
//
// judged-2feafcdf-1095-s1: three lands open, three land drops unused, no
// land in hand, Night's Whisper and Bristly Bill (two mana each). The
// turn plan sees three mana, so it can't cast both, and it took Bill, the
// higher price. Bill first ends the turn there. Night's Whisper first
// leaves one mana, and a land among its two cards adds the mana for Bill.
//
// The two orders are compared by what they are expected to cast:
//
//	the cast first:  its price
//	the draw first:  the draw's price
//	                 + the chance the draw finds a land that pays × the cast's price
//
// The library is hidden, so the chance is drawnLandShare for each card
// drawn. A land that enters tapped adds no mana of its own, so when the
// cast needs the land itself, and not only the landfall mana the board
// makes from it (Nissa, Resurgent Animist), the chance is cut to
// drawnLandUntapped of that.
//
// The rule replaces a single cast only. A plan of several casts is paid
// for already, and §4 puts its draws first. A cast that makes mana or
// finds lands stays first (RampFirstEarly, the owner's decision of
// 2026-12-21), and a draw that also discards is left out, since it could
// take the card it was cast to pay for.

const (
	// drawnLandShare is the chance that one unseen card is a land: about
	// 36 lands in a 99-card deck.
	drawnLandShare = 0.36
	// drawnLandUntapped is the share of those lands taken to enter
	// untapped. It is an assumption, not a measurement.
	drawnLandUntapped = 0.75
)

// drawForLandFirst returns the draw spell to cast before the decision's
// single cast d.
func (p *Policy) drawForLandFirst(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	if !p.cfg.DrawForLandFirst || !st.sorcerySpeed || !st.myTurn || len(plan) > 1 || d.Index < 0 || d.Index >= len(moves) ||
		moves[d.Index].Kind != legal.KindCast || len(st.generalVals) != len(moves) || !st.landDropFindable(moves) || st.holdsLand() {
		return d, false
	}
	castM := moves[d.Index]
	cp := decode[castParams](castM.Params)
	card := st.castSource(cp.InstanceID)
	if card == nil || isLand(card) || !planEligible(castM) {
		return d, false
	}
	mm := p.manaModel(st)
	ps := castPurpose(card, cp)
	castV := st.generalVals[d.Index]
	if castV <= 0 || ps.lands > 0 || ps.draws > 0 || len(card.ManaAbilities) > 0 || len(castAddsMana(card, ps, mm)) > 0 {
		return d, false
	}
	castCost, ok := st.planCastCost(castM, card, cp)
	if !ok {
		return d, false
	}
	base := st.manaAvailable(mm)
	landfall := st.boardLandfallMana(p.cfg)
	best, bestV := -1, castV
	for i := range moves {
		m := moves[i]
		if i == d.Index || !planEligible(m) || st.generalVals[i] <= p.cfg.PassThreshold {
			continue
		}
		dp := decode[castParams](m.Params)
		dc := st.castSource(dp.InstanceID)
		if dc == nil || dc.InstanceID == card.InstanceID {
			continue
		}
		dps := castPurpose(dc, dp)
		if dps.draws <= 0 || dps.discards > 0 {
			continue
		}
		cost, ok := st.planCastCost(m, dc, dp)
		if !ok {
			continue
		}
		left, ok := payMana(append([]manaUnit(nil), base...), cost, castCost.colored)
		if !ok {
			continue
		}
		if _, both := payMana(append([]manaUnit(nil), left...), castCost, nil); both {
			// The mana pays for both already: the turn plan's order.
			continue
		}
		chance := 1 - math.Pow(1-drawnLandShare, float64(dps.draws))
		if _, ok := payMana(withAnyMana(append([]manaUnit(nil), left...), landfall), castCost, nil); !ok {
			if _, ok := payMana(withAnyMana(append([]manaUnit(nil), left...), landfall+1), castCost, nil); !ok {
				continue
			}
			chance *= drawnLandUntapped
		}
		if v := st.generalVals[i] + chance*castV; v > bestV+planEpsilon {
			best, bestV = i, v
		}
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("draw for the land drop before %s (+%.2f)", moves[d.Index].Label, bestV)}, true
}

// holdsLand reports whether a land card is in the bot's hand.
func (st *state) holdsLand() bool {
	if st.seat == nil {
		return false
	}
	for i := range st.seat.Hand.Cards {
		if isLand(&st.seat.Hand.Cards[i]) {
			return true
		}
	}
	return false
}
