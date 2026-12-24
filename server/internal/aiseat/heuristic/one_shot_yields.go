package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// one_shot_yields.go is Config.OneShotCastYields (#7635): a one-shot
// permanent is not cast in place of a permanent that develops the board.
//
// PriceOneShotCasts (#6666, one_shot_cast.go) does not charge the cast of
// a permanent whose whole use is one sacrifice for the card it takes from
// hand: cast now or later, its use is the same. That is right against
// passing, and wrong against another cast. The other cast is charged
// Weights.Hand, so Soul Snare (an attacker exiled, some turn, for {W}
// more) came to +1.60 and beat Lonis, Cryptozoologist at +1.41 for the
// only two lands on turn 4 (judged-b8c02274-514-s1). A card that loses
// nothing by waiting is the one that should wait.
//
// So when the decision casts a one-shot permanent, and the mana does not
// pay for it and another permanent card in hand that clears the pass bar,
// the two are compared with the card charged to both, and the better of
// the others is cast when it wins. A one-shot that makes mana or finds a
// land (Wayfarer's Bauble) is worth more the earlier it lands and does not
// yield, nor does one that starts a turn plan of several casts.

// oneShotYields replaces a decision that casts a one-shot permanent with
// the best permanent cast it would leave unpaid.
func (p *Policy) oneShotYields(st *state, moves []legal.Move, d aiseat.Decision, plan []aiseat.PlanMember) (aiseat.Decision, bool) {
	if !p.cfg.OneShotCastYields || !p.cfg.PriceOneShotCasts || !st.sorcerySpeed || len(plan) > 1 ||
		d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindCast || len(st.generalVals) != len(moves) {
		return d, false
	}
	m := moves[d.Index]
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if !fromHand(cp) || !oneShotCard(card) || oneShotRamp(card) {
		return d, false
	}
	left := st.myMana - st.manaSpentBy(m)
	best, bestVal := -1, max(p.cfg.PassThreshold, st.generalVals[d.Index]-st.w.Hand)
	for i := range moves {
		if moves[i].Kind != legal.KindCast || st.generalVals[i] <= bestVal || st.manaSpentBy(moves[i]) <= left {
			continue
		}
		op := decode[castParams](moves[i].Params)
		c := castFaceOf(st.castSource(op.InstanceID), op.Face)
		if c == nil || !fromHand(op) || !(isCreature(c) || isPermanentSpell(c)) || oneShotCard(c) ||
			p.castHeld(st, moves[i]) {
			continue
		}
		best, bestVal = i, st.generalVals[i]
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("%s can wait: %s first (+%.2f)", card.Name, moves[best].Label, bestVal)}, true
}

// fromHand reports whether a cast comes out of the bot's hand.
func fromHand(cp castParams) bool { return cp.FromZone == "" || cp.FromZone == "hand" }

// castHeld reports whether the general scoring sets a permanent's cast
// aside for a later window: a flash creature, a Ninja, or a cast waiting
// for the bot's own stack.
func (p *Policy) castHeld(st *state, m legal.Move) bool {
	return p.holdsFlash(st, m) || p.holdsNinja(st, m) || p.castWaitsForOwnStack(st, m)
}

// oneShotRamp reports whether a one-shot permanent makes mana or finds a
// land. A hand card may carry its row as a label only.
func oneShotRamp(c *protocol.CardView) bool {
	if len(c.ManaAbilities) > 0 || c.Purpose != nil && c.Purpose.Lands > 0 {
		return true
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Purpose != nil && r.Purpose.Lands > 0 {
			return true
		}
		l := strings.ToLower(r.Label)
		if strings.Contains(l, "search your library") && strings.Contains(l, "land") {
			return true
		}
	}
	return false
}
